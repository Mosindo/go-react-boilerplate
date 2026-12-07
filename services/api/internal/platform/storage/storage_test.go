package storage

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestLocalRoundTripAndKeyValidation(t *testing.T) {
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := "photos/abc/0f0e-11.jpg"
	if err := s.Put(ctx, key, []byte("data")); err != nil {
		t.Fatalf("put: %v", err)
	}
	r, err := s.Open(ctx, key)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	b, _ := io.ReadAll(r)
	_ = r.Close()
	if string(b) != "data" {
		t.Fatalf("unexpected content %q", b)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Open(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	for _, bad := range []string{"../etc/passwd", "photos/../../x.jpg", "/abs.jpg", "photos/x.png", ""} {
		if err := s.Put(ctx, bad, []byte("x")); err == nil {
			t.Fatalf("expected key %q to be rejected", bad)
		}
	}
}
