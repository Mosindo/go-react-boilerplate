package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	now := time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)
	s.now = func() time.Time { return now }

	raw := s.PhotoURL("11111111-1111-1111-1111-111111111111")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(u.Path, "/media/photos/")
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify(id, exp, sig) {
		t.Fatalf("expected signature to verify")
	}
	if s.Verify("22222222-2222-2222-2222-222222222222", exp, sig) {
		t.Fatalf("signature must be bound to the photo id")
	}
	if s.Verify(id, exp+"0", sig) {
		t.Fatalf("signature must be bound to expiry")
	}
	other := NewSigner([]byte("another-secret-another-secret-xx"))
	other.now = s.now
	if other.Verify(id, exp, sig) {
		t.Fatalf("signature must depend on the secret")
	}
	now = now.Add(3 * time.Hour)
	if s.Verify(id, exp, sig) {
		t.Fatalf("expired URL must be rejected")
	}
}
