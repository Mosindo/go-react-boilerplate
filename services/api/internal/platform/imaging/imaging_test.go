package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessResizesAndReencodes(t *testing.T) {
	res, err := Process(pngBytes(t, 3000, 2000))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.Width != 1440 || res.Height != 960 {
		t.Fatalf("unexpected size %dx%d", res.Width, res.Height)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(res.Thumb))
	if err != nil {
		t.Fatalf("thumb is not a jpeg: %v", err)
	}
	if cfg.Width != 480 {
		t.Fatalf("unexpected thumb width %d", cfg.Width)
	}
}

func TestProcessRejectsInvalidInput(t *testing.T) {
	if _, err := Process([]byte("<?php echo 'hi'; ?>")); err != ErrUnsupportedType {
		t.Fatalf("expected unsupported type, got %v", err)
	}
	if _, err := Process(pngBytes(t, 50, 50)); err != ErrTooSmall {
		t.Fatalf("expected too small, got %v", err)
	}
	truncated := pngBytes(t, 300, 300)[:200]
	if _, err := Process(truncated); err != ErrCorrupt {
		t.Fatalf("expected corrupt, got %v", err)
	}
}

func TestOrientRotates(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	marker := color.RGBA{255, 0, 0, 255}
	img.SetRGBA(0, 0, marker)
	rotated := orient(img, 6) // 90° clockwise
	if rotated.Bounds().Dx() != 2 || rotated.Bounds().Dy() != 3 {
		t.Fatalf("unexpected bounds %v", rotated.Bounds())
	}
	if rotated.RGBAAt(1, 0) != marker {
		t.Fatal("top-left pixel should move to top-right after a clockwise rotation")
	}
}

func TestJPEGOrientationParsing(t *testing.T) {
	// Minimal JPEG: SOI + APP1(Exif, little endian, one IFD entry orientation=6) + EOI.
	tiff := []byte{'I', 'I', 0x2A, 0x00, 0x08, 0, 0, 0, 0x01, 0x00,
		0x12, 0x01, 0x03, 0x00, 0x01, 0, 0, 0, 0x06, 0x00, 0x00, 0x00, 0, 0, 0, 0}
	payload := append([]byte("Exif\x00\x00"), tiff...)
	size := len(payload) + 2
	data := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte(size >> 8), byte(size)}
	data = append(data, payload...)
	data = append(data, 0xFF, 0xD9)
	if got := jpegOrientation(data); got != 6 {
		t.Fatalf("expected orientation 6, got %d", got)
	}
	if got := jpegOrientation([]byte{0x00, 0x01}); got != 1 {
		t.Fatalf("expected default orientation, got %d", got)
	}
}
