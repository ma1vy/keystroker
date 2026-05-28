package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// KeystrokeEvent is sent from server to clients.
type KeystrokeEvent struct {
	Type  string `json:"type"`  // "char" or "key"
	Value string `json:"value"` // character itself, or key identifier (e.g. "backspace", "enter")
}

// ClientInfo represents a connected client's information.
type ClientInfo struct {
	Address   string `json:"address"`
	Connected string `json:"connected_at"`
}

// Server handles listening and broadcasting keystrokes.
type Server struct {
	address  string
	listener net.Listener
	clients  map[net.Conn]*ClientInfo
	mu       sync.Mutex
	running  bool
	app      *App
}

func NewServer(app *App) *Server {
	return &Server{
		clients: make(map[net.Conn]*ClientInfo),
		app:     app,
	}
}

// Start listens on the given address.
func (s *Server) Start(addr string) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("server already running")
	}
	s.address = addr
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	s.listener = ln
	s.running = true
	s.mu.Unlock()

	// Notify frontend
	runtime.EventsEmit(s.app.ctx, "server-status", map[string]interface{}{
		"running": true,
		"address": addr,
	})

	go func() {
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				s.mu.Lock()
				running := s.running
				s.mu.Unlock()
				if !running {
					break
				}
				continue
			}
			go s.handleConnection(conn)
		}
	}()

	return nil
}

// Stop closes the listener and all active connections.
func (s *Server) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	if s.listener != nil {
		s.listener.Close()
	}
	for conn := range s.clients {
		conn.Close()
	}
	s.clients = make(map[net.Conn]*ClientInfo)
	s.mu.Unlock()

	runtime.EventsEmit(s.app.ctx, "server-status", map[string]interface{}{
		"running": false,
		"address": "",
	})
	s.emitConnections()
}

func (s *Server) handleConnection(conn net.Conn) {
	s.mu.Lock()
	clientInfo := &ClientInfo{
		Address:   conn.RemoteAddr().String(),
		Connected: time.Now().Format("15:04:05"),
	}
	s.clients[conn] = clientInfo
	s.mu.Unlock()

	s.emitConnections()

	// Keep connection open and detect disconnection
	buf := make([]byte, 1)
	for {
		_, err := conn.Read(buf)
		if err != nil {
			// Disconnected
			break
		}
	}

	s.mu.Lock()
	delete(s.clients, conn)
	conn.Close()
	s.mu.Unlock()

	s.emitConnections()
}

func (s *Server) emitConnections() {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]ClientInfo, 0, len(s.clients))
	for _, info := range s.clients {
		list = append(list, *info)
	}

	runtime.EventsEmit(s.app.ctx, "server-connections", list)
}

// Broadcast sends the keystroke event to all connected clients.
func (s *Server) Broadcast(event KeystrokeEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	data = append(data, '\n')

	for conn := range s.clients {
		go func(c net.Conn) {
			_, _ = c.Write(data)
		}(conn)
	}
}

// Client handles connecting to a server and processing incoming keystrokes.
type Client struct {
	address string
	conn    net.Conn
	mu      sync.Mutex
	running bool
	app     *App
}

func NewClient(app *App) *Client {
	return &Client{
		app: app,
	}
}

// Start connects to the server and listens for events.
func (c *Client) Start(addr string) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return fmt.Errorf("client already running")
	}
	c.address = addr
	c.running = true
	c.mu.Unlock()

	runtime.EventsEmit(c.app.ctx, "client-status", map[string]interface{}{
		"status":  "connecting",
		"address": addr,
	})

	go c.connectLoop()

	return nil
}

func (c *Client) connectLoop() {
	for {
		c.mu.Lock()
		running := c.running
		addr := c.address
		c.mu.Unlock()

		if !running {
			break
		}

		conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
		if err != nil {
			runtime.EventsEmit(c.app.ctx, "client-status", map[string]interface{}{
				"status":  "disconnected",
				"address": addr,
				"error":   err.Error(),
			})
			// Wait before reconnecting
			time.Sleep(3 * time.Second)
			continue
		}

		c.mu.Lock()
		c.conn = conn
		c.mu.Unlock()

		runtime.EventsEmit(c.app.ctx, "client-status", map[string]interface{}{
			"status":  "connected",
			"address": addr,
		})

		// Read events
		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadBytes('\n')
			if err != nil {
				break // connection lost
			}

			var event KeystrokeEvent
			if err := json.Unmarshal(line, &event); err == nil {
				c.handleKeystroke(event)
			}
		}

		c.mu.Lock()
		if c.conn != nil {
			c.conn.Close()
			c.conn = nil
		}
		c.mu.Unlock()

		runtime.EventsEmit(c.app.ctx, "client-status", map[string]interface{}{
			"status":  "disconnected",
			"address": addr,
			"error":   "Connection lost. Reconnecting...",
		})

		time.Sleep(2 * time.Second)
	}
}

func (c *Client) handleKeystroke(event KeystrokeEvent) {
	if event.Type == "char" {
		for _, r := range event.Value {
			SimulateRune(r)
		}
	} else if event.Type == "key" {
		switch event.Value {
		case "backspace":
			SimulateVirtualKey(0x08)
		case "enter":
			SimulateVirtualKey(0x0D)
		case "tab":
			SimulateVirtualKey(0x09)
		case "space":
			SimulateVirtualKey(0x20)
		}
	}
}

// Stop closes the connection and stops the client.
func (c *Client) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	c.running = false
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
	c.mu.Unlock()

	runtime.EventsEmit(c.app.ctx, "client-status", map[string]interface{}{
		"status":  "idle",
		"address": "",
	})
}
