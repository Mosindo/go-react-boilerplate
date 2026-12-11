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
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, x%h, color.RGBA{R: 200, G: 90, B: 60, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageResizesAndReencodesAsJPEG(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.DecodeConfig(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output is not a JPEG: %v", err)
	}
}

func TestProcessImageRejectsDangerousInput(t *testing.T) {
	cases := map[string][]byte{
		"empty":     {},
		"html":      []byte("<html><script>alert(1)</script></html>"),
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"truncated": encodePNG(t, 400, 400)[:64],
	}
	for name, data := range cases {
		if _, err := ProcessImage(data); err == nil {
			t.Fatalf("%s: expected rejection", name)
		}
	}
	if _, err := ProcessImage(encodePNG(t, 100, 100)); !errors.Is(err, ErrImageTooSmall) {
		t.Fatalf("expected too small, got %v", err)
	}
}

func TestFitWithin(t *testing.T) {
	if w, h := fitWithin(800, 600, 1600); w != 800 || h != 600 {
		t.Fatalf("small images must keep their size, got %dx%d", w, h)
	}
	if w, h := fitWithin(1000, 4000, 1600); w != 400 || h != 1600 {
		t.Fatalf("unexpected portrait fit %dx%d", w, h)
	}
}
