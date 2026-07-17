// Package websocket provides real-time communication for mock interview rooms.
package websocket

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	gorillaws "github.com/gorilla/websocket"
)

var upgrader = gorillaws.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Configured via CORS at the router level
	},
}

// MessageType represents the type of WebSocket message.
type MessageType string

const (
	MsgCodeUpdate  MessageType = "code_update"
	MsgCursorMove  MessageType = "cursor_move"
	MsgChatMessage MessageType = "chat_message"
	MsgRunCode     MessageType = "run_code"
	MsgCodeResult  MessageType = "code_result"
	MsgUserJoined  MessageType = "user_joined"
	MsgUserLeft    MessageType = "user_left"
	MsgSessionEnd  MessageType = "session_end"
)

// Message represents a WebSocket message.
type Message struct {
	Type      MessageType    `json:"type"`
	UserID    string         `json:"user_id"`
	Username  string         `json:"username"`
	Payload   json.RawMessage `json:"payload"`
	Timestamp int64          `json:"timestamp"`
}

// Client represents a connected WebSocket user.
type Client struct {
	hub      *Hub
	conn     *gorillaws.Conn
	send     chan []byte
	roomCode string
	userID   uuid.UUID
	username string
}

// Hub manages all WebSocket rooms.
type Hub struct {
	mu     sync.RWMutex
	rooms  map[string]*Room
	logger *slog.Logger
}

// Room represents a mock interview room with connected clients.
type Room struct {
	code    string
	clients map[*Client]bool
	mu      sync.RWMutex
}

// NewHub creates a new WebSocket hub.
func NewHub(logger *slog.Logger) *Hub {
	return &Hub{
		rooms:  make(map[string]*Room),
		logger: logger,
	}
}

// HandleWebSocket upgrades an HTTP connection to WebSocket and joins a room.
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request, roomCode string, userID uuid.UUID, username string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("websocket upgrade failed", "error", err)
		return
	}

	client := &Client{
		hub:      h,
		conn:     conn,
		send:     make(chan []byte, 256),
		roomCode: roomCode,
		userID:   userID,
		username: username,
	}

	h.joinRoom(client)

	// Notify room that user joined
	joinMsg, _ := json.Marshal(Message{
		Type:      MsgUserJoined,
		UserID:    userID.String(),
		Username:  username,
		Timestamp: time.Now().UnixMilli(),
	})
	h.broadcastToRoom(roomCode, joinMsg, client)

	// Start read and write pumps
	go client.writePump()
	go client.readPump()
}

// joinRoom adds a client to a room, creating it if needed.
func (h *Hub) joinRoom(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	room, exists := h.rooms[client.roomCode]
	if !exists {
		room = &Room{
			code:    client.roomCode,
			clients: make(map[*Client]bool),
		}
		h.rooms[client.roomCode] = room
	}

	room.mu.Lock()
	room.clients[client] = true
	room.mu.Unlock()

	h.logger.Info("client joined room",
		"room", client.roomCode,
		"user", client.username,
	)
}

// leaveRoom removes a client from a room.
func (h *Hub) leaveRoom(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	room, exists := h.rooms[client.roomCode]
	if !exists {
		return
	}

	room.mu.Lock()
	delete(room.clients, client)
	empty := len(room.clients) == 0
	room.mu.Unlock()

	// Clean up empty rooms
	if empty {
		delete(h.rooms, client.roomCode)
	}

	// Notify room that user left
	leaveMsg, _ := json.Marshal(Message{
		Type:      MsgUserLeft,
		UserID:    client.userID.String(),
		Username:  client.username,
		Timestamp: time.Now().UnixMilli(),
	})
	h.broadcastToRoom(client.roomCode, leaveMsg, client)

	h.logger.Info("client left room",
		"room", client.roomCode,
		"user", client.username,
	)
}

// broadcastToRoom sends a message to all clients in a room except the sender.
func (h *Hub) broadcastToRoom(roomCode string, message []byte, sender *Client) {
	h.mu.RLock()
	room, exists := h.rooms[roomCode]
	h.mu.RUnlock()

	if !exists {
		return
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	for client := range room.clients {
		if client != sender {
			select {
			case client.send <- message:
			default:
				close(client.send)
				delete(room.clients, client)
			}
		}
	}
}

// GetRoomClients returns the number of clients in a room.
func (h *Hub) GetRoomClients(roomCode string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	room, exists := h.rooms[roomCode]
	if !exists {
		return 0
	}

	room.mu.RLock()
	defer room.mu.RUnlock()

	return len(room.clients)
}

// readPump reads messages from the WebSocket connection.
func (c *Client) readPump() {
	defer func() {
		c.hub.leaveRoom(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(64 * 1024) // 64KB max message size
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		// Parse and re-stamp the message
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msg.UserID = c.userID.String()
		msg.Username = c.username
		msg.Timestamp = time.Now().UnixMilli()

		stamped, err := json.Marshal(msg)
		if err != nil {
			continue
		}

		c.hub.broadcastToRoom(c.roomCode, stamped, c)
	}
}

// writePump writes messages to the WebSocket connection.
func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(gorillaws.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(gorillaws.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Batch queued messages
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(gorillaws.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
