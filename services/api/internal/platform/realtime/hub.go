// Package realtime pushes server events (new message, new match, read
// receipts, notifications) to connected clients over WebSocket.
//
// The hub is process-local. Running several API replicas requires fanning
// events out through a broker (e.g. PostgreSQL LISTEN/NOTIFY or Redis); the
// Publisher interface is the seam for that.
package realtime

import (
	"encoding/json"
	"log"
	"sync"
)

// Event is the JSON envelope sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Publisher is what features depend on to emit events.
type Publisher interface {
	Publish(userID, eventType string, data any)
}

type client struct {
	userID string
	send   chan []byte
	once   sync.Once
	closed chan struct{}
}

func (c *client) close() {
	c.once.Do(func() { close(c.closed) })
}

// Hub tracks live connections per user.
type Hub struct {
	mu    sync.RWMutex
	conns map[string]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{conns: make(map[string]map[*client]struct{})}
}

func (h *Hub) register(userID string) *client {
	c := &client{userID: userID, send: make(chan []byte, 64), closed: make(chan struct{})}
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.conns[userID]
	if !ok {
		set = make(map[*client]struct{})
		h.conns[userID] = set
	}
	// Cap concurrent connections per user to bound memory.
	if len(set) >= 5 {
		for old := range set {
			old.close()
			delete(set, old)
			break
		}
	}
	set[c] = struct{}{}
	return c
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.conns[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.conns, c.userID)
		}
	}
	c.close()
}

// Publish sends an event to every connection of userID. Slow consumers are
// disconnected rather than blocking the caller; clients resync on reconnect.
func (h *Hub) Publish(userID, eventType string, data any) {
	payload, err := json.Marshal(Event{Type: eventType, Data: data})
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q,"error":%q}`, eventType, err.Error())
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns[userID] {
		select {
		case c.send <- payload:
		default:
			c.close()
		}
	}
}

// Disconnect closes every connection of a user (logout, account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.conns[userID] {
		c.close()
	}
	delete(h.conns, userID)
}

// ConnectionCount is used by tests and diagnostics.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[userID])
}
