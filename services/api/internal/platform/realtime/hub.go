// Package realtime pushes server events (new messages, read receipts, new
// matches, notifications) to connected clients over WebSocket.
//
// The hub is process-local. To run several API replicas, implement
// Publisher on top of a shared bus (e.g. PostgreSQL LISTEN/NOTIFY or Redis)
// and keep the same event contract.
package realtime

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	authTimeout     = 10 * time.Second
	writeTimeout    = 10 * time.Second
	pongTimeout     = 60 * time.Second
	pingInterval    = 25 * time.Second
	maxMessageBytes = 4096
	sendBufferSize  = 64
	// maxConnectionsPerUser bounds the devices/tabs of one account. Beyond
	// it, the oldest connection is dropped.
	maxConnectionsPerUser = 10
)

// Event is the JSON envelope sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher delivers events to every live connection of a user.
type Publisher interface {
	Publish(userID string, evt Event)
}

// ErrUnavailable is returned by an Authenticator that could not check the
// token. The client then retries with a backoff instead of refreshing it.
var ErrUnavailable = errors.New("realtime: authentication unavailable")

// Identity is what a valid access token proves.
type Identity struct {
	UserID    string
	SessionID string
	ExpiresAt time.Time
}

// Authenticator validates an access token.
type Authenticator func(token string) (Identity, error)

type client struct {
	userID    string
	sessionID string
	seq       uint64
	send      chan []byte
	once      sync.Once
	done      chan struct{}
}

func (c *client) close() {
	c.once.Do(func() { close(c.done) })
}

type Hub struct {
	mu           sync.RWMutex
	clients      map[string]map[*client]struct{}
	nextSeq      uint64
	authenticate Authenticator
	onConnect    func(userID string)
	upgrader     websocket.Upgrader
}

// NewHub creates a hub. onConnect (optional) runs after a successful auth.
func NewHub(authenticate Authenticator, onConnect func(userID string)) *Hub {
	return &Hub{
		clients:      make(map[string]map[*client]struct{}),
		authenticate: authenticate,
		onConnect:    onConnect,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication happens with an explicit token frame, never with
			// ambient cookies, so cross-site WebSocket hijacking is not
			// possible and any origin may connect.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

func (h *Hub) Publish(userID string, evt Event) {
	payload, err := json.Marshal(evt)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q}`, evt.Type)
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		select {
		case c.send <- payload:
		default:
			// Slow consumer: drop the connection, the client will resync.
			c.close()
		}
	}
}

// Disconnect closes every connection of a user (e.g. account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		c.close()
	}
}

// DisconnectSession closes the connections opened by one session (sign-out);
// the user's other devices stay connected.
func (h *Hub) DisconnectSession(userID, sessionID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		if c.sessionID == sessionID {
			c.close()
		}
	}
}

// DisconnectOtherSessions closes every connection of a user except those of
// the given session (password change).
func (h *Hub) DisconnectOtherSessions(userID, keepSessionID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		if c.sessionID != keepSessionID {
			c.close()
		}
	}
}

// ConnectionCount returns the number of live connections for a user.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[c.userID]
	if !ok {
		set = make(map[*client]struct{})
		h.clients[c.userID] = set
	}
	if len(set) >= maxConnectionsPerUser {
		var oldest *client
		for other := range set {
			if oldest == nil || other.seq < oldest.seq {
				oldest = other
			}
		}
		delete(set, oldest)
		oldest.close()
	}
	h.nextSeq++
	c.seq = h.nextSeq
	set[c] = struct{}{}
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

type authFrame struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

var pong, _ = json.Marshal(Event{Type: "pong"})

// Handler upgrades the request and runs the connection. Protocol:
//  1. client sends {"type":"auth","token":"<access token>"} within 10s;
//  2. server replies {"type":"ready"} and then streams events;
//  3. client may send {"type":"ping"} at any time, answered by {"type":"pong"}:
//     apps cannot see protocol-level pings, so this is how they detect a
//     connection that died silently (e.g. switching from Wi-Fi to mobile data);
//  4. the connection is closed when the access token expires, the client
//     reconnects with a refreshed token.
func (h *Hub) Handler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		conn, err := h.upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
		if err != nil {
			return
		}
		conn.SetReadLimit(maxMessageBytes)

		_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
		var frame authFrame
		if err := conn.ReadJSON(&frame); err != nil || frame.Type != "auth" || frame.Token == "" {
			closeWith(conn, websocket.ClosePolicyViolation, "auth required")
			return
		}
		identity, err := h.authenticate(frame.Token)
		if errors.Is(err, ErrUnavailable) {
			closeWith(conn, websocket.CloseInternalServerErr, "unavailable")
			return
		}
		if err != nil {
			closeWith(conn, 4001, "invalid token")
			return
		}

		c := &client{userID: identity.UserID, sessionID: identity.SessionID, send: make(chan []byte, sendBufferSize), done: make(chan struct{})}
		h.register(c)
		defer h.unregister(c)
		if h.onConnect != nil {
			go h.onConnect(identity.UserID)
		}

		ready, _ := json.Marshal(Event{Type: "ready"})
		c.send <- ready

		go h.readLoop(conn, c)
		h.writeLoop(conn, c, identity.ExpiresAt)
	}
}

func (h *Hub) readLoop(conn *websocket.Conn, c *client) {
	defer c.close()
	_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})
	for {
		// Clients do not send commands besides keep-alives; reading keeps
		// control frames flowing and detects disconnects.
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
		var frame struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(payload, &frame) == nil && frame.Type == "ping" {
			select {
			case c.send <- pong:
			default: // Other events are queued: they prove the connection is alive.
			}
		}
	}
}

func (h *Hub) writeLoop(conn *websocket.Conn, c *client, expiresAt time.Time) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	expiry := time.NewTimer(time.Until(expiresAt))
	defer expiry.Stop()
	defer conn.Close()

	for {
		select {
		case <-c.done:
			closeWith(conn, websocket.CloseGoingAway, "closed")
			return
		case <-expiry.C:
			closeWith(conn, 4001, "token expired")
			return
		case payload := <-c.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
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
	_ = conn.Close()
}

// Nop is a Publisher that drops events (useful in tests).
type Nop struct{}

func (Nop) Publish(string, Event) {}
