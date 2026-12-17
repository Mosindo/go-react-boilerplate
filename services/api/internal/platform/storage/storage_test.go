package storage

import (
	"bytes"
	"context"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignerRoundTripAndExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	s.now = func() time.Time { return now }

	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	raw := s.URL(key)
	if !strings.HasPrefix(raw, "/media/"+key+"?") {
		t.Fatalf("unexpected url %s", raw)
	}
	u, _ := url.Parse(raw)
	exp, sig := u.Query().Get("exp"), u.Query().Get("sig")

	if !s.Verify(key, exp, sig) {
		t.Fatal("expected signature to verify")
	}
	if s.Verify(key, exp, sig+"x") {
		t.Fatal("tampered signature must fail")
	}
	other, _ := NewKey()
	if s.Verify(other, exp, sig) {
		t.Fatal("signature must be bound to the key")
	}
	now = now.Add(2 * time.Hour)
	if s.Verify(key, exp, sig) {
		t.Fatal("expired url must fail")
	}
}

func TestLocalStoreRejectsTraversal(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.Put(ctx, "../../etc/passwd", bytes.NewReader([]byte("x"))); err == nil {
		t.Fatal("expected invalid key to be rejected")
	}
	key, _ := NewKey()
	if err := store.Put(ctx, key, bytes.NewReader([]byte("hello"))); err != nil {
		t.Fatal(err)
	}
	r, err := store.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(r)
	r.Close()
	if string(data) != "hello" {
		t.Fatalf("unexpected content %q", data)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(ctx, key); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
