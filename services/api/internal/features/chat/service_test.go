package chat

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeBody(t *testing.T) {
	if got, err := normalizeBody("  salut \r\n toi  "); err != nil || got != "salut \n toi" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("é", MaxMessageRunes+1), "a\x07b"} {
		if _, err := normalizeBody(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestConversationCursorRoundTrip(t *testing.T) {
	at := time.Date(2026, 12, 5, 10, 0, 0, 123456789, time.UTC)
	raw := encodeCursor(storedConversation{ID: "2b1f6a8e-1111-4222-8333-444455556666", ActivityAt: at})
	c, err := decodeCursor(raw)
	if err != nil || c.ID != "2b1f6a8e-1111-4222-8333-444455556666" || !c.ActivityAt.Equal(at) {
		t.Fatalf("unexpected %+v %v", c, err)
	}
	for _, bad := range []string{"%%%", "bm90LWEtY3Vyc29y"} {
		if _, err := decodeCursor(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}
