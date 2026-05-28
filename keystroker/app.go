package main

import (
	"context"
)

// App struct
type App struct {
	ctx    context.Context
	server *Server
	client *Client
}

// NewApp creates a new App application struct
func NewApp() *App {
	a := &App{}
	a.server = NewServer(a)
	a.client = NewClient(a)
	return a
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// StartServer binds and starts the server.
func (a *App) StartServer(addr string) string {
	err := a.server.Start(addr)
	if err != nil {
		return err.Error()
	}
	return ""
}

// StopServer stops the server.
func (a *App) StopServer() {
	a.server.Stop()
}

// StartClient connects the client to a server.
func (a *App) StartClient(addr string) string {
	err := a.client.Start(addr)
	if err != nil {
		return err.Error()
	}
	return ""
}

// StopClient disconnects and stops the client.
func (a *App) StopClient() {
	a.client.Stop()
}

// BroadcastChar sends a character to all clients.
func (a *App) BroadcastChar(char string) {
	a.server.Broadcast(KeystrokeEvent{
		Type:  "char",
		Value: char,
	})
}

// BroadcastKey sends a virtual key to all clients.
func (a *App) BroadcastKey(keyName string) {
	a.server.Broadcast(KeystrokeEvent{
		Type:  "key",
		Value: keyName,
	})
}
