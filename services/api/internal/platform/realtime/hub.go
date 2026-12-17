// Package realtime fans out server events to connected WebSocket clients.
//
// The hub is in-memory and therefore scoped to one API instance. Publishers
// depend only on the Publisher interface, so a Postgres LISTEN/NOTIFY or
// Redis-backed implementation can replace it without touching features.
package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"sync"
	"time"
)

// Event is the JSON envelope pushed to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Publisher delivers events to every live connection of a user.
type Publisher interface {
	Publish(userID string, event Event)
}

type client struct {
	userID string
	send   chan []byte
	once   sync.Once
}

func (c *client) close() {
	c.once.Do(func() { close(c.send) })
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*client]struct{}

	ticketsMu sync.Mutex
	tickets   map[string]ticket
	now       func() time.Time
}

type ticket struct {
	userID    string
	expiresAt time.Time
}

const ticketTTL = 30 * time.Second

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*client]struct{}),
		tickets: make(map[string]ticket),
		now:     time.Now,
	}
}

func (h *Hub) register(userID string) *client {
	c := &client{userID: userID, send: make(chan []byte, 64)}
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[userID]
	if !ok {
		set = make(map[*client]struct{})
		h.clients[userID] = set
	}
	set[c] = struct{}{}
	return c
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
	c.close()
}

func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q}`, event.Type)
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		select {
		case c.send <- payload:
		default:
			// Slow consumer: drop the event. The client resynchronises over
			// REST on reconnect, so no data is lost permanently.
		}
	}
}

// Disconnect closes every connection of a user (logout, account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		c.close()
	}
	delete(h.clients, userID)
}

// IssueTicket returns a single-use, short-lived token used to open a
// WebSocket. This avoids putting long-lived access tokens in URLs.
func (h *Hub) IssueTicket(userID string) (string, time.Time, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, err
	}
	value := base64.RawURLEncoding.EncodeToString(buf)
	expiresAt := h.now().Add(ticketTTL)

	h.ticketsMu.Lock()
	defer h.ticketsMu.Unlock()
	now := h.now()
	for k, t := range h.tickets {
		if now.After(t.expiresAt) {
			delete(h.tickets, k)
		}
	}
	h.tickets[value] = ticket{userID: userID, expiresAt: expiresAt}
	return value, expiresAt, nil
}

// RedeemTicket consumes a ticket and returns its user id.
func (h *Hub) RedeemTicket(value string) (string, bool) {
	h.ticketsMu.Lock()
	defer h.ticketsMu.Unlock()
	t, ok := h.tickets[value]
	if !ok {
		return "", false
	}
	delete(h.tickets, value)
	if h.now().After(t.expiresAt) {
		return "", false
	}
	return t.userID, true
}
