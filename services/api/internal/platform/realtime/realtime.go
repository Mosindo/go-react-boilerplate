// Package realtime fans server events out to connected WebSocket clients.
//
// Events are published through PostgreSQL LISTEN/NOTIFY, so every API replica
// receives them and delivers to its own local connections: no extra broker is
// required to scale horizontally.
package realtime

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	channelName = "realtime_events"
	// NOTIFY payloads are limited to 8000 bytes.
	maxPayloadBytes = 7800
	clientBuffer    = 64
)

// Event is the JSON frame sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Publisher delivers an event to every connection of the given users.
type Publisher interface {
	Publish(ctx context.Context, userIDs []string, event Event)
}

// Client is one live connection.
type Client struct {
	Send   chan []byte
	closed chan struct{}
	once   sync.Once
}

// Done is closed when the hub drops the client (slow consumer or unsubscribe).
func (c *Client) Done() <-chan struct{} { return c.closed }

func (c *Client) close() {
	c.once.Do(func() { close(c.closed) })
}

// Hub keeps the local connections of this process.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]struct{})}
}

// Subscribe registers a connection for userID and returns an unsubscribe func.
func (h *Hub) Subscribe(userID string) (*Client, func()) {
	client := &Client{Send: make(chan []byte, clientBuffer), closed: make(chan struct{})}
	h.mu.Lock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*Client]struct{})
	}
	h.clients[userID][client] = struct{}{}
	h.mu.Unlock()

	return client, func() {
		h.mu.Lock()
		delete(h.clients[userID], client)
		if len(h.clients[userID]) == 0 {
			delete(h.clients, userID)
		}
		h.mu.Unlock()
		client.close()
	}
}

// Disconnect closes every live connection of a user (logout everywhere, account deletion).
func (h *Hub) Disconnect(userID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.clients[userID] {
		client.close()
	}
}

func (h *Hub) deliver(userIDs []string, frame []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, userID := range userIDs {
		for client := range h.clients[userID] {
			select {
			case client.Send <- frame:
			default:
				// Slow consumer: drop the connection, the client resyncs on reconnect.
				client.close()
			}
		}
	}
}

type envelope struct {
	UserIDs []string        `json:"u"`
	Event   json.RawMessage `json:"e"`
}

// PGBroker publishes with pg_notify and listens on a dedicated connection.
type PGBroker struct {
	pool *pgxpool.Pool
	hub  *Hub
}

func NewPGBroker(pool *pgxpool.Pool, hub *Hub) *PGBroker {
	return &PGBroker{pool: pool, hub: hub}
}

func (b *PGBroker) Publish(ctx context.Context, userIDs []string, event Event) {
	if len(userIDs) == 0 {
		return
	}
	frame, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q}`, event.Type)
		return
	}
	payload, _ := json.Marshal(envelope{UserIDs: userIDs, Event: frame})
	if len(payload) > maxPayloadBytes {
		// Too large for NOTIFY: send a hint, clients refetch over REST.
		frame, _ = json.Marshal(Event{Type: event.Type})
		payload, _ = json.Marshal(envelope{UserIDs: userIDs, Event: frame})
	}
	if _, err := b.pool.Exec(ctx, `SELECT pg_notify($1, $2)`, channelName, string(payload)); err != nil {
		log.Printf(`{"event":"realtime_publish_error","type":%q,"error":%q}`, event.Type, err.Error())
	}
}

// Run listens for notifications until ctx is cancelled, reconnecting on failure.
func (b *PGBroker) Run(ctx context.Context) {
	backoff := time.Second
	for ctx.Err() == nil {
		err := b.listen(ctx)
		if ctx.Err() != nil {
			return
		}
		log.Printf(`{"event":"realtime_listener_error","error":%q}`, errString(err))
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func (b *PGBroker) listen(ctx context.Context) error {
	pooled, err := b.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	conn := pooled.Hijack()
	defer conn.Close(context.Background())

	if _, err := conn.Exec(ctx, "LISTEN "+channelName); err != nil {
		return err
	}
	for {
		notification, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		var env envelope
		if err := json.Unmarshal([]byte(notification.Payload), &env); err != nil {
			continue
		}
		b.hub.deliver(env.UserIDs, env.Event)
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
