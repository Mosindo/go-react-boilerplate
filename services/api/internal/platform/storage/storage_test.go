package storage

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestLocalRoundTrip(t *testing.T) {
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	key, err := NewKey("photos", ".jpg")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(context.Background(), key, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	f, err := s.Open(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(f)
	_ = f.Close()
	if string(data) != "hello" {
		t.Fatalf("unexpected content %q", data)
	}
	if err := s.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(context.Background(), key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestLocalRejectsTraversal(t *testing.T) {
	s, _ := NewLocal(t.TempDir())
	for _, key := range []string{"../etc/passwd", "photos/../../x.jpg", "/abs/path.jpg", "photos/abc.jpg"} {
		if err := s.Put(context.Background(), key, []byte("x")); err == nil {
			t.Fatalf("expected key %q to be rejected", key)
		}
	}
}
