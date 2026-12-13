package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestValidKey(t *testing.T) {
	valid := []string{"photos/0a1b2c/ff00aa.jpg", "photos/abc.jpg"}
	invalid := []string{"../etc/passwd", "photos/../x.jpg", "/abs/x.jpg", "photos/x", "Photos/x.jpg", "photos//x.jpg", ""}
	for _, k := range valid {
		if !ValidKey(k) {
			t.Errorf("expected %q valid", k)
		}
	}
	for _, k := range invalid {
		if ValidKey(k) {
			t.Errorf("expected %q invalid", k)
		}
	}
}

func TestLocalRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(ctx, "photos/u1/a1.jpg", strings.NewReader("hello")); err != nil {
		t.Fatalf("put: %v", err)
	}
	obj, err := s.Open(ctx, "photos/u1/a1.jpg")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	data, _ := io.ReadAll(obj)
	obj.Close()
	if string(data) != "hello" || obj.Size() != 5 {
		t.Fatalf("unexpected content %q size %d", data, obj.Size())
	}
	if err := s.Delete(ctx, "photos/u1/a1.jpg"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Open(ctx, "photos/u1/a1.jpg"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if err := s.Delete(ctx, "photos/u1/a1.jpg"); err != nil {
		t.Fatalf("delete missing should be no-op: %v", err)
	}
	if err := s.Put(ctx, "../escape.jpg", strings.NewReader("x")); err == nil {
		t.Fatal("expected traversal key to be rejected")
	}
}
