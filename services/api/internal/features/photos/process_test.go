package photos

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func encodePNG(t *testing.T, w, h int) []byte {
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

func TestProcessImageResizesAndReencodes(t *testing.T) {
	out, err := processImage(encodePNG(t, 3000, 1500))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.width != 1440 || out.height != 720 {
		t.Fatalf("unexpected size %dx%d", out.width, out.height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.data)); err != nil {
		t.Fatalf("output is not a JPEG: %v", err)
	}
}

func TestProcessImageRejects(t *testing.T) {
	if _, err := processImage(encodePNG(t, 100, 100)); !errors.Is(err, ErrImageTooSmall) {
		t.Fatalf("expected too small, got %v", err)
	}
	if _, err := processImage([]byte("<?php system($_GET['c']); ?>")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected unsupported type, got %v", err)
	}
	if _, err := processImage([]byte("GIF89a......")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected gif to be rejected, got %v", err)
	}
	truncated := encodePNG(t, 400, 400)[:200]
	if _, err := processImage(truncated); err == nil {
		t.Fatal("expected truncated image to fail")
	}
}

func TestFitWithin(t *testing.T) {
	if w, h := fitWithin(800, 600, 1440); w != 800 || h != 600 {
		t.Fatalf("small images must not be upscaled: %dx%d", w, h)
	}
	if w, h := fitWithin(1000, 4000, 1440); w != 360 || h != 1440 {
		t.Fatalf("portrait: %dx%d", w, h)
	}
}
