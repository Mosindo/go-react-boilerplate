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
		img.Set(x, x%h, color.NRGBA{R: 200, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessReencodesAndResizes(t *testing.T) {
	out, err := Process(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("expected 1600x800, got %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be a JPEG: %v", err)
	}
}

func TestProcessStripsTrailingPayload(t *testing.T) {
	raw := append(encodePNG(t, 400, 400), []byte("<?php system($_GET['x']); ?>")...)
	out, err := Process(raw)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if bytes.Contains(out.Data, []byte("<?php")) {
		t.Fatal("re-encoded image must not contain the appended payload")
	}
}

func TestProcessRejectsDangerousInputs(t *testing.T) {
	cases := map[string]struct {
		data []byte
		want error
	}{
		"empty":      {nil, ErrEmptyFile},
		"html":       {[]byte("<html><script>alert(1)</script></html>"), ErrUnsupportedType},
		"svg":        {[]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), ErrUnsupportedType},
		"truncated":  {encodePNG(t, 400, 400)[:40], ErrInvalidImage},
		"tiny":       {encodePNG(t, 50, 50), ErrImageTooSmall},
		"oversized":  {make([]byte, MaxUploadBytes+1), ErrFileTooLarge},
		"fake magic": {append([]byte("\x89PNG\r\n\x1a\n"), []byte("garbage-garbage-garbage")...), ErrInvalidImage},
	}
	for name, c := range cases {
		if _, err := Process(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestFitWithin(t *testing.T) {
	if w, h := fitWithin(800, 600, 1600); w != 800 || h != 600 {
		t.Fatal("small images keep their size")
	}
	if w, h := fitWithin(1000, 3000, 1500); w != 500 || h != 1500 {
		t.Fatalf("portrait scaling wrong: %dx%d", w, h)
	}
}
