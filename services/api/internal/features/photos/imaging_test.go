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
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessImageResizesAndReencodes(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be a JPEG: %v", err)
	}
}

func TestProcessImageRejectsBadInput(t *testing.T) {
	cases := map[string]struct {
		data []byte
		want error
	}{
		"empty":     {nil, ErrImageInvalid},
		"html":      {[]byte("<html><script>alert(1)</script></html>"), ErrUnsupportedType},
		"gif":       {[]byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), ErrUnsupportedType},
		"tiny":      {encodePNG(t, 50, 50), ErrImageTooSmall},
		"truncated": {encodePNG(t, 300, 300)[:100], ErrImageInvalid},
	}
	for name, c := range cases {
		if _, err := ProcessImage(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestApplyOrientationSwapsDimensions(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	if same := applyOrientation(src, 1); same != src {
		t.Fatalf("orientation 1 must be a no-op")
	}
	rotated := applyOrientation(src, 6)
	if rotated.Bounds().Dx() != 2 || rotated.Bounds().Dy() != 4 {
		t.Fatalf("expected 2x4, got %v", rotated.Bounds())
	}
	// Top-left pixel moves to the top-right corner after a 90° clockwise rotation.
	if r, _, _, _ := rotated.At(1, 0).RGBA(); r>>8 != 255 {
		t.Fatalf("expected red pixel at (1,0)")
	}
}

func TestJPEGOrientationParsing(t *testing.T) {
	// Minimal JPEG prefix with an EXIF APP1 segment carrying orientation=6 (big endian).
	exif := []byte{
		'E', 'x', 'i', 'f', 0, 0,
		'M', 'M', 0, 42, 0, 0, 0, 8, // TIFF header, IFD0 at offset 8
		0, 1, // one entry
		0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, 6, 0, 0, // orientation SHORT = 6
		0, 0, 0, 0,
	}
	data := []byte{0xFF, 0xD8, 0xFF, 0xE1, 0, byte(len(exif) + 2)}
	data = append(data, exif...)
	data = append(data, 0xFF, 0xD9)
	if got := jpegOrientation(data); got != 6 {
		t.Fatalf("expected orientation 6, got %d", got)
	}
	if got := jpegOrientation([]byte{0xFF, 0xD8, 0xFF, 0xD9}); got != 1 {
		t.Fatalf("expected default orientation, got %d", got)
	}
}
