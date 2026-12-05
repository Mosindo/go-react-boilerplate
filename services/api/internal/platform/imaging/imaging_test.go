package imaging

import (
	"bytes"
	"image"
	"image/color"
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

func TestProcessReencodesAndDownscales(t *testing.T) {
	res, err := Process(pngBytes(t, 2000, 1000))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.Width != MaxOutputSide || res.Height != 720 {
		t.Fatalf("unexpected size %dx%d", res.Width, res.Height)
	}
	if !bytes.HasPrefix(res.Data, []byte{0xFF, 0xD8}) {
		t.Fatal("expected JPEG output")
	}
}

func TestProcessRejectsInvalidInputs(t *testing.T) {
	if _, err := Process([]byte("<?php echo 'hi'; ?>")); err != ErrUnsupportedType {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
	if _, err := Process(pngBytes(t, 100, 100)); err != ErrTooSmall {
		t.Fatalf("expected ErrTooSmall, got %v", err)
	}
	truncated := pngBytes(t, 300, 300)[:200]
	if _, err := Process(truncated); err == nil {
		t.Fatal("expected truncated image to be rejected")
	}
	if _, err := Process(nil); err != ErrCorrupted {
		t.Fatalf("expected ErrCorrupted, got %v", err)
	}
}

func TestApplyOrientationSwapsDimensions(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	out := applyOrientation(src, 6)
	if out.Bounds().Dx() != 2 || out.Bounds().Dy() != 4 {
		t.Fatalf("expected 2x4, got %v", out.Bounds())
	}
	if r, _, _, _ := out.At(1, 0).RGBA(); r == 0 {
		t.Fatal("expected top-left pixel to move to top-right after 90° rotation")
	}
}

func TestTiffOrientationParsesLittleEndian(t *testing.T) {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0}
	if got := tiffOrientation(tiff); got != 6 {
		t.Fatalf("expected orientation 6, got %d", got)
	}
}
