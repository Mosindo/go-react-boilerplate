// Package realtime fans out server events to the WebSocket connections of a
// user. The hub is in-process: with several API replicas, replace it with an
// implementation backed by PostgreSQL LISTEN/NOTIFY or a message broker that
// satisfies the same Publisher interface.
package realtime

import (
	"encoding/json"
	"log"
	"sync"
)

// Event types pushed to clients.
const (
	EventMessageCreated    = "message.created"
	EventConversationRead  = "conversation.read"
	EventMatchCreated      = "match.created"
	EventMatchRemoved      = "match.removed"
	EventNotificationAdded = "notification.created"
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher is what features depend on to emit events.
type Publisher interface {
	Publish(userID string, event Event)
}

// NopPublisher discards events (useful in tests and tools).
type NopPublisher struct{}

func (NopPublisher) Publish(string, Event) {}

const clientBuffer = 32

type Client struct {
	userID string
	send   chan []byte
	once   sync.Once
}

// Messages returns the outbound queue; it is closed when the hub drops the
// client.
func (c *Client) Messages() <-chan []byte {
	return c.send
}

func (c *Client) close() {
	c.once.Do(func() { close(c.send) })
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]struct{})}
}

func (h *Hub) Register(userID string) *Client {
	client := &Client{userID: userID, send: make(chan []byte, clientBuffer)}
	h.mu.Lock()
	set, ok := h.clients[userID]
	if !ok {
		set = make(map[*Client]struct{})
		h.clients[userID] = set
	}
	set[client] = struct{}{}
	h.mu.Unlock()
	return client
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	if set, ok := h.clients[client.userID]; ok {
		delete(set, client)
		if len(set) == 0 {
			delete(h.clients, client.userID)
		}
	}
	h.mu.Unlock()
	client.close()
}

// Publish delivers an event to every connection of userID. Slow consumers
// whose buffer is full are disconnected; they resynchronise over REST when
// they reconnect.
func (h *Hub) Publish(userID string, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q,"error":%q}`, event.Type, err.Error())
		return
	}
	h.mu.RLock()
	var slow []*Client
	for client := range h.clients[userID] {
		select {
		case client.send <- payload:
		default:
			slow = append(slow, client)
		}
	}
	h.mu.RUnlock()
	for _, client := range slow {
		h.Unregister(client)
	}
}

// Connections returns the number of live connections for userID.
func (h *Hub) Connections(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}
