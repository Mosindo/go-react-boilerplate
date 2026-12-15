package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignedURLRoundTrip(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	now := time.Unix(1_700_000_000, 0)
	s.now = func() time.Time { return now }

	raw := s.URL("photos/abc.jpg")
	if !strings.HasPrefix(raw, "/media/photos/abc.jpg?") {
		t.Fatalf("unexpected url %q", raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify("photos/abc.jpg", exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify("photos/other.jpg", exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	if s.Verify("photos/abc.jpg", exp, sig+"x") {
		t.Fatal("tampered signature must fail")
	}

	// Same URL within the window (cache friendly).
	now = now.Add(10 * time.Minute)
	if s.URL("photos/abc.jpg") != raw {
		t.Fatal("expected stable URL within the window")
	}

	// Expired.
	now = now.Add(3 * time.Hour)
	if s.Verify("photos/abc.jpg", exp, sig) {
		t.Fatal("expired URL must fail")
	}
}
