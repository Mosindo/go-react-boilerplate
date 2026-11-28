package storage

import (
	"context"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTripAndExpiry(t *testing.T) {
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	s.now = func() time.Time { return now }

	key, _ := NewKey()
	raw := s.URL(key)
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u.Path, "/media/") {
		t.Fatalf("unexpected path %q", u.Path)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify(key, exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify("ffffffffffffffffffffffffffffffff.jpg", exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	if s.URL(key) != raw {
		t.Fatal("URL should be stable within a window (cache friendly)")
	}

	now = now.Add(3 * time.Hour)
	if s.Verify(key, exp, sig) {
		t.Fatal("expired URL must be rejected")
	}
}

func TestLocalStorageLifecycle(t *testing.T) {
	l, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key, _ := NewKey()
	if err := l.Put(ctx, key, []byte("jpeg-bytes")); err != nil {
		t.Fatal(err)
	}
	r, err := l.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(r)
	r.Close()
	if string(data) != "jpeg-bytes" {
		t.Fatalf("unexpected data %q", data)
	}
	if err := l.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Open(ctx, key); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if _, err := l.Open(ctx, "../../etc/passwd"); err != ErrInvalidKey {
		t.Fatalf("expected ErrInvalidKey, got %v", err)
	}
}
