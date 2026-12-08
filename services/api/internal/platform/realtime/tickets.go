package realtime

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"sync"
	"time"
)

// Tickets issues single-use, short-lived tokens used to open a WebSocket.
// This keeps long-lived bearer tokens out of URLs and access logs.
type Tickets struct {
	mu  sync.Mutex
	m   map[string]ticket
	ttl time.Duration
	now func() time.Time
}

type ticket struct {
	userID    string
	expiresAt time.Time
}

func NewTickets(ttl time.Duration) *Tickets {
	return &Tickets{m: make(map[string]ticket), ttl: ttl, now: time.Now}
}

func (t *Tickets) Issue(userID string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	for k, v := range t.m {
		if now.After(v.expiresAt) {
			delete(t.m, k)
		}
	}
	t.m[hash(raw)] = ticket{userID: userID, expiresAt: now.Add(t.ttl)}
	return raw, nil
}

func (t *Tickets) Redeem(raw string) (string, bool) {
	if raw == "" {
		return "", false
	}
	key := hash(raw)
	t.mu.Lock()
	defer t.mu.Unlock()
	tk, ok := t.m[key]
	if !ok {
		return "", false
	}
	delete(t.m, key)
	if t.now().After(tk.expiresAt) {
		return "", false
	}
	return tk.userID, true
}

func (t *Tickets) TTL() time.Duration {
	return t.ttl
}

func hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
