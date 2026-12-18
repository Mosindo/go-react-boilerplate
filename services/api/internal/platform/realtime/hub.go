// Package realtime pushes per-user events (new message, read receipt, new
// match, notification) over WebSockets.
//
// Authentication uses one-time tickets: the client obtains a ticket through an
// authenticated REST call, then opens /realtime?ticket=... . This avoids
// putting long-lived bearer tokens in URLs (browsers cannot set headers on
// WebSocket requests).
//
// The hub is in-memory and therefore scoped to one API instance. Running
// several instances would require a shared fan-out (e.g. Postgres
// LISTEN/NOTIFY or Redis pub/sub) behind the same Publisher interface.
package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	ticketTTL      = 30 * time.Second
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 25 * time.Second
	sendBuffer     = 32
	maxConnPerUser = 5
)

// Event is the JSON frame sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher is what feature services depend on.
type Publisher interface {
	Publish(userID string, event Event)
}

type client struct {
	userID string
	send   chan []byte
}

type ticket struct {
	userID    string
	expiresAt time.Time
}

type Hub struct {
	mu       sync.RWMutex
	clients  map[string]map[*client]struct{}
	ticketMu sync.Mutex
	tickets  map[string]ticket
	upgrader websocket.Upgrader
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*client]struct{}),
		tickets: make(map[string]ticket),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication relies on a single-use ticket obtained with a bearer
			// token (never a cookie), so cross-site WebSocket hijacking is not
			// possible and native apps, which send no Origin, are accepted.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

// IssueTicket creates a single-use ticket valid for a few seconds.
func (h *Hub) IssueTicket(userID string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	value := base64.RawURLEncoding.EncodeToString(buf)
	now := time.Now()

	h.ticketMu.Lock()
	defer h.ticketMu.Unlock()
	for key, t := range h.tickets {
		if now.After(t.expiresAt) {
			delete(h.tickets, key)
		}
	}
	h.tickets[value] = ticket{userID: userID, expiresAt: now.Add(ticketTTL)}
	return value, nil
}

func (h *Hub) redeem(value string) (string, bool) {
	h.ticketMu.Lock()
	defer h.ticketMu.Unlock()
	t, ok := h.tickets[value]
	if !ok {
		return "", false
	}
	delete(h.tickets, value)
	if time.Now().After(t.expiresAt) {
		return "", false
	}
	return t.userID, true
}

// Publish delivers an event to every open connection of userID. Slow clients
// whose buffer is full are skipped rather than blocking the caller.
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

// Disconnect closes all connections of a user (logout everywhere, deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		close(c.send)
	}
	delete(h.clients, userID)
}

func (h *Hub) register(c *client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	set := h.clients[c.userID]
	if set == nil {
		set = make(map[*client]struct{})
		h.clients[c.userID] = set
	}
	if len(set) >= maxConnPerUser {
		return false
	}
	set[c] = struct{}{}
	return true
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

// TicketHandler issues a ticket for the authenticated user.
func (h *Hub) TicketHandler(c *gin.Context) {
	value, err := h.IssueTicket(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue ticket"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, gin.H{"ticket": value, "expiresInSeconds": int(ticketTTL.Seconds())})
}

// ServeWS upgrades the connection after redeeming the ticket.
func (h *Hub) ServeWS(c *gin.Context) {
	userID, ok := h.redeem(c.Query("ticket"))
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid ticket"})
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	cl := &client{userID: userID, send: make(chan []byte, sendBuffer)}
	if !h.register(cl) {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "too many connections"), time.Now().Add(writeWait))
		conn.Close()
		return
	}
	go h.writePump(conn, cl)
	h.readPump(conn, cl)
}

// readPump only handles keep-alive; clients never send data frames.
func (h *Hub) readPump(conn *websocket.Conn, c *client) {
	defer func() {
		h.unregister(c)
		conn.Close()
	}()
	conn.SetReadLimit(512)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf(`{"event":"realtime_read_error","error":%q}`, err.Error())
			}
			return
		}
	}
}

func (h *Hub) writePump(conn *websocket.Conn, c *client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()
	ready, _ := json.Marshal(Event{Type: "ready"})
	_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
	if err := conn.WriteMessage(websocket.TextMessage, ready); err != nil {
		return
	}
	for {
		select {
		case payload, ok := <-c.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
