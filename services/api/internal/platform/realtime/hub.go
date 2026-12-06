// Package realtime pushes server events (new messages, matches, notifications)
// to connected clients over WebSocket. The hub is in-memory: with several API
// instances, replace Hub.Publish fan-out with a shared bus (e.g. Postgres
// LISTEN/NOTIFY or Redis) behind the same Publisher interface.
package realtime

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Event is the JSON envelope sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher is what features depend on to emit events.
type Publisher interface {
	Publish(userID string, event Event)
}

const (
	authTimeout    = 10 * time.Second
	writeTimeout   = 10 * time.Second
	pongTimeout    = 60 * time.Second
	pingInterval   = 25 * time.Second
	maxMessageSize = 4096
	sendBuffer     = 32
)

type client struct {
	userID    string
	sessionID string
	send      chan []byte
}

type Hub struct {
	mu        sync.RWMutex
	clients   map[string]map[*client]struct{}
	validator *middleware.TokenValidator
	upgrader  websocket.Upgrader
}

func NewHub(validator *middleware.TokenValidator) *Hub {
	return &Hub{
		clients:   make(map[string]map[*client]struct{}),
		validator: validator,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			// Authentication is token-based (first frame), never cookie-based,
			// so cross-site WebSocket hijacking cannot ride an ambient session.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

// Publish delivers an event to every live connection of userID. Slow consumers
// are dropped instead of blocking the publisher.
func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		select {
		case c.send <- payload:
		default:
		}
	}
}

// Disconnect closes all connections for a user (logout everywhere, deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		close(c.send)
	}
	delete(h.clients, userID)
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.userID] == nil {
		h.clients[c.userID] = make(map[*client]struct{})
	}
	h.clients[c.userID][c] = struct{}{}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set := h.clients[c.userID]
	if _, ok := set[c]; !ok {
		return
	}
	delete(set, c)
	close(c.send)
	if len(set) == 0 {
		delete(h.clients, c.userID)
	}
}

type authFrame struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Handler upgrades GET /ws. The first client frame must be
// {"type":"auth","token":"<access token>"}; the token never travels in the URL.
func (h *Hub) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		conn.SetReadLimit(maxMessageSize)

		_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
		var frame authFrame
		if err := conn.ReadJSON(&frame); err != nil || frame.Type != "auth" {
			closeWith(conn, websocket.ClosePolicyViolation, "auth required")
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		identity, err := h.validator.Validate(ctx, frame.Token)
		cancel()
		if err != nil {
			closeWith(conn, 4401, "invalid token")
			return
		}

		cl := &client{userID: identity.UserID, sessionID: identity.SessionID, send: make(chan []byte, sendBuffer)}
		h.register(cl)
		ready, _ := json.Marshal(Event{Type: "ready"})
		cl.send <- ready

		go h.writePump(conn, cl)
		h.readPump(conn, cl)
	}
}

func (h *Hub) readPump(conn *websocket.Conn, cl *client) {
	defer func() {
		h.unregister(cl)
		_ = conn.Close()
	}()
	_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})
	for {
		// Clients only send keep-alive frames; content is ignored.
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	}
}

func (h *Hub) writePump(conn *websocket.Conn, cl *client) {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		_ = conn.Close()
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
	deadline := time.Now().Add(time.Second)
	if err := conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), deadline); err != nil {
		log.Printf(`{"event":"ws_close_error","error":%q}`, err.Error())
	}
	_ = conn.Close()
}

// Noop is a Publisher that drops events (CLI tools such as the seeder).
type Noop struct{}

func (Noop) Publish(string, Event) {}
