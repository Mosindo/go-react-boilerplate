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
	out, err := processImage(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("expected 1600x800, got %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be a valid JPEG: %v", err)
	}
}

func TestProcessImageStripsMetadata(t *testing.T) {
	var src bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 300, 300))
	if err := jpeg.Encode(&src, img, nil); err != nil {
		t.Fatal(err)
	}
	raw := src.Bytes()
	// Inject a fake APP1/EXIF segment right after the SOI marker.
	exif := append([]byte{0xFF, 0xE1, 0x00, 0x10}, []byte("Exif\x00\x00GPS-SECRET")...)
	withExif := append(append([]byte{}, raw[:2]...), append(exif, raw[2:]...)...)

	out, err := processImage(withExif)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if bytes.Contains(out.Data, []byte("GPS-SECRET")) || bytes.Contains(out.Data, []byte("Exif")) {
		t.Fatal("metadata must be stripped by re-encoding")
	}
}

func TestProcessImageRejectsDangerousInput(t *testing.T) {
	cases := map[string][]byte{
		"html":     []byte("<html><script>alert(1)</script></html>"),
		"svg":      []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		"gif":      []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"truncPNG": encodePNG(t, 400, 400)[:100],
	}
	for name, raw := range cases {
		if _, err := processImage(raw); err == nil {
			t.Errorf("%s should be rejected", name)
		}
	}
	if _, err := processImage(encodePNG(t, 100, 400)); !errors.Is(err, ErrImageTooSmall) {
		t.Fatalf("expected ErrImageTooSmall, got %v", err)
	}
}

func TestSamePhotoSet(t *testing.T) {
	if !samePhotoSet([]string{"a", "b"}, []string{"b", "a"}) {
		t.Fatal("permutation must be accepted")
	}
	if samePhotoSet([]string{"a", "b"}, []string{"a", "a"}) {
		t.Fatal("duplicates must be rejected")
	}
	if samePhotoSet([]string{"a", "b"}, []string{"a"}) {
		t.Fatal("missing ids must be rejected")
	}
}
