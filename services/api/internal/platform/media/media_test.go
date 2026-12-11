package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	raw := s.URL("0123456789abcdef0123456789abcdef.jpg")
	if !strings.HasPrefix(raw, "/media/0123456789abcdef0123456789abcdef.jpg?") {
		t.Fatalf("unexpected url %s", raw)
	}
	u, _ := url.Parse(raw)
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify("0123456789abcdef0123456789abcdef.jpg", exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify("ffffffffffffffffffffffffffffffff.jpg", exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	if s.Verify("0123456789abcdef0123456789abcdef.jpg", exp+"0", sig) {
		t.Fatal("signature must be bound to the expiry")
	}

	s.now = func() time.Time { return time.Now().Add(3 * time.Hour) }
	if s.Verify("0123456789abcdef0123456789abcdef.jpg", exp, sig) {
		t.Fatal("expired url must be rejected")
	}
}
