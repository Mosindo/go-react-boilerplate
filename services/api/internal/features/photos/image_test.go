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
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 100, A: 200})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageReencodesAndDownscales(t *testing.T) {
	out, err := processImage(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out.Data))
	if err != nil || format != "jpeg" || cfg.Width != 1600 {
		t.Fatalf("output must be a valid jpeg: %v %s", err, format)
	}
}

func TestProcessImageStripsMetadata(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	raw := buf.Bytes()
	// Inject an APP1 (EXIF) segment right after SOI.
	exif := append([]byte{0xFF, 0xE1, 0x00, 0x10}, []byte("Exif\x00\x00GPS-SECRET")...)
	withExif := append(append([]byte{}, raw[:2]...), append(exif, raw[2:]...)...)
	out, err := processImage(withExif)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if bytes.Contains(out.Data, []byte("GPS-SECRET")) {
		t.Fatal("metadata must be stripped")
	}
}

func TestProcessImageRejectsBadInput(t *testing.T) {
	cases := map[string][]byte{
		"empty": {},
		"text":  []byte("hello, I am not an image"),
		"html":  []byte("<html><script>alert(1)</script></html>"),
		"gif":   []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
	}
	for name, raw := range cases {
		if _, err := processImage(raw); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	truncated := encodePNG(t, 50, 50)[:60]
	if _, err := processImage(truncated); !errors.Is(err, ErrImageInvalid) {
		t.Errorf("truncated png: expected ErrImageInvalid, got %v", err)
	}
}
