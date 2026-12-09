package photos

import (
	"bytes"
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

func encodeJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessUploadResizesAndReencodes(t *testing.T) {
	out, err := ProcessUpload(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, format, err := image.DecodeConfig(bytes.NewReader(out.Data)); err != nil || format != "jpeg" {
		t.Fatalf("output should be a JPEG, got %q %v", format, err)
	}
}

func TestProcessUploadStripsMetadata(t *testing.T) {
	raw := encodeJPEG(t, 400, 400)
	// Inject an APP1/EXIF segment right after SOI.
	exif := append([]byte{0xFF, 0xE1, 0x00, 0x10}, []byte("Exif\x00\x00GPSDATA!")...)
	withExif := append(append([]byte{}, raw[:2]...), append(exif, raw[2:]...)...)
	out, err := ProcessUpload(withExif)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if bytes.Contains(out.Data, []byte("GPSDATA")) || bytes.Contains(out.Data, []byte("Exif")) {
		t.Fatal("metadata must be stripped")
	}
}

func TestProcessUploadRejectsDangerousInput(t *testing.T) {
	cases := map[string][]byte{
		"empty": {},
		"html":  []byte("<html><script>alert(1)</script></html>"),
		"svg":   []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		"gif":   []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"tiny":  encodeJPEG(t, 50, 50),
		"truncated": func() []byte {
			b := encodeJPEG(t, 400, 400)
			return b[:len(b)/3]
		}(),
	}
	for name, data := range cases {
		if _, err := ProcessUpload(data); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
	big := make([]byte, MaxUploadBytes+1)
	copy(big, encodeJPEG(t, 300, 300))
	if _, err := ProcessUpload(big); err != ErrImageTooLarge {
		t.Errorf("oversized: expected ErrImageTooLarge, got %v", err)
	}
}
