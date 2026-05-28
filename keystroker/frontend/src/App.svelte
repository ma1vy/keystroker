<script>
  import { onMount, onDestroy } from 'svelte';
  import { 
    StartServer, 
    StopServer, 
    StartClient, 
    StopClient, 
    BroadcastChar, 
    BroadcastKey 
  } from '../wailsjs/go/main/App.js';
  import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime.js';

  // Application Mode
  let mode = 'server'; // 'server' | 'client'

  // Server state variables
  let serverAddr = '0.0.0.0:8080';
  let serverRunning = false;
  let serverClients = []; // list of ClientInfo: {address, connected_at}
  let serverLogs = [];
  
  // Client state variables
  let clientAddr = '127.0.0.1:8080';
  let clientStatus = 'idle'; // 'idle' | 'connecting' | 'connected' | 'disconnected'
  let clientError = '';
  let clientLogs = [];

  // typing area variable
  let typingText = '';
  let isTypingActive = false;
  let lastTypedChar = '';
  let typingTimer;

  // Listen to Wails runtime events
  onMount(() => {
    // Server status events
    EventsOn('server-status', (data) => {
      serverRunning = data.running;
      if (serverRunning) {
        addServerLog(`Server listening on ${data.address}`);
      } else {
        addServerLog('Server stopped');
      }
    });

    // Server connected clients
    EventsOn('server-connections', (data) => {
      serverClients = data || [];
      addServerLog(`Connected clients updated: ${serverClients.length} active connection(s)`);
    });

    // Client status events
    EventsOn('client-status', (data) => {
      clientStatus = data.status;
      clientError = data.error || '';
      
      if (clientStatus === 'connected') {
        addClientLog(`Connected to server at ${data.address}`);
      } else if (clientStatus === 'connecting') {
        addClientLog(`Connecting to ${data.address}...`);
      } else if (clientStatus === 'disconnected') {
        addClientLog(`Disconnected: ${clientError || 'Connection closed'}`);
      } else if (clientStatus === 'idle') {
        addClientLog('Client stopped');
      }
    });
  });

  onDestroy(() => {
    EventsOff('server-status');
    EventsOff('server-connections');
    EventsOff('client-status');
  });

  function addServerLog(msg) {
    const time = new Date().toLocaleTimeString();
    serverLogs = [{ time, msg }, ...serverLogs.slice(0, 49)];
  }

  function addClientLog(msg) {
    const time = new Date().toLocaleTimeString();
    clientLogs = [{ time, msg }, ...clientLogs.slice(0, 49)];
  }

  // Server Actions
  async function toggleServer() {
    if (serverRunning) {
      await StopServer();
    } else {
      const err = await StartServer(serverAddr);
      if (err) {
        addServerLog(`Error starting server: ${err}`);
      }
    }
  }

  // Client Actions
  async function toggleClient() {
    if (clientStatus === 'connected' || clientStatus === 'connecting') {
      await StopClient();
    } else {
      const err = await StartClient(clientAddr);
      if (err) {
        addClientLog(`Error starting client: ${err}`);
      }
    }
  }

  // Intercept Key Events and Broadcast
  function handleKeyDown(e) {
    if (!serverRunning) return;
    
    // Ignore if mod keys are pressed
    if (e.ctrlKey || e.altKey || e.metaKey) return;

    // Show visual indicator
    isTypingActive = true;
    clearTimeout(typingTimer);
    typingTimer = setTimeout(() => {
      isTypingActive = false;
    }, 150);

    // Map keys
    if (e.key === 'Backspace') {
      BroadcastKey('backspace');
      lastTypedChar = '⌫';
    } else if (e.key === 'Enter') {
      BroadcastKey('enter');
      lastTypedChar = '⏎';
    } else if (e.key === 'Tab') {
      e.preventDefault();
      BroadcastKey('tab');
      lastTypedChar = '⇥';
    } else if (e.key === ' ') {
      BroadcastKey('space');
      lastTypedChar = '␣';
    } else if (e.key.length === 1) {
      BroadcastChar(e.key);
      lastTypedChar = e.key;
    }
  }
</script>

<main class="container">
  <!-- Header -->
  <header class="header">
    <h1 class="title">KEYSTROKER</h1>
    <p class="subtitle">Broadcast input events to remote client machines instantly</p>
    
    <!-- Mode pill selector -->
    <div class="mode-selector">
      <button 
        class="mode-btn {mode === 'server' ? 'active' : ''}" 
        on:click={() => mode = 'server'}
      >
        <span class="dot server"></span> Server Mode
      </button>
      <button 
        class="mode-btn {mode === 'client' ? 'active' : ''}" 
        on:click={() => mode = 'client'}
      >
        <span class="dot client"></span> Client Mode
      </button>
    </div>
  </header>

  <!-- Content Section -->
  <div class="content-wrapper">
    {#if mode === 'server'}
      <!-- SERVER MODE PANEL -->
      <div class="grid-layout">
        <!-- Control card -->
        <div class="glass-panel card flex-col">
          <div class="card-header">
            <h2>Server Configuration</h2>
            <div class="status-badge {serverRunning ? 'active' : 'inactive'}">
              <span class="pulse-dot"></span>
              {serverRunning ? 'Running' : 'Stopped'}
            </div>
          </div>
          
          <div class="form-group">
            <label for="server-address">Listening Address (IP:Port)</label>
            <input 
              id="server-address"
              type="text" 
              bind:value={serverAddr} 
              disabled={serverRunning}
              placeholder="e.g. 0.0.0.0:8080" 
              class="form-input"
            />
          </div>
          
          <button 
            class="action-btn {serverRunning ? 'btn-danger' : 'btn-primary'}"
            on:click={toggleServer}
          >
            {serverRunning ? 'Stop Server' : 'Start Server'}
          </button>
        </div>

        <!-- Broadcaster typing area -->
        <div class="glass-panel card flex-col typing-card {serverRunning ? 'enabled' : 'disabled'}">
          <div class="card-header">
            <h2>Keystroke Broadcaster</h2>
            {#if isTypingActive}
              <div class="live-indicator">
                <span class="live-dot"></span> BROADCASTING '{lastTypedChar}'
              </div>
            {/if}
          </div>
          
          <textarea 
            class="typing-area"
            bind:value={typingText}
            on:keydown={handleKeyDown}
            disabled={!serverRunning}
            placeholder={serverRunning ? "Click here and start typing. Every character will be typed in active window of all clients..." : "Start the server first to enable broadcasting."}
          ></textarea>
          
          <div class="typing-footer">
            <span class="hint">Special keys supported: Backspace (⌫), Enter (⏎), Tab (⇥), Space (␣)</span>
            <button class="clear-btn" on:click={() => typingText = ''}>Clear Box</button>
          </div>
        </div>

        <!-- Connections & log list -->
        <div class="glass-panel card flex-col span-2">
          <div class="card-header">
            <h2>Active Connections ({serverClients.length})</h2>
          </div>
          
          <div class="connections-list">
            {#if serverClients.length === 0}
              <div class="empty-state">
                <p>No clients connected yet.</p>
                {#if serverRunning}
                  <span class="small-hint">Waiting for connections on {serverAddr}...</span>
                {/if}
              </div>
            {:else}
              <div class="client-grid">
                {#each serverClients as client}
                  <div class="client-pill">
                    <span class="client-ip">{client.address}</span>
                    <span class="client-time">Connected: {client.connected_at}</span>
                  </div>
                {/each}
              </div>
            {/if}
          </div>

          <div class="log-section">
            <h3>Event Logs</h3>
            <div class="log-box">
              {#each serverLogs as log}
                <div class="log-entry">
                  <span class="log-time">[{log.time}]</span>
                  <span class="log-msg">{log.msg}</span>
                </div>
              {/each}
            </div>
          </div>
        </div>
      </div>

    {:else}
      <!-- CLIENT MODE PANEL -->
      <div class="grid-layout">
        <!-- Client Control Card -->
        <div class="glass-panel card flex-col">
          <div class="card-header">
            <h2>Client Configuration</h2>
            <div class="status-badge status-{clientStatus}">
              <span class="pulse-dot"></span>
              {clientStatus.toUpperCase()}
            </div>
          </div>

          <div class="form-group">
            <label for="client-address">Server Address (IP:Port)</label>
            <input 
              id="client-address"
              type="text" 
              bind:value={clientAddr} 
              disabled={clientStatus === 'connected' || clientStatus === 'connecting'}
              placeholder="e.g. 192.168.1.100:8080" 
              class="form-input"
            />
          </div>

          <button 
            class="action-btn { (clientStatus === 'connected' || clientStatus === 'connecting') ? 'btn-danger' : 'btn-primary'}"
            on:click={toggleClient}
          >
            { (clientStatus === 'connected' || clientStatus === 'connecting') ? 'Disconnect' : 'Connect to Server'}
          </button>
        </div>

        <!-- Client status / instruction card -->
        <div class="glass-panel card flex-col description-card">
          <div class="card-header">
            <h2>Client Instructions</h2>
          </div>
          <div class="description-body">
            <p>Once connected, this application runs in the background to receive keystrokes from the host server.</p>
            <div class="alert-box">
              <strong>Important:</strong> Keystrokes will be simulated globally on this computer. Click into any text field or editor (e.g., Notepad, VS Code) to receive the text.
            </div>
            {#if clientStatus === 'connected'}
              <div class="success-box">
                <span class="pulse-dot-green"></span> Keystroke listener is ACTIVE.
              </div>
            {/if}
          </div>
        </div>

        <!-- Client Log Card -->
        <div class="glass-panel card flex-col span-2">
          <div class="card-header">
            <h2>Connection Logs</h2>
          </div>
          <div class="log-section no-margin-top">
            <div class="log-box large-log-box">
              {#each clientLogs as log}
                <div class="log-entry">
                  <span class="log-time">[{log.time}]</span>
                  <span class="log-msg">{log.msg}</span>
                </div>
              {/each}
            </div>
          </div>
        </div>
      </div>
    {/if}
  </div>
</main>

<style>
  .container {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    padding: 2.5rem 1.5rem;
    display: flex;
    flex-direction: column;
    flex-grow: 1;
  }

  .header {
    text-align: center;
    margin-bottom: 2.5rem;
  }

  .title {
    font-size: 3rem;
    font-weight: 800;
    letter-spacing: 0.15em;
    background: linear-gradient(135deg, #a5b4fc 0%, #6366f1 50%, #3b82f6 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    filter: drop-shadow(0 2px 8px rgba(99, 102, 241, 0.2));
    margin-bottom: 0.5rem;
  }

  .subtitle {
    font-size: 1rem;
    color: var(--text-secondary);
    margin-bottom: 1.5rem;
  }

  /* Mode selector pill */
  .mode-selector {
    display: inline-flex;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid var(--card-border);
    padding: 4px;
    border-radius: 50px;
    box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.2);
  }

  .mode-btn {
    background: transparent;
    border: none;
    outline: none;
    color: var(--text-secondary);
    padding: 8px 20px;
    border-radius: 50px;
    font-size: 0.9rem;
    font-weight: 600;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .mode-btn.active {
    background: var(--primary-gradient);
    color: white;
    box-shadow: 0 4px 12px var(--primary-glow);
  }

  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--text-muted);
  }
  .mode-btn.active .dot.server {
    background: #a5b4fc;
  }
  .mode-btn.active .dot.client {
    background: #60a5fa;
  }

  /* Layout grids */
  .content-wrapper {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
  }

  .grid-layout {
    display: grid;
    grid-template-columns: 1fr 1.5fr;
    gap: 1.5rem;
  }

  .span-2 {
    grid-column: span 2;
  }

  /* Card styling */
  .card {
    padding: 1.5rem;
    display: flex;
    flex-direction: column;
    min-height: 250px;
  }

  .flex-col {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .card-header h2 {
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--text-primary);
  }

  /* Form controls */
  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .form-group label {
    font-size: 0.85rem;
    font-weight: 500;
    color: var(--text-secondary);
  }

  .form-input {
    background: rgba(0, 0, 0, 0.2);
    border: 1px solid var(--card-border);
    border-radius: 8px;
    padding: 12px 16px;
    color: var(--text-primary);
    font-size: 1rem;
    outline: none;
  }

  .form-input:focus:not(:disabled) {
    border-color: #6366f1;
    box-shadow: 0 0 0 2px var(--primary-glow);
  }

  .form-input:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  /* Buttons */
  .action-btn {
    border: none;
    border-radius: 8px;
    padding: 12px 20px;
    font-weight: 600;
    font-size: 1rem;
    cursor: pointer;
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  }

  .btn-primary {
    background: var(--primary-gradient);
    color: white;
  }
  .btn-primary:hover {
    background: var(--primary-hover-gradient);
    box-shadow: 0 6px 16px var(--primary-glow);
    transform: translateY(-1px);
  }

  .btn-danger {
    background: linear-gradient(135deg, var(--accent-danger) 0%, #be123c 100%);
    color: white;
  }
  .btn-danger:hover {
    background: linear-gradient(135deg, #e11d48 0%, #9f1239 100%);
    box-shadow: 0 6px 16px var(--accent-danger-glow);
    transform: translateY(-1px);
  }

  /* Status Badges */
  .status-badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 10px;
    border-radius: 50px;
    font-size: 0.8rem;
    font-weight: 600;
    border: 1px solid transparent;
  }

  .status-badge.active, .status-badge.status-connected {
    background: rgba(16, 185, 129, 0.1);
    color: var(--accent-success);
    border-color: rgba(16, 185, 129, 0.2);
  }
  .status-badge.active .pulse-dot, .status-badge.status-connected .pulse-dot {
    background: var(--accent-success);
    box-shadow: 0 0 8px var(--accent-success-glow);
    animation: pulse 1.5s infinite;
  }

  .status-badge.inactive, .status-badge.status-idle, .status-badge.status-disconnected {
    background: rgba(239, 68, 68, 0.1);
    color: var(--accent-danger);
    border-color: rgba(239, 68, 68, 0.2);
  }
  .status-badge.inactive .pulse-dot, .status-badge.status-idle .pulse-dot, .status-badge.status-disconnected .pulse-dot {
    background: var(--accent-danger);
    box-shadow: 0 0 8px var(--accent-danger-glow);
  }

  .status-badge.status-connecting {
    background: rgba(245, 158, 11, 0.1);
    color: var(--accent-warning);
    border-color: rgba(245, 158, 11, 0.2);
  }
  .status-badge.status-connecting .pulse-dot {
    background: var(--accent-warning);
    box-shadow: 0 0 8px var(--accent-warning-glow);
    animation: pulse 1.5s infinite;
  }

  /* Typing Canvas */
  .typing-card {
    min-height: 250px;
  }
  
  .typing-area {
    background: rgba(0, 0, 0, 0.25);
    border: 1px solid var(--card-border);
    border-radius: 12px;
    padding: 1rem;
    color: var(--text-primary);
    font-size: 1.1rem;
    font-family: inherit;
    resize: none;
    outline: none;
    flex-grow: 1;
    line-height: 1.6;
  }

  .typing-card.enabled .typing-area:focus {
    border-color: #6366f1;
    box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.3), 0 0 0 1px var(--primary-glow);
  }

  .typing-card.disabled {
    opacity: 0.5;
  }
  .typing-card.disabled .typing-area {
    cursor: not-allowed;
  }

  .typing-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 0.8rem;
    color: var(--text-muted);
  }

  .clear-btn {
    background: transparent;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    font-weight: 500;
    text-decoration: underline;
  }
  .clear-btn:hover {
    color: var(--text-primary);
  }

  /* Live broadcasting notification */
  .live-indicator {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 0.75rem;
    font-weight: 700;
    color: #818cf8;
    background: rgba(99, 102, 241, 0.1);
    padding: 4px 8px;
    border-radius: 4px;
    border: 1px solid rgba(99, 102, 241, 0.2);
  }

  .live-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: #6366f1;
    box-shadow: 0 0 8px #6366f1;
    animation: flash 0.3s infinite alternate;
  }

  /* Connections list styling */
  .connections-list {
    min-height: 100px;
    background: rgba(0, 0, 0, 0.15);
    border-radius: 12px;
    border: 1px solid var(--card-border);
    padding: 1rem;
    display: flex;
    flex-direction: column;
    justify-content: center;
  }

  .empty-state {
    text-align: center;
    color: var(--text-secondary);
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .small-hint {
    font-size: 0.8rem;
    color: var(--text-muted);
  }

  .client-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 0.75rem;
  }

  .client-pill {
    background: rgba(255, 255, 255, 0.03);
    border: 1px solid rgba(255, 255, 255, 0.05);
    padding: 10px 14px;
    border-radius: 8px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .client-ip {
    font-weight: 600;
    font-size: 0.9rem;
    color: var(--text-primary);
  }

  .client-time {
    font-size: 0.75rem;
    color: var(--text-muted);
  }

  /* Logs box */
  .log-section {
    margin-top: 0.75rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .no-margin-top {
    margin-top: 0;
  }

  .log-section h3 {
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text-secondary);
  }

  .log-box {
    background: rgba(0, 0, 0, 0.3);
    border: 1px solid var(--card-border);
    border-radius: 8px;
    height: 120px;
    overflow-y: auto;
    padding: 10px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-family: monospace;
    font-size: 0.8rem;
  }

  .large-log-box {
    height: 180px;
  }

  .log-entry {
    display: flex;
    gap: 8px;
    line-height: 1.4;
  }

  .log-time {
    color: var(--text-muted);
    flex-shrink: 0;
  }

  .log-msg {
    color: #c7d2fe;
    word-break: break-all;
  }

  /* Client description details */
  .description-card {
    justify-content: flex-start;
  }

  .description-body {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    line-height: 1.5;
    color: var(--text-secondary);
    font-size: 0.95rem;
  }

  .alert-box {
    background: rgba(59, 130, 246, 0.1);
    border: 1px solid rgba(59, 130, 246, 0.2);
    padding: 12px;
    border-radius: 8px;
    color: #93c5fd;
  }

  .success-box {
    background: rgba(16, 185, 129, 0.15);
    border: 1px solid rgba(16, 185, 129, 0.3);
    padding: 10px 14px;
    border-radius: 8px;
    color: #6ee7b7;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .pulse-dot-green {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--accent-success);
    box-shadow: 0 0 8px var(--accent-success);
    animation: pulse 1.5s infinite;
  }

  /* Animations */
  @keyframes pulse {
    0% {
      transform: scale(0.95);
      box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7);
    }
    70% {
      transform: scale(1);
      box-shadow: 0 0 0 6px rgba(16, 185, 129, 0);
    }
    100% {
      transform: scale(0.95);
      box-shadow: 0 0 0 0 rgba(16, 185, 129, 0);
    }
  }

  @keyframes flash {
    from {
      opacity: 0.3;
    }
    to {
      opacity: 1;
    }
  }

  @media (max-width: 768px) {
    .grid-layout {
      grid-template-columns: 1fr;
    }
    .span-2 {
      grid-column: span 1;
    }
  }
</style>
