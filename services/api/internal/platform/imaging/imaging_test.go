package imaging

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
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 120, A: 200})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessReencodesPNGToJPEG(t *testing.T) {
	res, err := Process(bytes.NewReader(encodePNG(t, 400, 300)))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.Mime != "image/jpeg" || res.Width != 400 || res.Height != 300 {
		t.Fatalf("unexpected result %+v", res)
	}
	if _, err := jpeg.Decode(bytes.NewReader(res.Data)); err != nil {
		t.Fatalf("output is not a valid jpeg: %v", err)
	}
}

func TestProcessDownscalesLargeImages(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3200, 1000))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	res, err := Process(&buf)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.Width != MaxStoredEdge || res.Height != 500 {
		t.Fatalf("expected 1600x500, got %dx%d", res.Width, res.Height)
	}
}

func TestProcessRejectsNonImages(t *testing.T) {
	_, err := Process(bytes.NewReader([]byte("<?php echo 'hi'; ?>")))
	if !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	if _, err := Process(bytes.NewReader(gif)); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected gif to be rejected, got %v", err)
	}
}

func TestProcessRejectsTinyAndOversized(t *testing.T) {
	if _, err := Process(bytes.NewReader(encodePNG(t, 50, 50))); !errors.Is(err, ErrTooSmall) {
		t.Fatalf("expected ErrTooSmall, got %v", err)
	}
	big := bytes.Repeat([]byte{0xff}, MaxUploadBytes+10)
	if _, err := Process(bytes.NewReader(big)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("expected ErrTooLarge, got %v", err)
	}
}

func TestProcessRejects16BitPNG(t *testing.T) {
	img := image.NewNRGBA64(image.Rect(0, 0, 300, 300))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if _, err := Process(&buf); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected 16-bit png rejected, got %v", err)
	}
}

func TestProcessRejectsTruncatedImage(t *testing.T) {
	data := encodePNG(t, 300, 300)
	if _, err := Process(bytes.NewReader(data[:len(data)/2])); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage, got %v", err)
	}
}
