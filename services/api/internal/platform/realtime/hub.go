// Package realtime fans server events out to the WebSocket connections of a
// user. Features publish through the Publisher interface so they never depend
// on transport details.
package realtime

import (
	"encoding/json"
	"sync"
)

// Event is the envelope pushed to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

const (
	EventMessageCreated   = "message.created"
	EventConversationRead = "conversation.read"
	EventMatchCreated     = "match.created"
	EventMatchRemoved     = "match.removed"
	EventNotification     = "notification.created"
)

// Publisher is what feature services depend on.
type Publisher interface {
	Publish(userID string, event Event)
}

// Client is one live connection. Send must never block the hub.
type Client struct {
	UserID string
	send   chan []byte
	once   sync.Once
}

func NewClient(userID string, buffer int) *Client {
	return &Client{UserID: userID, send: make(chan []byte, buffer)}
}

// Messages is the outbound queue consumed by the connection writer.
func (c *Client) Messages() <-chan []byte { return c.send }

func (c *Client) close() { c.once.Do(func() { close(c.send) }) }

// Hub keeps an in-process registry of connections per user. With multiple API
// replicas, swap it for an implementation backed by Postgres LISTEN/NOTIFY or
// Redis pub/sub; the Publisher interface stays the same.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]struct{})}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[c.UserID]
	if !ok {
		set = make(map[*Client]struct{})
		h.clients[c.UserID] = set
	}
	set[c] = struct{}{}
}

// RegisterLimited registers c unless the user already has max connections;
// the check and insert are atomic.
func (h *Hub) RegisterLimited(c *Client, max int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[c.UserID]
	if !ok {
		set = make(map[*Client]struct{})
		h.clients[c.UserID] = set
	}
	if len(set) >= max {
		return false
	}
	set[c] = struct{}{}
	return true
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[c.UserID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.UserID)
		}
	}
	c.close()
}

// Publish delivers to every connection of the user. Slow consumers whose
// buffer is full are dropped (they reconnect and resync over REST).
func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.RLock()
	var slow []*Client
	for c := range h.clients[userID] {
		select {
		case c.send <- payload:
		default:
			slow = append(slow, c)
		}
	}
	h.mu.RUnlock()
	for _, c := range slow {
		h.Unregister(c)
	}
}

// DisconnectUser closes every connection of a user (logout, deletion).
func (h *Hub) DisconnectUser(userID string) {
	h.mu.Lock()
	set := h.clients[userID]
	delete(h.clients, userID)
	h.mu.Unlock()
	for c := range set {
		c.close()
	}
}

// ConnectionCount is used by tests and diagnostics.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}

// Noop discards events (used in tests that don't exercise realtime).
type Noop struct{}

func (Noop) Publish(string, Event) {}
