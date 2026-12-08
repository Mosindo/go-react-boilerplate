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
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, 0, color.RGBA{R: 200, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageReencodesAndResizes(t *testing.T) {
	out, err := processImage(encodePNG(t, 3200, 1600))
	if err != nil {
		t.Fatal(err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be JPEG: %v", err)
	}
}

func TestProcessImageRejects(t *testing.T) {
	cases := map[string][]byte{
		"text":      []byte("<?php echo 'hi'; ?>"),
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		"too small": encodePNG(t, 100, 100),
		"truncated": encodePNG(t, 400, 400)[:60],
	}
	for name, data := range cases {
		if _, err := processImage(data); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestApplyOrientationRotates(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	out := applyOrientation(src, 6)
	if out.Bounds().Dx() != 2 || out.Bounds().Dy() != 4 {
		t.Fatalf("expected 2x4 after 90° rotation, got %v", out.Bounds())
	}
}

func TestParseTIFFOrientation(t *testing.T) {
	// Little-endian TIFF header with one IFD entry: orientation = 6.
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0}
	if got := parseTIFFOrientation(tiff); got != 6 {
		t.Fatalf("expected 6, got %d", got)
	}
}
