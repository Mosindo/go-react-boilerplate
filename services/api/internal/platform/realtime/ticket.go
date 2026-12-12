package realtime

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TicketTTL is how long a WebSocket ticket stays valid.
const TicketTTL = 30 * time.Second

// ErrInvalidTicket is returned for malformed, forged, expired or reused tickets.
var ErrInvalidTicket = errors.New("invalid realtime ticket")

// Tickets issues short-lived, signed, single-use WebSocket tickets. They are
// stateless (HMAC) so any instance can verify them; reuse is prevented with a
// per-instance cache of consumed nonces.
type Tickets struct {
	secret []byte
	now    func() time.Time

	mu   sync.Mutex
	used map[string]time.Time
}

// NewTickets derives a dedicated signing key from the application secret.
func NewTickets(appSecret []byte) *Tickets {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("lueur/realtime-ticket/v1"))
	return &Tickets{secret: mac.Sum(nil), now: time.Now, used: make(map[string]time.Time)}
}

// Issue returns a ticket for the given user and session.
func (t *Tickets) Issue(userID, sessionID string) (string, time.Time, error) {
	nonceBytes := make([]byte, 12)
	if _, err := rand.Read(nonceBytes); err != nil {
		return "", time.Time{}, err
	}
	expiresAt := t.now().Add(TicketTTL)
	payload := strings.Join([]string{userID, sessionID, strconv.FormatInt(expiresAt.Unix(), 10), hex.EncodeToString(nonceBytes)}, "|")
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return encoded + "." + t.sign(encoded), expiresAt, nil
}

// Consume verifies a ticket and marks it used. It returns the user and session ids.
func (t *Tickets) Consume(ticket string) (string, string, error) {
	encoded, sig, ok := strings.Cut(ticket, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(t.sign(encoded))) {
		return "", "", ErrInvalidTicket
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", "", ErrInvalidTicket
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 4 {
		return "", "", ErrInvalidTicket
	}
	expUnix, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return "", "", ErrInvalidTicket
	}
	now := t.now()
	expiresAt := time.Unix(expUnix, 0)
	if !now.Before(expiresAt) {
		return "", "", ErrInvalidTicket
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	for nonce, exp := range t.used {
		if now.After(exp) {
			delete(t.used, nonce)
		}
	}
	if _, reused := t.used[parts[3]]; reused {
		return "", "", ErrInvalidTicket
	}
	t.used[parts[3]] = expiresAt
	return parts[0], parts[1], nil
}

func (t *Tickets) sign(encoded string) string {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(encoded))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
