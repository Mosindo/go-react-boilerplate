// Package realtime fans out server events (new messages, matches, read
// receipts, notifications) to the WebSocket connections of a user.
//
// The hub is in-process. Running several API replicas requires a shared
// broker (e.g. Postgres LISTEN/NOTIFY or Redis pub/sub) behind the same
// Publisher interface; clients already resynchronize over REST on reconnect,
// so a missed event is never data loss.
package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"sync"
	"time"
)

// Event is the envelope sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Event types.
const (
	EventMessageCreated      = "message.created"
	EventMatchRead           = "match.read"
	EventMatchCreated        = "match.created"
	EventMatchRemoved        = "match.removed"
	EventNotificationCreated = "notification.created"
)

// Publisher is what features depend on.
type Publisher interface {
	Publish(userID string, event Event)
	// DisconnectUser closes every live connection of the user (password
	// reset, account deletion).
	DisconnectUser(userID string)
}

// Client is one live connection.
type Client struct {
	UserID string
	Send   chan []byte
	once   sync.Once
	done   chan struct{}
}

// Done is closed when the hub drops the client (slow consumer or shutdown).
func (c *Client) Done() <-chan struct{} {
	return c.done
}

func (c *Client) close() {
	c.once.Do(func() { close(c.done) })
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]struct{})}
}

const maxConnectionsPerUser = 5

// Register adds a connection for userID. The oldest connections are evicted
// past maxConnectionsPerUser.
func (h *Hub) Register(userID string) *Client {
	client := &Client{UserID: userID, Send: make(chan []byte, 32), done: make(chan struct{})}
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[userID]
	if !ok {
		set = make(map[*Client]struct{})
		h.clients[userID] = set
	}
	if len(set) >= maxConnectionsPerUser {
		for c := range set {
			c.close()
			delete(set, c)
			break
		}
	}
	set[client] = struct{}{}
	return client
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[client.UserID]; ok {
		delete(set, client)
		if len(set) == 0 {
			delete(h.clients, client.UserID)
		}
	}
	client.close()
}

// Publish delivers event to every connection of userID without blocking.
func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","error":%q}`, err.Error())
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.clients[userID] {
		select {
		case client.Send <- payload:
		default:
			// Slow consumer: drop the connection, the client will reconnect
			// and resync over REST.
			client.close()
		}
	}
}

func (h *Hub) DisconnectUser(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients[userID] {
		client.close()
	}
	delete(h.clients, userID)
}

// ConnectionCount is used by tests and diagnostics.
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}

// Tickets are single-use, short-lived credentials used to open a WebSocket.
// They avoid putting long-lived access tokens in URLs (and thus in logs).
type Tickets struct {
	mu      sync.Mutex
	entries map[string]ticketEntry
	ttl     time.Duration
	now     func() time.Time
}

type ticketEntry struct {
	userID    string
	sessionID string
	expiresAt time.Time
}

func NewTickets(ttl time.Duration) *Tickets {
	return &Tickets{entries: make(map[string]ticketEntry), ttl: ttl, now: time.Now}
}

func (t *Tickets) Issue(userID, sessionID string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	ticket := base64.RawURLEncoding.EncodeToString(buf)
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	for k, e := range t.entries {
		if now.After(e.expiresAt) {
			delete(t.entries, k)
		}
	}
	t.entries[ticket] = ticketEntry{userID: userID, sessionID: sessionID, expiresAt: now.Add(t.ttl)}
	return ticket, nil
}

// Redeem consumes ticket and returns the user and session it was issued for.
func (t *Tickets) Redeem(ticket string) (userID, sessionID string, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, found := t.entries[ticket]
	if !found {
		return "", "", false
	}
	delete(t.entries, ticket)
	if t.now().After(entry.expiresAt) {
		return "", "", false
	}
	return entry.userID, entry.sessionID, true
}

// TTL returns the ticket lifetime.
func (t *Tickets) TTL() time.Duration {
	return t.ttl
}
