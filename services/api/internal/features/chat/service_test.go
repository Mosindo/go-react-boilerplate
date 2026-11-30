package chat

import (
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	if got, err := NormalizeMessage("  salut\r\nça va ?  "); err != nil || got != "salut\nça va ?" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	for _, bad := range []string{"", "   ", "a\x00b", strings.Repeat("é", 2001)} {
		if _, err := NormalizeMessage(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
	if _, err := NormalizeMessage(strings.Repeat("é", 2000)); err != nil {
		t.Fatal("2000 characters must be accepted")
	}
}
