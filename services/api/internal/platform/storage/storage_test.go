package storage

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestSignerRoundTrip(t *testing.T) {
	signer := NewSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	key, err := NewPhotoKey("2b1f6a8e-1111-4222-8333-444455556666")
	if err != nil {
		t.Fatalf("new key: %v", err)
	}
	k, exp, sig, err := ParseURL(signer.URL(key))
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	if k != key || !signer.Verify(k, exp, sig) {
		t.Fatal("expected signed url to verify")
	}
	if signer.Verify(k, exp, sig[:len(sig)-1]+"0") && sig[len(sig)-1] != '0' {
		t.Fatal("tampered signature must not verify")
	}
	other := NewSigner([]byte("another-secret-another-secret-xx"), time.Hour)
	if other.Verify(k, exp, sig) {
		t.Fatal("signature from another secret must not verify")
	}

	signer.now = func() time.Time { return time.Now().Add(3 * time.Hour) }
	if signer.Verify(k, exp, sig) {
		t.Fatal("expired url must not verify")
	}
}

func TestSignerURLIsStableWithinWindow(t *testing.T) {
	signer := NewSigner([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	base := time.Date(2026, 1, 1, 10, 5, 0, 0, time.UTC)
	signer.now = func() time.Time { return base }
	first := signer.URL("photos/2b1f6a8e-1111-4222-8333-444455556666/0123456789abcdef0123456789abcdef.jpg")
	signer.now = func() time.Time { return base.Add(30 * time.Minute) }
	second := signer.URL("photos/2b1f6a8e-1111-4222-8333-444455556666/0123456789abcdef0123456789abcdef.jpg")
	if first != second {
		t.Fatal("expected identical URLs within the same window for client caching")
	}
}

func TestLocalStorageRejectsTraversal(t *testing.T) {
	store, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../etc/passwd", "photos/../../x.jpg", "photos/abc/def.jpg", "/abs.jpg"} {
		if err := store.Put(context.Background(), key, []byte("x")); err == nil {
			t.Fatalf("expected key %q to be rejected", key)
		}
	}
	key, _ := NewPhotoKey("2b1f6a8e-1111-4222-8333-444455556666")
	if err := store.Put(context.Background(), key, []byte("data")); err != nil {
		t.Fatalf("put: %v", err)
	}
	f, err := store.Open(key)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	f.Close()
	if err := store.Delete(key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Open(key); !os.IsNotExist(err) {
		t.Fatalf("expected file to be gone, got %v", err)
	}
}
