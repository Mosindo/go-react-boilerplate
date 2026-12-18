package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner([]byte("a-very-long-secret-used-only-for-tests-0001"))
	now := time.Date(2026, 5, 1, 10, 7, 0, 0, time.UTC)
	raw := s.PhotoURL("photo-1", now)
	u, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(u.Path, "/photos/photo-1") {
		t.Fatalf("unexpected url %q", raw)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify("photo-1", exp, sig, now) {
		t.Fatal("fresh signature must verify")
	}
	if s.Verify("photo-2", exp, sig, now) {
		t.Fatal("signature must be bound to the photo id")
	}
	if s.Verify("photo-1", exp, sig, now.Add(2*time.Hour)) {
		t.Fatal("expired signature must be rejected")
	}
	if s.Verify("photo-1", exp, sig+"x", now) {
		t.Fatal("tampered signature must be rejected")
	}
	if s.PhotoURL("photo-1", now) != s.PhotoURL("photo-1", now.Add(time.Minute)) {
		t.Fatal("urls should be stable within a bucket for caching")
	}
}
