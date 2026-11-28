package httpx

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

// Cursor is an opaque keyset pagination position (timestamp + tie-breaker id).
type Cursor struct {
	At time.Time
	ID string
}

var ErrInvalidCursor = errors.New("invalid cursor")

// EncodeCursor serialises a cursor for clients.
func EncodeCursor(at time.Time, id string) string {
	raw := at.UTC().Format(time.RFC3339Nano) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor parses a cursor produced by EncodeCursor. An empty string
// yields a nil cursor (first page).
func DecodeCursor(value string) (*Cursor, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > 200 {
		return nil, ErrInvalidCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, ErrInvalidCursor
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 || !IsUUID(parts[1]) {
		return nil, ErrInvalidCursor
	}
	at, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, ErrInvalidCursor
	}
	return &Cursor{At: at, ID: strings.ToLower(parts[1])}, nil
}
