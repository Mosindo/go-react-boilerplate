// Package realtime pushes server events (new message, new match, read receipts,
// notifications) to connected clients over WebSocket.
//
// The Hub is in-memory and therefore per-process. Features depend only on the
// Publisher interface, so a multi-instance deployment can swap in a fan-out
// backed by Postgres LISTEN/NOTIFY or Redis without touching feature code.
package realtime

import (
	"sync"
)

// Event is the JSON envelope sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

const (
	EventMessageCreated      = "message.created"
	EventConversationRead    = "conversation.read"
	EventMatchCreated        = "match.created"
	EventMatchEnded          = "match.ended"
	EventNotificationCreated = "notification.created"
)

// Publisher is what features use to emit events.
type Publisher interface {
	Publish(userID string, event Event)
}

// NopPublisher discards events (useful in tests).
type NopPublisher struct{}

func (NopPublisher) Publish(string, Event) {}

const (
	clientBuffer         = 32
	maxClientsPerUser    = 5
	closeReasonSlow      = "slow consumer"
	closeReasonReplaced  = "too many connections"
	closeReasonAccountGo = "account closed"
)

type client struct {
	userID string
	send   chan Event
	close  func(reason string)
}

type Hub struct {
	mu    sync.RWMutex
	users map[string]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{users: make(map[string]map[*client]struct{})}
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	set, ok := h.users[c.userID]
	if !ok {
		set = make(map[*client]struct{})
		h.users[c.userID] = set
	}
	var evicted []*client
	for existing := range set {
		if len(set)-len(evicted) < maxClientsPerUser {
			break
		}
		evicted = append(evicted, existing)
	}
	for _, e := range evicted {
		delete(set, e)
	}
	set[c] = struct{}{}
	h.mu.Unlock()

	for _, e := range evicted {
		e.close(closeReasonReplaced)
	}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	if set, ok := h.users[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.users, c.userID)
		}
	}
	h.mu.Unlock()
}

// Publish delivers an event to every live connection of userID without ever
// blocking the caller; a connection whose buffer is full is dropped (its
// close runs asynchronously).
func (h *Hub) Publish(userID string, event Event) {
	h.mu.RLock()
	set := h.users[userID]
	targets := make([]*client, 0, len(set))
	for c := range set {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- event:
		default:
			h.unregister(c)
			c.close(closeReasonSlow)
		}
	}
}

// DisconnectUser closes every connection of a user (logout everywhere,
// account deletion).
func (h *Hub) DisconnectUser(userID string) {
	h.mu.Lock()
	set := h.users[userID]
	delete(h.users, userID)
	h.mu.Unlock()
	for c := range set {
		c.close(closeReasonAccountGo)
	}
}

// ConnectionCount is exposed for tests and diagnostics.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.users[userID])
}
