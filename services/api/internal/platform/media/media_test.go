package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func parse(t *testing.T, raw string) (string, string, string) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(u.Path, "/media/photos/")
	return id, u.Query().Get("e"), u.Query().Get("s")
}

func TestSignerRoundTripAndTamper(t *testing.T) {
	now := time.Date(2026, 3, 1, 10, 15, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	s.now = func() time.Time { return now }

	id, exp, sig := parse(t, s.PhotoURL("photo-1"))
	if id != "photo-1" {
		t.Fatalf("unexpected id %q", id)
	}
	if _, ok := s.Verify(id, exp, sig); !ok {
		t.Fatal("expected valid signature")
	}
	if _, ok := s.Verify("photo-2", exp, sig); ok {
		t.Fatal("signature must be bound to the photo id")
	}
	if _, ok := s.Verify(id, exp+"1", sig); ok {
		t.Fatal("signature must be bound to the expiry")
	}

	// URL is stable inside a window (cacheable).
	now = now.Add(30 * time.Minute)
	if again := s.PhotoURL("photo-1"); !strings.Contains(again, sig) {
		t.Fatal("expected stable URL inside window")
	}

	now = now.Add(3 * time.Hour)
	if _, ok := s.Verify(id, exp, sig); ok {
		t.Fatal("expected expired signature to fail")
	}

	other := NewSigner([]byte("another-secret-another-secret-xx"))
	other.now = s.now
	if _, ok := other.Verify(id, exp, sig); ok {
		t.Fatal("different key must not verify")
	}
}
