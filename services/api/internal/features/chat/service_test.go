package chat

import (
	"strings"
	"testing"
)

func TestNormalizeMessage(t *testing.T) {
	if _, err := NormalizeMessage("   \n\t "); err != ErrInvalidMessage {
		t.Fatalf("blank messages must be rejected, got %v", err)
	}
	if _, err := NormalizeMessage(strings.Repeat("é", MaxMessageRunes+1)); err != ErrInvalidMessage {
		t.Fatalf("too long messages must be rejected, got %v", err)
	}
	got, err := NormalizeMessage("  salut\x07 !\nça va ?  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "salut !\nça va ?" {
		t.Fatalf("unexpected body %q", got)
	}
}
