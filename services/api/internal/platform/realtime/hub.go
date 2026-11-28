// Package realtime pushes server events (new messages, matches, read
// receipts, notifications) to connected clients over WebSocket.
//
// The hub is in-process: it is correct for a single API instance. Running
// several instances requires fanning events out through a shared broker
// (PostgreSQL LISTEN/NOTIFY or Redis) — see README, "Scaling".
package realtime

import (
	"encoding/json"
	"sync"
	"time"
)

// Event is a message pushed to a user's devices.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
	At   string `json:"at"`
}

// Publisher is the port features depend on.
type Publisher interface {
	Publish(userID string, eventType string, data any)
}

type client struct {
	userID    string
	sessionID string
	send      chan []byte
}

// Hub tracks live connections per user.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*client]struct{})}
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[c.userID]
	if !ok {
		set = make(map[*client]struct{})
		h.clients[c.userID] = set
	}
	set[c] = struct{}{}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[c.userID]; ok {
		if _, present := set[c]; present {
			delete(set, c)
			close(c.send)
		}
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
}

// Publish sends an event to every connection of userID. Slow consumers are
// skipped rather than blocking the publisher; they resynchronise over REST.
func (h *Hub) Publish(userID string, eventType string, data any) {
	payload, err := json.Marshal(Event{Type: eventType, Data: data, At: time.Now().UTC().Format(time.RFC3339Nano)})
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

// Disconnect closes every connection of a user (account deletion, reset).
func (h *Hub) Disconnect(userID string) {
	h.disconnectWhere(func(c *client) bool { return c.userID == userID })
}

// DisconnectSession closes the connections opened with a session (logout).
func (h *Hub) DisconnectSession(sessionID string) {
	h.disconnectWhere(func(c *client) bool { return c.sessionID == sessionID })
}

// DisconnectOtherSessions closes a user's connections except those of the
// given session (password change revokes the other devices).
func (h *Hub) DisconnectOtherSessions(userID, keepSessionID string) {
	h.disconnectWhere(func(c *client) bool { return c.userID == userID && c.sessionID != keepSessionID })
}

func (h *Hub) disconnectWhere(match func(*client) bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for userID, set := range h.clients {
		for c := range set {
			if match(c) {
				close(c.send)
				delete(set, c)
			}
		}
		if len(set) == 0 {
			delete(h.clients, userID)
		}
	}
}

// ConnectionCount is used by tests and diagnostics.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}
