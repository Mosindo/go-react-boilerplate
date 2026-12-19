package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, x%h, color.RGBA{R: 200, G: 80, B: 120, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessReencodesAndResizes(t *testing.T) {
	res, err := Process(pngBytes(t, 3200, 1600))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.MimeType != "image/jpeg" || res.Width != 1600 || res.Height != 800 {
		t.Fatalf("unexpected result: %s %dx%d", res.MimeType, res.Width, res.Height)
	}
	if !bytes.HasPrefix(res.Data, []byte{0xFF, 0xD8, 0xFF}) {
		t.Fatal("expected JPEG output")
	}
}

func TestProcessRejectsNonImages(t *testing.T) {
	for _, raw := range [][]byte{
		[]byte("<html><script>alert(1)</script></html>"),
		[]byte("%PDF-1.7 fake"),
		{0x4d, 0x5a, 0x90, 0x00}, // PE executable header
	} {
		if _, err := Process(raw); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("expected ErrUnsupportedType, got %v", err)
		}
	}
}

func TestProcessRejectsTinyAndCorrupt(t *testing.T) {
	if _, err := Process(pngBytes(t, 50, 50)); !errors.Is(err, ErrTooSmall) {
		t.Fatalf("expected ErrTooSmall, got %v", err)
	}
	corrupt := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, bytes.Repeat([]byte{1}, 64)...)
	if _, err := Process(corrupt); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("expected ErrCorrupt, got %v", err)
	}
}
