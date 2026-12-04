package storage

import (
	"context"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestValidKey(t *testing.T) {
	for _, k := range []string{"photos/abc/123e4567-e89b.jpg", "a.jpg"} {
		if !ValidKey(k) {
			t.Errorf("expected %q to be valid", k)
		}
	}
	for _, k := range []string{"../etc/passwd", "photos/../x.jpg", "/abs.jpg", "photos/x.png", "Photos/x.jpg", ""} {
		if ValidKey(k) {
			t.Errorf("expected %q to be invalid", k)
		}
	}
}

func TestLocalStoreLifecycle(t *testing.T) {
	ctx := context.Background()
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, "photos/u1/p1.jpg", strings.NewReader("data")); err != nil {
		t.Fatalf("put: %v", err)
	}
	f, err := store.Open(ctx, "photos/u1/p1.jpg")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	content, _ := io.ReadAll(f)
	_ = f.Close()
	if string(content) != "data" {
		t.Fatalf("unexpected content %q", content)
	}
	if err := store.Delete(ctx, "photos/u1/p1.jpg"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Open(ctx, "photos/u1/p1.jpg"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := store.Put(ctx, "../escape.jpg", strings.NewReader("x")); err != ErrInvalidKey {
		t.Fatalf("expected ErrInvalidKey, got %v", err)
	}
}

func TestSignerURLs(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	s.now = func() time.Time { return now }

	raw := s.URL("photos/u/p.jpg")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Path != "/media/photos/u/p.jpg" {
		t.Fatalf("unexpected path %s", u.Path)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify("photos/u/p.jpg", exp, sig) {
		t.Fatal("signature should verify")
	}
	if s.Verify("photos/u/other.jpg", exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	if s.URL("photos/u/p.jpg") != raw {
		t.Fatal("URL must be stable within a window")
	}
	now = now.Add(25 * time.Hour)
	if s.Verify("photos/u/p.jpg", exp, sig) {
		t.Fatal("expired signature must be rejected")
	}
}
