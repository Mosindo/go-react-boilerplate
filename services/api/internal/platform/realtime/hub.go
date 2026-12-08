// Package realtime fans out server events to connected clients of a user.
//
// The hub is in-memory and therefore scoped to one API instance. To scale out,
// back Publish with Postgres LISTEN/NOTIFY or Redis pub/sub; the Publisher
// interface used by features stays the same.
package realtime

import (
	"encoding/json"
	"sync"
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher is the only dependency features need to emit realtime events.
type Publisher interface {
	Publish(userID string, event Event)
}

type Conn struct {
	Send      chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

// Done is closed when the hub drops the connection (slow consumer, user deleted).
func (c *Conn) Done() <-chan struct{} {
	return c.done
}

func (c *Conn) close() {
	c.closeOnce.Do(func() { close(c.done) })
}

type Hub struct {
	mu    sync.RWMutex
	conns map[string]map[*Conn]struct{}
}

func NewHub() *Hub {
	return &Hub{conns: make(map[string]map[*Conn]struct{})}
}

func (h *Hub) Subscribe(userID string) *Conn {
	c := &Conn{Send: make(chan []byte, 64), done: make(chan struct{})}
	h.mu.Lock()
	if h.conns[userID] == nil {
		h.conns[userID] = make(map[*Conn]struct{})
	}
	h.conns[userID][c] = struct{}{}
	h.mu.Unlock()
	return c
}

func (h *Hub) Unsubscribe(userID string, c *Conn) {
	h.mu.Lock()
	if set, ok := h.conns[userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.conns, userID)
		}
	}
	h.mu.Unlock()
	c.close()
}

func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns[userID] {
		select {
		case c.Send <- payload:
		default:
			// Slow consumer: drop the connection, the client reconnects and refetches.
			c.close()
		}
	}
}

// DisconnectUser closes every live connection of a user (logout, deletion).
func (h *Hub) DisconnectUser(userID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns[userID] {
		c.close()
	}
}

// ConnectedCount is used by tests and diagnostics.
func (h *Hub) ConnectedCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[userID])
}
