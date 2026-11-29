package storage

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestLocalRoundTripAndKeyValidation(t *testing.T) {
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.Put(ctx, "photos/abc.jpg", []byte("data")); err != nil {
		t.Fatalf("put: %v", err)
	}
	f, err := store.Open(ctx, "photos/abc.jpg")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	body, _ := io.ReadAll(f)
	f.Close()
	if string(body) != "data" {
		t.Fatalf("unexpected body %q", body)
	}
	if err := store.Delete(ctx, "photos/abc.jpg"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Open(ctx, "photos/abc.jpg"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	for _, bad := range []string{"../etc/passwd", "photos/../../x", "/abs", "Photos/A.jpg", ""} {
		if err := store.Put(ctx, bad, []byte("x")); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("key %q should be rejected, got %v", bad, err)
		}
	}
}
