package chat

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeMessage(t *testing.T) {
	got, err := NormalizeMessage("  hello\x00 world\n ")
	if err != nil || got != "hello world" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	if _, err := NormalizeMessage(" \t\n "); err != ErrEmptyMessage {
		t.Fatal("blank message must be rejected")
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes+1)); err != ErrMessageTooLong {
		t.Fatal("long message must be rejected")
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatal("limit counts characters, not bytes")
	}
}

func TestMatchCursorRoundTrip(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	id := "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	gotAt, gotID, err := decodeMatchCursor(encodeMatchCursor(at, id))
	if err != nil || !gotAt.Equal(at) || gotID != id {
		t.Fatalf("round trip failed: %v %v %v", gotAt, gotID, err)
	}
	for _, bad := range []string{"!!", "bm90LWEtY3Vyc29y"} {
		if _, _, err := decodeMatchCursor(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestPreview(t *testing.T) {
	if p := preview(strings.Repeat("a", 200)); len([]rune(p)) != 80 {
		t.Fatalf("unexpected preview length %d", len([]rune(p)))
	}
}
