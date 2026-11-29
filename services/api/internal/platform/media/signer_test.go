package media

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	current := time.Unix(1_800_000_000, 0)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	s.now = func() time.Time { return current }

	raw := s.PhotoURL("photo-1")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u.Path, "/media/photos/photo-1") {
		t.Fatalf("unexpected path %s", u.Path)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify("photo-1", exp, sig) {
		t.Fatal("expected valid signature")
	}
	if s.Verify("photo-2", exp, sig) {
		t.Fatal("signature must be bound to the photo id")
	}
	if s.PhotoURL("photo-1") != raw {
		t.Fatal("URL should be stable inside a window for caching")
	}
	current = current.Add(3 * time.Hour)
	if s.Verify("photo-1", exp, sig) {
		t.Fatal("expired signature must be rejected")
	}
}
