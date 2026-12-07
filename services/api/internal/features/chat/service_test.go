package chat

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeContent(t *testing.T) {
	if got, err := NormalizeContent("  salut\r\n !  "); err != nil || got != "salut\n !" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	if _, err := NormalizeContent(" \n\t "); !errors.Is(err, ErrEmptyMessage) {
		t.Fatalf("expected empty error, got %v", err)
	}
	if _, err := NormalizeContent(strings.Repeat("é", MaxMessageRunes)); err != nil {
		t.Fatalf("2000 runes must be accepted: %v", err)
	}
	if _, err := NormalizeContent(strings.Repeat("a", MaxMessageRunes+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected too long, got %v", err)
	}
}

func TestPreview(t *testing.T) {
	if Preview("hello\n  world") != "hello world" {
		t.Fatal("whitespace must be collapsed")
	}
	long := strings.Repeat("ab ", 50)
	if p := Preview(long); len([]rune(p)) != 80 || !strings.HasSuffix(p, "...") {
		t.Fatalf("unexpected preview %q", p)
	}
}
