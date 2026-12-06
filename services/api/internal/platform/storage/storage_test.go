package storage

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestLocalRoundTripAndTraversal(t *testing.T) {
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key, err := NewKey("photos", ".jpg")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(ctx, key, []byte("hello")); err != nil {
		t.Fatalf("put: %v", err)
	}
	f, err := s.Open(ctx, key)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	data, _ := io.ReadAll(f)
	_ = f.Close()
	if string(data) != "hello" {
		t.Fatalf("unexpected content %q", data)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Open(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	for _, bad := range []string{"../escape", "/abs", "a/../../b", ""} {
		if err := s.Put(ctx, bad, []byte("x")); err == nil {
			t.Errorf("expected key %q to be rejected", bad)
		}
	}
}
