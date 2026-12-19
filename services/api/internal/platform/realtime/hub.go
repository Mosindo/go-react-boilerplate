// Package realtime delivers server events (new messages, matches, read
// receipts) to connected clients over WebSocket.
//
// Fan-out goes through PostgreSQL LISTEN/NOTIFY, so several API instances can
// run behind a load balancer: an event published on one instance reaches the
// sockets held by any other instance.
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
	channel         = "lueur_realtime"
	maxNotifyBytes  = 7900
	clientSendQueue = 64
)

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Publisher is what features depend on.
type Publisher interface {
	Publish(ctx context.Context, userIDs []string, event Event)
}

type envelope struct {
	Users []string        `json:"u"`
	Event json.RawMessage `json:"e"`
}

type Hub struct {
	pool    *pgxpool.Pool
	mu      sync.RWMutex
	clients map[string]map[*client]struct{}
}

func NewHub(pool *pgxpool.Pool) *Hub {
	return &Hub{pool: pool, clients: map[string]map[*client]struct{}{}}
}

func (h *Hub) Publish(ctx context.Context, userIDs []string, event Event) {
	if len(userIDs) == 0 {
		return
	}
	raw, err := json.Marshal(event)
	if err != nil {
		log.Printf(`{"event":"realtime_marshal_error","error":%q}`, err.Error())
		return
	}
	payload, _ := json.Marshal(envelope{Users: userIDs, Event: raw})
	if h.pool == nil || len(payload) > maxNotifyBytes {
		h.deliver(userIDs, raw)
		return
	}
	if _, err := h.pool.Exec(ctx, `SELECT pg_notify($1, $2)`, channel, string(payload)); err != nil {
		log.Printf(`{"event":"realtime_notify_error","error":%q}`, err.Error())
		h.deliver(userIDs, raw)
	}
}

// Run listens for notifications until ctx is cancelled, reconnecting on error.
func (h *Hub) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := h.listen(ctx); err != nil && ctx.Err() == nil {
			log.Printf(`{"event":"realtime_listen_error","error":%q}`, err.Error())
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	}
}

func (h *Hub) listen(ctx context.Context) error {
	conn, err := h.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
		return err
	}
	for {
		n, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			return err
		}
		var env envelope
		if err := json.Unmarshal([]byte(n.Payload), &env); err != nil {
			continue
		}
		h.deliver(env.Users, env.Event)
	}
}

func (h *Hub) deliver(userIDs []string, raw []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, userID := range userIDs {
		for c := range h.clients[userID] {
			c.enqueue(raw)
		}
	}
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set, ok := h.clients[c.userID]
	if !ok {
		set = map[*client]struct{}{}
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

// DisconnectUser closes every socket of a user (logout everywhere, deletion).
func (h *Hub) DisconnectUser(userID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		c.close()
	}
}

// Nop is a Publisher that drops events (used in unit tests).
type Nop struct{}

func (Nop) Publish(context.Context, []string, Event) {}
