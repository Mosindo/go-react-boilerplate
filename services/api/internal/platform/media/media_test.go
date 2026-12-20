package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignedURLRoundTrip(t *testing.T) {
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	s := NewSigner(DeriveSecret([]byte("0123456789abcdef0123456789abcdef")))
	s.now = func() time.Time { return now }

	raw := s.URL("https://api.test", "abc.jpg")
	if !strings.HasPrefix(raw, "https://api.test/media/abc.jpg?") {
		t.Fatalf("unexpected url %s", raw)
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	exp, sig := parsed.Query().Get("exp"), parsed.Query().Get("sig")
	if !s.Verify("abc.jpg", exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify("other.jpg", exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	if s.Verify("abc.jpg", exp, strings.Repeat("0", len(sig))) {
		t.Fatal("forged signature must fail")
	}

	// URLs are stable within a window.
	now = now.Add(time.Hour)
	if s.URL("https://api.test", "abc.jpg") != raw {
		t.Fatal("expected stable URL within the same window")
	}

	now = now.Add(13 * time.Hour)
	if s.Verify("abc.jpg", exp, sig) {
		t.Fatal("expired URL must fail")
	}
}
