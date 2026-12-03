// Package realtime pushes server events (new message, read receipts, new
// match, notification) to connected clients over WebSocket.
//
// The hub is in-memory, which is correct for a single API instance. To scale
// horizontally, implement Publisher on top of Postgres LISTEN/NOTIFY or Redis
// pub/sub; feature code only depends on the Publisher interface.
package realtime

import (
	"encoding/json"
	"sync"
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type Publisher interface {
	Publish(userID string, event Event)
}

type client struct {
	userID    string
	sessionID string
	send      chan []byte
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

// Publish delivers the event to every live connection of userID. Slow
// consumers never block the publisher: their message is dropped and the
// client resynchronises through the REST API.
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

// Connections returns the number of open connections for userID.
func (h *Hub) Connections(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}

// Disconnect closes every connection for userID (logout, account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		close(c.send)
	}
	delete(h.clients, userID)
}

// DisconnectSession closes connections opened with one session (logout).
func (h *Hub) DisconnectSession(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for userID, set := range h.clients {
		for c := range set {
			if c.sessionID == sessionID {
				close(c.send)
				delete(set, c)
			}
		}
		if len(set) == 0 {
			delete(h.clients, userID)
		}
	}
}

// Noop is a Publisher that drops every event (tests, tools).
type Noop struct{}

func (Noop) Publish(string, Event) {}
