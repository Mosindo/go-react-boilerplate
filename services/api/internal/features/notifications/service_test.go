package notifications

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPreview(t *testing.T) {
	if Preview("court") != "court" {
		t.Fatal("short text must be untouched")
	}
	long := strings.Repeat("é", 200)
	p := Preview(long)
	if utf8.RuneCountInString(p) != previewRunes || !strings.HasSuffix(p, "…") {
		t.Fatalf("unexpected preview %q", p)
	}
}
