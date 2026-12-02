// Package realtime fans out server events to connected clients over WebSocket.
//
// The hub is in-process: with several API replicas, replace Hub.Publish with a broker
// (e.g. Postgres LISTEN/NOTIFY or Redis pub/sub) that forwards to every replica's hub.
package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// Event is the envelope pushed to clients: {"type": "...", "data": {...}}.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher is what features depend on; it keeps them decoupled from transport details.
type Publisher interface {
	Publish(userID string, event Event)
}

const (
	ticketTTL      = 60 * time.Second
	clientBuffer   = 32
	maxConnsByUser = 5
	maxTicketsUser = 5
)

// ErrTooManyTickets is returned when a user requests tickets without using them.
var ErrTooManyTickets = errors.New("too many outstanding realtime tickets")

type Client struct {
	userID string
	send   chan []byte
	once   sync.Once
}

func (c *Client) Send() <-chan []byte { return c.send }

type ticket struct {
	userID    string
	expiresAt time.Time
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}

	ticketsMu sync.Mutex
	tickets   map[string]ticket
	now       func() time.Time
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*Client]struct{}),
		tickets: make(map[string]ticket),
		now:     time.Now,
	}
}

// IssueTicket returns a single-use, short-lived token that authorizes one WebSocket
// connection. It avoids putting long-lived access tokens in URLs (and server logs).
func (h *Hub) IssueTicket(userID string) (string, time.Time, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, err
	}
	value := base64.RawURLEncoding.EncodeToString(buf)
	expiresAt := h.now().Add(ticketTTL)

	h.ticketsMu.Lock()
	defer h.ticketsMu.Unlock()
	now := h.now()
	if len(h.tickets) > 1000 {
		for k, t := range h.tickets {
			if now.After(t.expiresAt) {
				delete(h.tickets, k)
			}
		}
	}
	outstanding := 0
	for k, t := range h.tickets {
		if t.userID == userID {
			if now.After(t.expiresAt) {
				delete(h.tickets, k)
				continue
			}
			outstanding++
		}
	}
	if outstanding >= maxTicketsUser {
		return "", time.Time{}, ErrTooManyTickets
	}
	h.tickets[value] = ticket{userID: userID, expiresAt: expiresAt}
	return value, expiresAt, nil
}

// RedeemTicket consumes a ticket and returns the user it was issued for.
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

// Register attaches a client for userID. The oldest connections are dropped beyond the
// per-user cap to bound memory.
func (h *Hub) Register(userID string) *Client {
	c := &Client{userID: userID, send: make(chan []byte, clientBuffer)}
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[userID]
	if !ok {
		set = make(map[*Client]struct{})
		h.clients[userID] = set
	}
	if len(set) >= maxConnsByUser {
		for existing := range set {
			delete(set, existing)
			existing.close()
			break
		}
	}
	set[c] = struct{}{}
	return c
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[c.userID]; ok {
		if _, present := set[c]; present {
			delete(set, c)
			c.close()
		}
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
}

// Disconnect closes every connection of a user (e.g. on account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		c.close()
	}
	delete(h.clients, userID)
}

func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		select {
		case c.send <- payload:
		default:
			// Slow consumer: drop it; the client reconnects and resyncs over REST.
			delete(h.clients[userID], c)
			c.close()
		}
	}
	if set, ok := h.clients[userID]; ok && len(set) == 0 {
		delete(h.clients, userID)
	}
}

func (h *Hub) ConnectedCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}

func (c *Client) close() {
	c.once.Do(func() { close(c.send) })
}

// NopPublisher discards events (used by tests and tools that have no live clients).
type NopPublisher struct{}

func (NopPublisher) Publish(string, Event) {}
