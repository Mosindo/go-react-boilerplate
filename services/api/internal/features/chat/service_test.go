package chat

import (
	"strings"
	"testing"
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
