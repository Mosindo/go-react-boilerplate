package photos

import (
	"bytes"
	"encoding/binary"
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
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageReencodesAndResizes(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, 2000, 1000))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1440 || out.Height != 720 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, format, err := image.DecodeConfig(bytes.NewReader(out.Data)); err != nil || format != "jpeg" {
		t.Fatalf("output must be a JPEG, got %q (%v)", format, err)
	}
}

func TestProcessImageRejectsInvalidInput(t *testing.T) {
	if _, err := ProcessImage([]byte("<script>alert(1)</script>")); !errors.Is(err, ErrUnsupportedImage) {
		t.Fatalf("expected unsupported, got %v", err)
	}
	if _, err := ProcessImage([]byte("GIF89a\x01\x00\x01\x00")); !errors.Is(err, ErrUnsupportedImage) {
		t.Fatalf("gif must be rejected, got %v", err)
	}
	if _, err := ProcessImage(encodePNG(t, 100, 100)); !errors.Is(err, ErrImageTooSmall) {
		t.Fatalf("expected too small, got %v", err)
	}
}

// buildJPEGWithOrientation returns a JPEG whose APP1 EXIF block carries the
// given orientation tag.
func buildJPEGWithOrientation(t *testing.T, w, h, orientation int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, img, nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x01")
	entry := make([]byte, 12)
	binary.BigEndian.PutUint16(entry[0:], 0x0112)
	binary.BigEndian.PutUint16(entry[2:], 3)
	binary.BigEndian.PutUint32(entry[4:], 1)
	binary.BigEndian.PutUint16(entry[8:], uint16(orientation))
	tiff = append(tiff, entry...)
	tiff = append(tiff, 0, 0, 0, 0)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	seg = append(seg, payload...)
	raw := plain.Bytes()
	out := append([]byte{}, raw[:2]...)
	out = append(out, seg...)
	return append(out, raw[2:]...)
}

func TestProcessImageAppliesExifOrientation(t *testing.T) {
	raw := buildJPEGWithOrientation(t, 800, 400, 6)
	if got := jpegOrientation(raw); got != 6 {
		t.Fatalf("expected orientation 6, got %d", got)
	}
	out, err := ProcessImage(raw)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 400 || out.Height != 800 {
		t.Fatalf("rotated image should be portrait, got %dx%d", out.Width, out.Height)
	}
}
