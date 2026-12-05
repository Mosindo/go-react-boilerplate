// Package realtime fans out server events (new message, read receipt, new
// match, notification) to the WebSocket connections of a given user.
//
// The hub is in-process. Running several API replicas requires a shared bus
// (e.g. Postgres LISTEN/NOTIFY or Redis) behind the Publisher interface.
package realtime

import (
	"sync"
)

const clientBuffer = 32

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Publisher is what features depend on; it is satisfied by *Hub.
type Publisher interface {
	Publish(userID string, event Event)
}

type Client struct {
	UserID    string
	SessionID string
	Send      chan Event
	once      sync.Once
}

func (c *Client) close() {
	c.once.Do(func() { close(c.Send) })
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]struct{})}
}

func (h *Hub) Register(userID, sessionID string) *Client {
	client := &Client{UserID: userID, SessionID: sessionID, Send: make(chan Event, clientBuffer)}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*Client]struct{})
	}
	h.clients[userID][client] = struct{}{}
	return client
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[client.UserID]; ok {
		if _, exists := set[client]; exists {
			delete(set, client)
			client.close()
		}
		if len(set) == 0 {
			delete(h.clients, client.UserID)
		}
	}
}

// Publish never blocks: a client whose buffer is full is disconnected and will
// resynchronise over REST when it reconnects.
func (h *Hub) Publish(userID string, event Event) {
	h.mu.RLock()
	var slow []*Client
	for client := range h.clients[userID] {
		select {
		case client.Send <- event:
		default:
			slow = append(slow, client)
		}
	}
	h.mu.RUnlock()
	for _, client := range slow {
		h.Unregister(client)
	}
}

// DisconnectUser closes every connection of a user (account deletion, logout everywhere).
func (h *Hub) DisconnectUser(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients[userID] {
		client.close()
	}
	delete(h.clients, userID)
}

// DisconnectSessions closes the connections opened from the given sessions
// (logout, password change, password reset).
func (h *Hub) DisconnectSessions(userID string, sessionIDs []string) {
	targets := make(map[string]struct{}, len(sessionIDs))
	for _, id := range sessionIDs {
		targets[id] = struct{}{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients[userID] {
		if _, ok := targets[client.SessionID]; ok {
			client.close()
			delete(h.clients[userID], client)
		}
	}
	if len(h.clients[userID]) == 0 {
		delete(h.clients, userID)
	}
}

func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID])
}
