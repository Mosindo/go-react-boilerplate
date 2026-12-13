package httpx

import (
	"encoding/base64"
	"strings"
	"time"

	"example.com/api/internal/platform/apperr"
)

// Cursor is a keyset pagination position: (timestamp, id) of the last item.
type Cursor struct {
	At time.Time
	ID string
}

// EncodeCursor returns an opaque cursor string.
func EncodeCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id))
}

// DecodeCursor parses an optional cursor. Empty input returns nil.
func DecodeCursor(raw string) (*Cursor, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	invalid := apperr.Validation("invalid_cursor", "invalid pagination cursor")
	if len(raw) > 128 {
		return nil, invalid
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, invalid
	}
	parts := strings.SplitN(string(decoded), "|", 2)
	if len(parts) != 2 || !IsUUID(parts[1]) {
		return nil, invalid
	}
	at, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, invalid
	}
	return &Cursor{At: at, ID: strings.ToLower(parts[1])}, nil
}
