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
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 128, A: 200})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageReencodesPNGToJPEG(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, 400, 300))
	if err != nil {
		t.Fatal(err)
	}
	if out.Width != 400 || out.Height != 300 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output is not a JPEG: %v", err)
	}
}

func TestProcessImageDownscales(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, 2000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	if out.Width != TargetLongEdge || out.Height != TargetLongEdge/2 {
		t.Fatalf("expected downscale to %d, got %dx%d", TargetLongEdge, out.Width, out.Height)
	}
}

func TestProcessImageRejectsDangerousInput(t *testing.T) {
	if _, err := ProcessImage([]byte("<?php system($_GET['c']); ?>")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected unsupported type, got %v", err)
	}
	if _, err := ProcessImage([]byte("GIF89a......")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected GIF rejected, got %v", err)
	}
	if _, err := ProcessImage(encodePNG(t, 100, 100)); !errors.Is(err, ErrImageTooSmall) {
		t.Fatalf("expected too small, got %v", err)
	}
	// Truncated PNG: valid signature, broken body.
	data := encodePNG(t, 300, 300)
	if _, err := ProcessImage(data[:60]); err == nil {
		t.Fatal("expected truncated image to fail")
	}
	if _, err := ProcessImage(nil); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected invalid image, got %v", err)
	}
}

func TestProcessImageRejectsDecompressionBomb(t *testing.T) {
	// Forge a PNG header claiming 20000x20000 pixels.
	data := encodePNG(t, 300, 300)
	forged := append([]byte{}, data...)
	// IHDR width/height live at bytes 16..23.
	forged[16], forged[17], forged[18], forged[19] = 0, 0, 0x4e, 0x20
	forged[20], forged[21], forged[22], forged[23] = 0, 0, 0x4e, 0x20
	if _, err := ProcessImage(forged); err == nil {
		t.Fatal("expected oversized image to be rejected")
	}
}
