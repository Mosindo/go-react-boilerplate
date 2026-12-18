package storage

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestLocalStorageRoundTripAndKeyValidation(t *testing.T) {
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := "photos/abc/0123.jpg"
	if err := s.Put(ctx, key, []byte("hello")); err != nil {
		t.Fatalf("put: %v", err)
	}
	obj, err := s.Open(ctx, key)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	data, _ := io.ReadAll(obj.Reader)
	obj.Reader.Close()
	if string(data) != "hello" || obj.Size != 5 {
		t.Fatalf("unexpected content %q size %d", data, obj.Size)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Open(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	for _, bad := range []string{"../etc/passwd.jpg", "/abs.jpg", "photos/../../x.jpg", "Photos/UP.jpg", "noext"} {
		if err := s.Put(ctx, bad, []byte("x")); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("key %q should be rejected, got %v", bad, err)
		}
	}
}
