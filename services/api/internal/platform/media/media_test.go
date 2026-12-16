package media

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessUploadReencodesAndResizes(t *testing.T) {
	out, err := ProcessUpload(makePNG(t, 2000, 1000))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1440 || out.Height != 720 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be a JPEG: %v", err)
	}
}

func TestProcessUploadRejectsDangerousInput(t *testing.T) {
	if _, err := ProcessUpload([]byte("<?php system($_GET['c']); ?>")); err != ErrUnsupportedType {
		t.Fatalf("expected unsupported type, got %v", err)
	}
	if _, err := ProcessUpload([]byte("GIF89a\x01\x00\x01\x00")); err != ErrUnsupportedType {
		t.Fatalf("expected GIF to be rejected, got %v", err)
	}
	if _, err := ProcessUpload(makePNG(t, 50, 50)); err != ErrImageTooSmall {
		t.Fatalf("expected too small, got %v", err)
	}
	truncated := makePNG(t, 300, 300)[:120]
	if _, err := ProcessUpload(truncated); err == nil {
		t.Fatal("expected truncated image to be rejected")
	}
}

func TestReadLimited(t *testing.T) {
	if _, err := ReadLimited(strings.NewReader("12345"), 4); err != ErrFileTooLarge {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
	data, err := ReadLimited(strings.NewReader("1234"), 4)
	if err != nil || string(data) != "1234" {
		t.Fatalf("unexpected result %q %v", data, err)
	}
}

func TestSignerRoundTrip(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	now := time.Date(2026, 5, 1, 10, 10, 0, 0, time.UTC)
	s.now = func() time.Time { return now }

	url := s.PhotoURL("photo-1")
	if !strings.HasPrefix(url, "/media/photos/photo-1?exp=") {
		t.Fatalf("unexpected url %s", url)
	}
	// URLs are stable inside a time bucket (cache friendly).
	now = now.Add(5 * time.Minute)
	if again := s.PhotoURL("photo-1"); again != url {
		t.Fatalf("expected stable url, got %s vs %s", again, url)
	}

	parts := strings.Split(strings.SplitN(url, "?", 2)[1], "&")
	exp := strings.TrimPrefix(parts[0], "exp=")
	sig := strings.TrimPrefix(parts[1], "sig=")
	if !s.Verify("photo-1", exp, sig) {
		t.Fatal("valid signature rejected")
	}
	if s.Verify("photo-2", exp, sig) {
		t.Fatal("signature must be bound to the photo id")
	}
	now = now.Add(3 * time.Hour)
	if s.Verify("photo-1", exp, sig) {
		t.Fatal("expired signature accepted")
	}
}

func TestStorageRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Path("../../etc/passwd"); err != ErrInvalidKey {
		t.Fatalf("expected invalid key, got %v", err)
	}
	key, err := s.Save([]byte("data"))
	if err != nil {
		t.Fatal(err)
	}
	path, err := s.Path(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
	if err := s.Delete(key); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("file should be deleted")
	}
}
