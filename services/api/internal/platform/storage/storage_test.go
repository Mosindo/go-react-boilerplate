package storage

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestLocalRejectsTraversal(t *testing.T) {
	l, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../etc/passwd", "a/../../b", "/abs", "UPPER", ""} {
		if err := l.Put(context.Background(), key, strings.NewReader("x")); err == nil {
			t.Errorf("expected key %q to be rejected", key)
		}
	}
}

func TestLocalRoundTrip(t *testing.T) {
	l, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := l.Put(ctx, "photos/u1/p1.jpg", strings.NewReader("hello")); err != nil {
		t.Fatal(err)
	}
	f, err := l.Open(ctx, "photos/u1/p1.jpg")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if string(b) != "hello" {
		t.Fatalf("unexpected content %q", b)
	}
	if err := l.Delete(ctx, "photos/u1/p1.jpg"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Open(ctx, "photos/u1/p1.jpg"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestURLSigner(t *testing.T) {
	s := NewURLSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	now := time.Now()
	exp, sig := s.Sign("photo-1", now)
	if !s.Verify("photo-1", exp, sig, now) {
		t.Fatal("expected valid signature")
	}
	if s.Verify("photo-2", exp, sig, now) {
		t.Fatal("signature must be bound to resource")
	}
	if s.Verify("photo-1", exp+1, sig, now) {
		t.Fatal("signature must be bound to expiry")
	}
	if s.Verify("photo-1", exp, sig, time.Unix(exp+1, 0)) {
		t.Fatal("expired signature must be rejected")
	}
	exp2, sig2 := s.Sign("photo-1", now.Add(time.Second))
	if exp2 != exp || sig2 != sig {
		t.Fatal("signatures should be stable within a window for caching")
	}
}
