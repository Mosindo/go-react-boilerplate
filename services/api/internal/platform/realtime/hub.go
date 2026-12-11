// Package realtime pushes server events (new messages, matches, notifications) to
// connected clients over WebSocket. The hub is in-memory: run a single API instance, or
// replace Hub with a shared broker (Postgres LISTEN/NOTIFY, Redis) to scale horizontally.
package realtime

import (
	"encoding/json"
	"log"
	"sync"
)

// Event is the envelope sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher is the dependency features use to emit events.
type Publisher interface {
	Publish(userID string, eventType string, data any)
}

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
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
}

// Publish delivers an event to every connection of userID. Slow consumers are dropped
// rather than blocking the publisher; clients resync over REST when they reconnect.
func (h *Hub) Publish(userID string, eventType string, data any) {
	payload, err := json.Marshal(Event{Type: eventType, Data: data})
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q,"error":%q}`, eventType, err.Error())
		return
	}

	h.mu.RLock()
	targets := make([]*client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- payload:
		default:
			c.close()
		}
	}
}

// IsOnline reports whether the user has at least one live connection.
func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

// DisconnectUser closes every connection of a user (account deletion, password reset).
func (h *Hub) DisconnectUser(userID string) {
	h.mu.RLock()
	targets := make([]*client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		targets = append(targets, c)
	}
	h.mu.RUnlock()
	for _, c := range targets {
		c.close()
	}
}

// DisconnectOtherSessions closes every connection of a user except those of keepSessionID.
func (h *Hub) DisconnectOtherSessions(userID, keepSessionID string) {
	h.mu.RLock()
	targets := make([]*client, 0)
	for c := range h.clients[userID] {
		if c.sessionID != keepSessionID {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	for _, c := range targets {
		c.close()
	}
}

// DisconnectSession closes the connections opened with a given session (logout).
func (h *Hub) DisconnectSession(userID, sessionID string) {
	h.mu.RLock()
	targets := make([]*client, 0)
	for c := range h.clients[userID] {
		if c.sessionID == sessionID {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	for _, c := range targets {
		c.close()
	}
}
