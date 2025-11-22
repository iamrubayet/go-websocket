# Go WebSocket Chat Server

A real-time WebSocket chat server implementation in Go, demonstrating the core concepts of WebSocket communication, connection pooling, and message broadcasting.

## 📋 Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [How It Works](#how-it-works)
- [Getting Started](#getting-started)
- [API Reference](#api-reference)
- [Testing](#testing)
- [Learning Resources](#learning-resources)

## 🎯 Overview

This project is a learning-focused WebSocket server built with Go that supports:
- **Real-time bi-directional communication** between server and multiple clients
- **Connection pooling** to manage multiple concurrent WebSocket connections
- **Message broadcasting** to all connected clients
- **Automatic connection lifecycle management** (register, unregister, cleanup)

## 🏗️ Architecture

### High-Level Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client Layer                            │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐       │
│  │ Client 1 │  │ Client 2 │  │ Client 3 │  │ Client N │       │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘       │
│       │             │             │             │               │
│       └─────────────┴─────────────┴─────────────┘               │
│                         │                                        │
│                    WebSocket                                     │
│                   Connections                                    │
└─────────────────────────┼────────────────────────────────────────┘
                          │
┌─────────────────────────┼────────────────────────────────────────┐
│                    HTTP Server (:9000)                           │
│                         │                                        │
│                  ┌──────▼──────┐                                │
│                  │   /ws       │                                │
│                  │  Endpoint   │                                │
│                  └──────┬──────┘                                │
│                         │                                        │
│                  ┌──────▼──────┐                                │
│                  │   Upgrade   │                                │
│                  │  Handler    │                                │
│                  └──────┬──────┘                                │
└─────────────────────────┼────────────────────────────────────────┘
                          │
┌─────────────────────────┼────────────────────────────────────────┐
│                    Connection Pool                               │
│                         │                                        │
│         ┌───────────────┼───────────────┐                       │
│         │               │               │                       │
│    ┌────▼─────┐  ┌──────▼──────┐  ┌────▼─────┐                │
│    │ Register │  │  Broadcast  │  │Unregister│                │
│    │ Channel  │  │   Channel   │  │ Channel  │                │
│    └────┬─────┘  └──────┬──────┘  └────┬─────┘                │
│         │               │               │                       │
│         └───────────────┼───────────────┘                       │
│                    ┌────▼────┐                                  │
│                    │  Pool   │                                  │
│                    │ Manager │                                  │
│                    └────┬────┘                                  │
│                         │                                        │
│              ┌──────────▼──────────┐                            │
│              │   Active Clients    │                            │
│              │  Map[*Client]bool   │                            │
│              └─────────────────────┘                            │
└──────────────────────────────────────────────────────────────────┘
```

### Component Interaction Flow

```
┌────────┐                                              ┌────────┐
│ Client │                                              │ Server │
└───┬────┘                                              └───┬────┘
    │                                                       │
    │  1. HTTP Request to /ws                              │
    │──────────────────────────────────────────────────────>│
    │                                                       │
    │                                   2. Upgrade to WS   │
    │<──────────────────────────────────────────────────────│
    │                                                       │
    │                                    3. Create Client   │
    │                                      Object           │
    │                                                       │
    │                                    4. Register ───────>│──────┐
    │                                       Client          │      │
    │                                                       │      │
    │  5. Welcome Message                                  │      │
    │<──────────────────────────────────────────────────────│<─────┘
    │                                                       │
    │  6. Send Message                                     │
    │──────────────────────────────────────────────────────>│
    │                                                       │
    │                                    7. Broadcast ──────>│──────┐
    │                                       to all          │      │
    │                                                       │      │
    │  8. Receive Broadcasted Message                      │      │
    │<──────────────────────────────────────────────────────│<─────┘
    │                                                       │
    │  9. Disconnect                                       │
    │──────────────────────────────────────────────────────>│
    │                                                       │
    │                                   10. Unregister ─────>│──────┐
    │                                       Client          │      │
    │                                   11. Notify others   │      │
    │                                                       │<─────┘
```

## 📁 Project Structure

```
go-websocket/
├── main.go                 # Entry point, HTTP server setup
├── go.mod                  # Go module dependencies
└── websocket/
    ├── websocket.go        # WebSocket upgrader logic
    ├── client.go           # Client structure and read handler
    └── pool.go             # Connection pool and broadcast logic
```

### File Responsibilities

| File | Purpose |
|------|---------|
| `main.go` | Initializes the HTTP server, sets up routes, and starts the connection pool |
| `websocket/websocket.go` | Handles HTTP to WebSocket protocol upgrade |
| `websocket/client.go` | Defines the Client structure and handles reading messages from clients |
| `websocket/pool.go` | Manages the connection pool, registers/unregisters clients, and broadcasts messages |

## 🔧 How It Works

### 1. Server Startup

```go
func main() {
    setupRoutes()
    log.Println("Chat server started on :9000")
    http.ListenAndServe(":9000", nil)
}
```

- Server starts on port `9000`
- Creates a connection pool
- Pool's `Start()` method runs in a goroutine to handle events

### 2. Connection Pool

The `Pool` manages all active WebSocket connections using **channels** for thread-safe communication:

```go
type Pool struct {
    Register   chan *Client    // Add new clients
    Unregister chan *Client    // Remove clients
    Clients    map[*Client]bool // Track active clients
    Broadcast  chan Message     // Send messages to all
}
```

**Key Concept:** Go channels provide safe concurrent communication between goroutines without explicit locks.

### 3. Client Connection Flow

#### Step 1: WebSocket Upgrade
```go
// HTTP connection is upgraded to WebSocket protocol
conn, err := customwebsocket.Upgrade(w, r)
```

#### Step 2: Client Registration
```go
client := &customwebsocket.Client{Conn: conn, Pool: pool}
pool.Register <- client  // Send to registration channel
```

#### Step 3: Start Reading
```go
go client.Read()  // Goroutine continuously reads messages
```

### 4. Message Broadcasting

When a client sends a message:

```go
// Client reads message
msgType, msg, err := c.Conn.ReadMessage()

// Sends to broadcast channel
c.Pool.Broadcast <- Message{Type: msgType, Body: string(msg)}

// Pool broadcasts to all clients
for client := range pool.Clients {
    client.Conn.WriteJSON(message)
}
```

### 5. Connection Cleanup

When a client disconnects:

```go
defer func() {
    c.Pool.Unregister <- c  // Send to unregister channel
    c.Conn.Close()           // Close WebSocket connection
}()
```

## 🚀 Getting Started

### Prerequisites

- **Go 1.25.4** or higher
- Basic understanding of Go and WebSockets

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/iamrubayet/chatserver.git
   cd go-websocket
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Run the server:**
   ```bash
   go run main.go
   ```

   You should see:
   ```
   Chat server started on :9000
   ```

### Testing the WebSocket Server

#### Option 1: Using Browser Console

1. Open your browser's Developer Console (F12)
2. Connect to the WebSocket server:

```javascript
// Connect to the server
const ws = new WebSocket('ws://localhost:9000/ws');

// Handle connection open
ws.onopen = () => {
    console.log('Connected to WebSocket server');
};

// Handle incoming messages
ws.onmessage = (event) => {
    console.log('Received:', event.data);
};

// Send a message
ws.send('Hello from browser!');

// Close connection
ws.close();
```

#### Option 2: Using `wscat` CLI Tool

```bash
# Install wscat
npm install -g wscat

# Connect to server
wscat -c ws://localhost:9000/ws

# Type messages and press Enter to send
```

#### Option 3: Using HTML Client

Create an `index.html` file:

```html
<!DOCTYPE html>
<html>
<head>
    <title>WebSocket Chat</title>
</head>
<body>
    <h1>WebSocket Chat Client</h1>
    <div id="messages"></div>
    <input type="text" id="messageInput" placeholder="Type a message...">
    <button onclick="sendMessage()">Send</button>

    <script>
        const ws = new WebSocket('ws://localhost:9000/ws');
        const messagesDiv = document.getElementById('messages');
        
        ws.onmessage = (event) => {
            const msg = document.createElement('div');
            msg.textContent = event.data;
            messagesDiv.appendChild(msg);
        };

        function sendMessage() {
            const input = document.getElementById('messageInput');
            ws.send(input.value);
            input.value = '';
        }
    </script>
</body>
</html>
```

Open multiple browser tabs with this HTML file to test multi-client broadcasting.

## 📚 API Reference

### WebSocket Endpoint

**Endpoint:** `ws://localhost:9000/ws`

**Protocol:** WebSocket

**Connection:** Upgraded from HTTP

### Message Format

```json
{
    "type": 1,
    "body": "Message content"
}
```

- `type`: Message type (1 = text message)
- `body`: The actual message content (string)

### Server Events

| Event | Description | Message |
|-------|-------------|---------|
| **Connect** | Client successfully connects | `{"type": 1, "body": "Welcome to WebSocket Server!"}` |
| **Disconnect** | Client leaves | `{"type": 1, "body": "User left the server!"}` |
| **Broadcast** | Message sent to all clients | User's message |

## 🧪 Testing

### Manual Testing Steps

1. **Start the server:**
   ```bash
   go run main.go
   ```

2. **Open multiple browser tabs** and connect using the browser console method

3. **Send messages from one tab** and verify they appear in all other tabs

4. **Close a tab** and verify remaining tabs receive the "User left" message

5. **Check server logs** for connection pool size updates

### Expected Server Output

```
Chat server started on :9000
Size of Connection Pool: 1
Client in Pool: &{0xc0001...}
Size of Connection Pool: 2
Client in Pool: &{0xc0001...}
Sending message to all clients in Pool
Size of Connection Pool: 1
```

## 📖 Learning Resources

### Key Go Concepts Used

1. **Goroutines** - Lightweight threads for concurrent execution
2. **Channels** - Safe communication between goroutines
3. **Select Statement** - Multiplexing channel operations
4. **Defer** - Cleanup operations that run when function exits
5. **Maps** - Tracking active client connections

### WebSocket Concepts

- **Upgrade Process** - Converting HTTP to WebSocket protocol
- **Full-Duplex Communication** - Two-way simultaneous data flow
- **Message Framing** - How data is packaged and sent
- **Connection Lifecycle** - Open, message, close events

### Recommended Reading

- [Gorilla WebSocket Documentation](https://pkg.go.dev/github.com/gorilla/websocket)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [WebSocket Protocol RFC 6455](https://tools.ietf.org/html/rfc6455)

## 🔍 Code Walkthrough

### Understanding the Pool's Select Statement

```go
func (pool *Pool) Start() {
    for {
        select {
        case client := <-pool.Register:
            // New client connected
            pool.Clients[client] = true
            
        case client := <-pool.Unregister:
            // Client disconnected
            delete(pool.Clients, client)
            
        case message := <-pool.Broadcast:
            // Broadcast message to all
            for client := range pool.Clients {
                client.Conn.WriteJSON(message)
            }
        }
    }
}
```

**What's happening:**
- The `select` statement blocks until one of the channels receives data
- When data arrives on any channel, the corresponding case executes
- The loop continues forever, processing events as they occur
- This is Go's way of implementing an event-driven architecture

## 🛠️ Potential Improvements

This is a learning project, but here are ideas to extend it:

- [ ] Add user authentication and unique identifiers
- [ ] Implement private messaging between specific clients
- [ ] Add message persistence (database storage)
- [ ] Create chat rooms/channels
- [ ] Add typing indicators
- [ ] Implement reconnection logic
- [ ] Add rate limiting to prevent spam
- [ ] Add proper error handling and logging
- [ ] Write unit tests for components
- [ ] Add Docker containerization

## 🤝 Contributing

This is a learning project, but suggestions and improvements are welcome! Feel free to:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## 📝 License

This project is open source and available for learning purposes.

## 👤 Author

Created as a learning project to understand WebSocket communication patterns in Go.

---

