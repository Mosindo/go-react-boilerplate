// Package realtime pushes events (new messages, matches, notifications) to
// connected clients over WebSocket.
//
// The hub is in-memory and therefore scoped to one API instance. Publishing
// goes through the Publisher interface so a multi-instance deployment can
// swap in a fan-out backend (e.g. PostgreSQL LISTEN/NOTIFY) without touching
// features.
package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"sync"
	"time"
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type Publisher interface {
	Publish(userID string, event Event)
}

type client struct {
	send chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*client]struct{})}
}

func (h *Hub) register(userID string) *client {
	c := &client{send: make(chan []byte, 64)}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*client]struct{})
	}
	h.clients[userID][c] = struct{}{}
	return c
}

func (h *Hub) unregister(userID string, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, userID)
		}
	}
}

// Publish delivers event to every connection of userID. Slow consumers whose
// buffer is full are skipped; clients resynchronise over REST on reconnect.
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

// Disconnect is used on logout / account deletion.
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		close(c.send)
	}
	delete(h.clients, userID)
}

// Tickets are single-use, short-lived credentials exchanged for a WebSocket
// connection. They keep access tokens out of URLs (and therefore out of logs).
type Tickets struct {
	mu      sync.Mutex
	tickets map[string]ticket
	ttl     time.Duration
	now     func() time.Time
}

type ticket struct {
	userID    string
	sessionID string
	expires   time.Time
}

func NewTickets(ttl time.Duration) *Tickets {
	return &Tickets{tickets: make(map[string]ticket), ttl: ttl, now: time.Now}
}

func (t *Tickets) Issue(userID, sessionID string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	id := base64.RawURLEncoding.EncodeToString(buf)
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	for k, v := range t.tickets {
		if now.After(v.expires) {
			delete(t.tickets, k)
		}
	}
	t.tickets[id] = ticket{userID: userID, sessionID: sessionID, expires: now.Add(t.ttl)}
	return id, nil
}

// Consume validates and burns a ticket.
func (t *Tickets) Consume(id string) (userID, sessionID string, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v, found := t.tickets[id]
	if !found {
		return "", "", false
	}
	delete(t.tickets, id)
	if t.now().After(v.expires) {
		return "", "", false
	}
	return v.userID, v.sessionID, true
}
