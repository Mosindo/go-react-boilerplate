package storage

import (
	"io"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLocalStoreRoundTripAndKeyValidation(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(key, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	f, err := store.Open(key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(f)
	_ = f.Close()
	if string(data) != "hello" {
		t.Fatalf("unexpected content %q", data)
	}
	if err := store.Delete(key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(key); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	for _, bad := range []string{"../etc/passwd", "abc.jpg", strings.Repeat("a", 32) + ".png", "/" + strings.Repeat("a", 32) + ".jpg"} {
		if err := store.Put(bad, []byte("x")); err != ErrInvalidKey {
			t.Fatalf("expected ErrInvalidKey for %q, got %v", bad, err)
		}
	}
}

func TestURLSigner(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	s := NewURLSigner([]byte("0123456789abcdef0123456789abcdef"))
	s.now = func() time.Time { return now }

	key := strings.Repeat("b", 32) + ".jpg"
	raw := s.URL(key)
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")
	if !s.Verify(key, exp, sig) {
		t.Fatal("fresh signature must verify")
	}
	if s.Verify(strings.Repeat("c", 32)+".jpg", exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	if s.URL(key) != raw {
		t.Fatal("URLs must be stable within a bucket for caching")
	}
	now = now.Add(13 * time.Hour)
	if s.Verify(key, exp, sig) {
		t.Fatal("expired signature must be rejected")
	}
}
