// Package realtime delivers server-side events (new messages, matches, read
// receipts, notifications) to connected WebSocket clients.
//
// Events are published with PostgreSQL NOTIFY and every API instance LISTENs on
// the same channel, so users connected to any instance receive them. When no
// database pool is configured (unit tests), events are delivered locally.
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
	channelName = "lueur_realtime"
	// PostgreSQL limits NOTIFY payloads to 8000 bytes.
	maxNotifyPayload = 7900
	// disconnectEvent is an internal event that closes a user's sockets.
	disconnectEvent = "_disconnect"
)

// Event is the frame sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type envelope struct {
	UserIDs []string        `json:"u"`
	Type    string          `json:"t"`
	Data    json.RawMessage `json:"d"`
}

// Publisher is the dependency features use to emit events.
type Publisher interface {
	Publish(ctx context.Context, userIDs []string, eventType string, data any)
}

// Broker fans events out across instances and to local connections.
type Broker struct {
	pool *pgxpool.Pool
	hub  *Hub
}

// NewBroker creates a broker. pool may be nil for single-process usage.
func NewBroker(pool *pgxpool.Pool) *Broker {
	return &Broker{pool: pool, hub: newHub()}
}

// Publish sends an event to every connection of the given users. Errors are
// logged, never returned: realtime delivery is best effort and clients resync
// through the REST API.
func (b *Broker) Publish(ctx context.Context, userIDs []string, eventType string, data any) {
	if len(userIDs) == 0 {
		return
	}
	raw, err := json.Marshal(data)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","type":%q,"error":%q}`, eventType, err.Error())
		return
	}
	env := envelope{UserIDs: userIDs, Type: eventType, Data: raw}
	payload, err := json.Marshal(env)
	if err != nil {
		return
	}
	if b.pool == nil || len(payload) > maxNotifyPayload {
		b.deliver(env)
		return
	}
	if _, err := b.pool.Exec(ctx, `SELECT pg_notify($1, $2)`, channelName, string(payload)); err != nil {
		log.Printf(`{"event":"realtime_notify_error","error":%q}`, err.Error())
		b.deliver(env)
	}
}

// DisconnectUser closes every socket of a user on every instance (account deletion).
func (b *Broker) DisconnectUser(ctx context.Context, userID string) {
	b.Publish(ctx, []string{userID}, disconnectEvent, struct{}{})
}

func (b *Broker) deliver(env envelope) {
	if env.Type == disconnectEvent {
		for _, userID := range env.UserIDs {
			b.hub.closeUser(userID)
		}
		return
	}
	frame, err := json.Marshal(struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}{env.Type, env.Data})
	if err != nil {
		return
	}
	for _, userID := range env.UserIDs {
		b.hub.send(userID, frame)
	}
}

// Run listens for notifications until ctx is cancelled, reconnecting on errors.
func (b *Broker) Run(ctx context.Context) {
	if b.pool == nil {
		return
	}
	for {
		err := b.listen(ctx)
		if ctx.Err() != nil {
			return
		}
		log.Printf(`{"event":"realtime_listen_error","error":%q}`, errString(err))
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (b *Broker) listen(ctx context.Context) error {
	conn, err := b.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "LISTEN "+channelName); err != nil {
		return err
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), "UNLISTEN "+channelName)
	}()
	for {
		notification, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			return err
		}
		var env envelope
		if err := json.Unmarshal([]byte(notification.Payload), &env); err != nil {
			continue
		}
		b.deliver(env)
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Hub tracks the local WebSocket connections of each user.
type Hub struct {
	mu    sync.RWMutex
	conns map[string]map[*client]struct{}
}

type client struct {
	userID string
	send   chan []byte
	once   sync.Once
	done   chan struct{}
}

func newHub() *Hub {
	return &Hub{conns: make(map[string]map[*client]struct{})}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.conns[c.userID]
	if !ok {
		set = make(map[*client]struct{})
		h.conns[c.userID] = set
	}
	set[c] = struct{}{}
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.conns[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.conns, c.userID)
		}
	}
	c.close()
}

func (h *Hub) send(userID string, frame []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns[userID] {
		select {
		case c.send <- frame:
		default:
			// Slow consumer: drop the connection, the client will reconnect and resync.
			c.close()
		}
	}
}

func (h *Hub) closeUser(userID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns[userID] {
		c.close()
	}
}

// ConnectionCount returns the number of local connections of a user (tests).
func (h *Hub) ConnectionCount(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[userID])
}

func (c *client) close() {
	c.once.Do(func() { close(c.done) })
}
