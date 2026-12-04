package photos

import (
	"bytes"
	"encoding/binary"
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

func TestProcessImageReencodesAndResizes(t *testing.T) {
	out, err := ProcessImage(bytes.NewReader(encodePNG(t, 2000, 1000)), 10<<20)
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
		max  int64
		want error
	}{
		"not an image": {[]byte("<html><script>alert(1)</script></html>"), 1 << 20, ErrUnsupportedType},
		"too small":    {encodePNG(t, 100, 100), 1 << 20, ErrImageTooSmall},
		"too heavy":    {encodePNG(t, 300, 300), 100, ErrFileTooLarge},
		"truncated":    {encodePNG(t, 300, 300)[:60], 1 << 20, ErrInvalidImage},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ProcessImage(bytes.NewReader(tc.data), tc.max); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

// buildJPEGWithOrientation inserts a minimal EXIF APP1 segment.
func buildJPEGWithOrientation(t *testing.T, w, h int, orientation uint16) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, img, nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1}
	entry := make([]byte, 12)
	binary.BigEndian.PutUint16(entry[0:], 0x0112)
	binary.BigEndian.PutUint16(entry[2:], 3)
	binary.BigEndian.PutUint32(entry[4:], 1)
	binary.BigEndian.PutUint16(entry[8:], orientation)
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

func TestProcessImageAppliesOrientationAndStripsExif(t *testing.T) {
	src := buildJPEGWithOrientation(t, 400, 240, 6)
	if jpegOrientation(src) != 6 {
		t.Fatal("orientation should be parsed")
	}
	out, err := ProcessImage(bytes.NewReader(src), 10<<20)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 240 || out.Height != 400 {
		t.Fatalf("expected rotated 240x400, got %dx%d", out.Width, out.Height)
	}
	if bytes.Contains(out.Data, []byte("Exif")) {
		t.Fatal("EXIF metadata must be stripped")
	}
}
