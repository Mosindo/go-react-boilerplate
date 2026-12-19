package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	raw := s.URL("photo-1")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u.Path, "/media/photos/photo-1") {
		t.Fatalf("unexpected path %s", u.Path)
	}
	q := u.Query()
	if !s.Verify("photo-1", q.Get("exp"), q.Get("sig")) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify("photo-2", q.Get("exp"), q.Get("sig")) {
		t.Fatal("signature must be bound to the photo id")
	}
	if s.Verify("photo-1", q.Get("exp")+"0", q.Get("sig")) {
		t.Fatal("signature must be bound to the expiry")
	}
}

func TestSignerExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	s.now = func() time.Time { return now }
	u, _ := url.Parse(s.URL("p"))
	q := u.Query()
	now = now.Add(3 * time.Hour)
	if s.Verify("p", q.Get("exp"), q.Get("sig")) {
		t.Fatal("expected expired URL to be rejected")
	}
}

func TestSignerStableWithinHour(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 5, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	s.now = func() time.Time { return now }
	first := s.URL("p")
	now = now.Add(50 * time.Minute)
	if s.URL("p") != first {
		t.Fatal("expected URL to be stable within the same hour")
	}
}
