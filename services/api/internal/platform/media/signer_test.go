package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	now := time.Unix(1_700_000_000, 0)
	s.now = func() time.Time { return now }

	raw := s.PhotoURL("abc.jpg")
	if !strings.HasPrefix(raw, "/media/photos/abc.jpg?") {
		t.Fatalf("unexpected url %s", raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify("abc.jpg", exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify("other.jpg", exp, sig) {
		t.Fatal("signature must be bound to the file")
	}
	if s.Verify("abc.jpg", exp, sig+"x") {
		t.Fatal("tampered signature must fail")
	}
	now = now.Add(3 * time.Hour)
	if s.Verify("abc.jpg", exp, sig) {
		t.Fatal("expired url must fail")
	}
}

func TestSignerStableWithinBucket(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	base := time.Unix(1_700_000_000, 0).Truncate(time.Hour)
	s.now = func() time.Time { return base.Add(5 * time.Minute) }
	a := s.PhotoURL("x.jpg")
	s.now = func() time.Time { return base.Add(50 * time.Minute) }
	if b := s.PhotoURL("x.jpg"); a != b {
		t.Fatal("urls should be stable inside an hour bucket for caching")
	}
}
