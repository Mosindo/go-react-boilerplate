package httpx

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

// Cursor is a keyset pagination position: (created_at, id) of the last item returned.
type Cursor struct {
	At time.Time
	ID string
}

var ErrInvalidCursor = errors.New("invalid cursor")

func EncodeCursor(at time.Time, id string) string {
	raw := at.UTC().Format(time.RFC3339Nano) + "|" + id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor parses an opaque cursor. An empty string yields (nil, nil).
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
