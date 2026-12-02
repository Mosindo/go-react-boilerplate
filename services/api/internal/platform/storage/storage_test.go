package storage

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestLocalStoreRoundTripAndKeyValidation(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := "0123456789abcdef0123456789abcdef.jpg"
	if err := store.Put(ctx, key, []byte("hello")); err != nil {
		t.Fatalf("put: %v", err)
	}
	obj, _, err := store.Open(ctx, key)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	data, _ := io.ReadAll(obj)
	_ = obj.Close()
	if string(data) != "hello" {
		t.Fatalf("unexpected content %q", data)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, _, err := store.Open(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found after delete, got %v", err)
	}
	for _, bad := range []string{"../../etc/passwd", "abc.jpg", "0123456789abcdef0123456789abcdef.png", "/0123456789abcdef0123456789abcdef.jpg"} {
		if err := store.Put(ctx, bad, []byte("x")); !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("expected invalid key for %q, got %v", bad, err)
		}
	}
}
