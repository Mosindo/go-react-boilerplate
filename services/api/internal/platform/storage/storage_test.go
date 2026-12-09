package storage

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLocalStoreRejectsUnsafeKeys(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../secret.jpg", "a.png", "", "123e4567-e89b-12d3-a456-426614174000.jpg/../x"} {
		if err := store.Put(key, []byte("x")); err == nil {
			t.Errorf("expected key %q to be rejected", key)
		}
	}
	key := "123e4567-e89b-12d3-a456-426614174000.jpg"
	if err := store.Put(key, []byte("data")); err != nil {
		t.Fatalf("put: %v", err)
	}
	if _, err := store.Path(key); err != nil {
		t.Fatalf("path: %v", err)
	}
	if err := store.Delete(key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Path(key); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestURLSigner(t *testing.T) {
	now := time.Date(2026, 3, 1, 10, 20, 0, 0, time.UTC)
	signer := NewURLSigner([]byte("0123456789abcdef0123456789abcdef"))
	signer.now = func() time.Time { return now }

	raw := signer.PhotoURL("photo-1")
	u, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(u.Path, "/media/photos/photo-1") {
		t.Fatalf("unexpected url %q", raw)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !signer.Verify("photo-1", exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if signer.Verify("photo-2", exp, sig) {
		t.Fatal("signature must be bound to the photo id")
	}
	if signer.Verify("photo-1", exp+"0", sig) {
		t.Fatal("signature must be bound to the expiry")
	}
	if signer.PhotoURL("photo-1") != raw {
		t.Fatal("url should be stable within the hour")
	}
	now = now.Add(3 * time.Hour)
	if signer.Verify("photo-1", exp, sig) {
		t.Fatal("expired signature must be rejected")
	}
}
