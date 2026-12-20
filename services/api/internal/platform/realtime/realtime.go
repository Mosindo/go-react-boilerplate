// Package realtime pushes server events to connected clients over WebSocket.
//
// The hub is process-local: with several API replicas, replace Hub.Publish
// with a fan-out through Postgres LISTEN/NOTIFY or a message broker. Features
// depend only on the Publisher interface.
package realtime

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"example.com/api/internal/platform/authtoken"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Event types sent to clients.
const (
	EventMessageCreated      = "message.created"
	EventConversationRead    = "conversation.read"
	EventConversationRemoved = "conversation.removed"
	EventMatchCreated        = "match.created"
	EventNotificationCreated = "notification.created"
)

// Event is the wire format of a server push.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher sends events to every connection of a user.
type Publisher interface {
	Publish(userID string, event Event)
}

// Nop discards events (used in tests).
type Nop struct{}

func (Nop) Publish(string, Event) {}

const (
	authTimeout     = 10 * time.Second
	writeTimeout    = 10 * time.Second
	pongWait        = 60 * time.Second
	pingInterval    = 30 * time.Second
	sendBuffer      = 32
	maxInboundSize  = 4096
	maxConnsPerUser = 10
	// CloseTooManyConnections is sent when a user has too many open sockets.
	CloseTooManyConnections = 4429
	// CloseUnauthorized is sent when the auth handshake fails.
	CloseUnauthorized = 4401
)

type client struct {
	userID string
	send   chan []byte
	mu     sync.Mutex
	closed bool
}

// trySend queues a payload without blocking. It returns false when the
// client is closed or its buffer is full.
func (c *client) trySend(payload []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	select {
	case c.send <- payload:
		return true
	default:
		return false
	}
}

func (c *client) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		c.closed = true
		close(c.send)
	}
}

// Hub tracks live connections per user.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*client]struct{}
	secret  []byte
	upgrade websocket.Upgrader
}

// NewHub creates a hub verifying access tokens with secret.
func NewHub(secret []byte) *Hub {
	return &Hub{
		clients: make(map[string]map[*client]struct{}),
		secret:  secret,
		upgrade: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication happens through an explicit token message, never
			// through ambient cookies, so cross-origin connections cannot act
			// on behalf of a user.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

// Publish implements Publisher. Slow clients are dropped rather than blocking.
func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","error":%q}`, err.Error())
		return
	}
	h.mu.RLock()
	targets := make([]*client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		if !c.trySend(payload) {
			h.remove(c)
		}
	}
}

// ConnectionCount returns the number of live connections for a user.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}

// add registers a client; it refuses past maxConnsPerUser so a single
// account cannot exhaust server resources.
func (h *Hub) add(c *client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.userID] == nil {
		h.clients[c.userID] = make(map[*client]struct{})
	}
	if len(h.clients[c.userID]) >= maxConnsPerUser {
		return false
	}
	h.clients[c.userID][c] = struct{}{}
	return true
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	if set, ok := h.clients[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
	h.mu.Unlock()
	c.close()
}

type authMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Handler upgrades the request and runs the connection.
func (h *Hub) Handler(c *gin.Context) {
	conn, err := h.upgrade.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(maxInboundSize)

	_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
	var msg authMessage
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "auth" {
		closeWith(conn, CloseUnauthorized, "authentication required")
		return
	}
	claims, err := authtoken.Parse(h.secret, msg.Token)
	if err != nil {
		closeWith(conn, CloseUnauthorized, "invalid token")
		return
	}

	cl := &client{userID: claims.UserID, send: make(chan []byte, sendBuffer)}
	if !h.add(cl) {
		closeWith(conn, CloseTooManyConnections, "too many connections")
		return
	}

	ready, _ := json.Marshal(Event{Type: "ready"})
	cl.trySend(ready)

	go h.writeLoop(conn, cl)
	h.readLoop(conn, cl)
}

func (h *Hub) readLoop(conn *websocket.Conn, cl *client) {
	defer func() {
		h.remove(cl)
		conn.Close()
	}()
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		// Clients do not send commands after auth; reading keeps the pong
		// handler running and detects disconnects.
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) writeLoop(conn *websocket.Conn, cl *client) {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()
	for {
		select {
		case payload, ok := <-cl.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func closeWith(conn *websocket.Conn, code int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
	conn.Close()
}
