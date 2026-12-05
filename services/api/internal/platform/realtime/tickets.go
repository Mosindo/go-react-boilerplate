package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

// TicketStore issues single-use, short-lived tickets that authenticate the
// WebSocket handshake. This keeps access tokens out of URLs (and logs).
type TicketStore struct {
	mu      sync.Mutex
	tickets map[string]ticket
	ttl     time.Duration
	now     func() time.Time
}

type ticket struct {
	userID    string
	sessionID string
	expiresAt time.Time
}

func NewTicketStore(ttl time.Duration) *TicketStore {
	return &TicketStore{tickets: make(map[string]ticket), ttl: ttl, now: time.Now}
}

func (s *TicketStore) Issue(userID, sessionID string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	value := base64.RawURLEncoding.EncodeToString(buf)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for k, t := range s.tickets {
		if now.After(t.expiresAt) {
			delete(s.tickets, k)
		}
	}
	s.tickets[value] = ticket{userID: userID, sessionID: sessionID, expiresAt: now.Add(s.ttl)}
	return value, nil
}

// Redeem consumes a ticket and returns its user and session ids.
func (s *TicketStore) Redeem(value string) (string, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[value]
	if !ok {
		return "", "", false
	}
	delete(s.tickets, value)
	if s.now().After(t.expiresAt) {
		return "", "", false
	}
	return t.userID, t.sessionID, true
}
