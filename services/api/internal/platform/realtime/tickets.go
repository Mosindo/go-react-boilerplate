package realtime

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

const ticketTTL = 30 * time.Second

type ticket struct {
	userID    string
	expiresAt time.Time
}

// TicketStore issues short-lived, single-use tickets so the WebSocket URL
// never carries the long-lived access token (URLs end up in logs).
type TicketStore struct {
	mu      sync.Mutex
	tickets map[string]ticket
	now     func() time.Time
}

func NewTicketStore() *TicketStore {
	return &TicketStore{tickets: make(map[string]ticket), now: time.Now}
}

func (s *TicketStore) Issue(userID string) (string, error) {
	buf := make([]byte, 24)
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
	s.tickets[value] = ticket{userID: userID, expiresAt: now.Add(ticketTTL)}
	return value, nil
}

// Redeem consumes a ticket and returns its user id.
func (s *TicketStore) Redeem(value string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[value]
	if !ok {
		return "", false
	}
	delete(s.tickets, value)
	if s.now().After(t.expiresAt) {
		return "", false
	}
	return t.userID, true
}
