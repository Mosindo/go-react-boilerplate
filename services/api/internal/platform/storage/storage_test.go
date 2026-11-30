package storage

import (
	"io"
	"testing"
)

func TestLocalDiskRoundTrip(t *testing.T) {
	d, err := NewLocalDisk(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Put("abc-1.jpg", []byte("data")); err != nil {
		t.Fatal(err)
	}
	f, info, err := d.Open("abc-1.jpg")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if string(b) != "data" || info.Size() != 4 {
		t.Fatalf("unexpected content %q", b)
	}
	if err := d.Delete("abc-1.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete("abc-1.jpg"); err != nil {
		t.Fatal("deleting a missing key should be a no-op")
	}
}

func TestLocalDiskRejectsTraversal(t *testing.T) {
	d, _ := NewLocalDisk(t.TempDir())
	for _, key := range []string{"../x.jpg", "a/b.jpg", "x.png", ".hidden.jpg", ""} {
		if err := d.Put(key, []byte("x")); err != ErrInvalidKey {
			t.Errorf("key %q should be rejected, got %v", key, err)
		}
	}
}
