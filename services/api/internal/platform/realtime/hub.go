// Package realtime pushes events (new messages, read receipts, matches) to
// connected clients over WebSocket.
//
// Protocol: the client opens GET /ws and must send {"type":"auth","token":"<access token>"}
// as its first frame within authTimeout. Tokens never travel in URLs, so they
// cannot leak into proxy or access logs. The server answers {"type":"ready"}
// and closes the socket when the access token expires; clients reconnect with
// a refreshed token.
//
// The hub is in-process: with several API replicas, Publish must be fanned
// out through a shared bus (for example PostgreSQL LISTEN/NOTIFY).
package realtime

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	authTimeout    = 10 * time.Second
	writeTimeout   = 10 * time.Second
	pongTimeout    = 60 * time.Second
	pingInterval   = 25 * time.Second
	maxInboundSize = 4096
	sendBuffer     = 64
)

// Event is any JSON-serializable payload with a "type" discriminator.
type Event map[string]any

// Authenticator validates an access token and returns the user id and expiry.
type Authenticator func(token string) (userID string, expiresAt time.Time, err error)

type client struct {
	userID string
	conn   *websocket.Conn
	send   chan []byte
	once   sync.Once
	done   chan struct{}
}

func (c *client) close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

type Hub struct {
	mu        sync.RWMutex
	clients   map[string]map[*client]struct{}
	auth      Authenticator
	onConnect func(userID string)
	upgrader  websocket.Upgrader
}

func NewHub(auth Authenticator, onConnect func(userID string)) *Hub {
	return &Hub{
		clients:   make(map[string]map[*client]struct{}),
		auth:      auth,
		onConnect: onConnect,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication is carried in the first frame rather than in
			// cookies, so cross-site socket hijacking cannot impersonate a user.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

// Publish delivers event to every live connection of userID. Slow consumers
// whose buffer is full are disconnected; they resync over REST on reconnect.
func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","error":%q}`, err.Error())
		return
	}
	h.mu.RLock()
	conns := make([]*client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		conns = append(conns, c)
	}
	h.mu.RUnlock()

	for _, c := range conns {
		select {
		case c.send <- payload:
		case <-c.done:
		default:
			c.close()
		}
	}
}

// IsOnline reports whether userID has at least one live connection.
func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

// Disconnect closes every connection of userID (logout, account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.RLock()
	conns := make([]*client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		conns = append(conns, c)
	}
	h.mu.RUnlock()
	for _, c := range conns {
		c.close()
	}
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
	if set, ok := h.clients[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
}

type inbound struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Handler upgrades the request and runs the connection until it closes.
func (h *Hub) Handler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		conn, err := h.upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
		if err != nil {
			return // the upgrader already wrote an HTTP error
		}
		conn.SetReadLimit(maxInboundSize)

		_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
		var first inbound
		if err := conn.ReadJSON(&first); err != nil || first.Type != "auth" {
			closeWith(conn, websocket.ClosePolicyViolation, "auth required")
			return
		}
		userID, expiresAt, err := h.auth(first.Token)
		if err != nil {
			closeWith(conn, 4401, "invalid token")
			return
		}

		c := &client{userID: userID, conn: conn, send: make(chan []byte, sendBuffer), done: make(chan struct{})}
		h.register(c)
		defer func() {
			h.unregister(c)
			c.close()
		}()
		if h.onConnect != nil {
			go h.onConnect(userID)
		}

		ready, _ := json.Marshal(Event{"type": "ready"})
		c.send <- ready

		go h.writeLoop(c, expiresAt)
		h.readLoop(c)
	}
}

func (h *Hub) readLoop(c *client) {
	_ = c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})
	for {
		// Clients do not send commands over the socket: every mutation goes
		// through the REST API so validation and authorization live in one place.
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
	}
}

func (h *Hub) writeLoop(c *client, expiresAt time.Time) {
	ping := time.NewTicker(pingInterval)
	expiry := time.NewTimer(time.Until(expiresAt))
	defer func() {
		ping.Stop()
		expiry.Stop()
		c.close()
	}()
	for {
		select {
		case <-c.done:
			return
		case msg := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ping.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-expiry.C:
			closeWith(c.conn, 4401, "token expired")
			return
		}
	}
}

func closeWith(conn *websocket.Conn, code int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
	_ = conn.Close()
}
