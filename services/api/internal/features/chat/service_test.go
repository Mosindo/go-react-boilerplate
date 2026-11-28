package chat

import (
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	if got, err := NormalizeMessage("  salut !  "); err != nil || got != "salut !" {
		t.Fatalf("got %q %v", got, err)
	}
	for _, bad := range []string{"", "   ", "\n\n", strings.Repeat("a", 2001)} {
		if _, err := NormalizeMessage(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
	if _, err := NormalizeMessage(strings.Repeat("é", 2000)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
}
