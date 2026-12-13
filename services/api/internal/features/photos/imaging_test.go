package photos

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"example.com/api/internal/platform/apperr"
)

func makeImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 100, 255})
		}
	}
	// Mark the top-left pixel red to track orientation.
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	return img
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// withExifOrientation inserts a minimal APP1 EXIF segment after SOI.
func withExifOrientation(jpg []byte, orientation uint16) []byte {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0}
	entry := make([]byte, 12)
	binary.LittleEndian.PutUint16(entry[0:], 0x0112)
	binary.LittleEndian.PutUint16(entry[2:], 3)
	binary.LittleEndian.PutUint32(entry[4:], 1)
	binary.LittleEndian.PutUint16(entry[8:], orientation)
	tiff = append(tiff, entry...)
	tiff = append(tiff, 0, 0, 0, 0)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	seg = append(seg, payload...)
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	return append(out, jpg[2:]...)
}

func TestProcessImageReencodesPNGAsJPEG(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, makeImage(400, 300)))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 400 || out.Height != 300 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output is not a JPEG: %v", err)
	}
}

func TestProcessImageResizesLargeImages(t *testing.T) {
	out, err := ProcessImage(encodePNG(t, makeImage(3200, 1600)))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
}

func TestProcessImageAppliesExifOrientationAndStripsMetadata(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, makeImage(400, 200), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	src := withExifOrientation(buf.Bytes(), 6)
	if jpegOrientation(src) != 6 {
		t.Fatalf("expected orientation 6, got %d", jpegOrientation(src))
	}
	out, err := ProcessImage(src)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 200 || out.Height != 400 {
		t.Fatalf("expected rotated 200x400, got %dx%d", out.Width, out.Height)
	}
	if bytes.Contains(out.Data, []byte("Exif")) {
		t.Fatal("EXIF metadata must be stripped")
	}
	if jpegOrientation(out.Data) != 1 {
		t.Fatal("output must not carry an orientation tag")
	}
}

func TestProcessImageRejections(t *testing.T) {
	cases := map[string][]byte{
		"unsupported_image_type":   []byte("<?php echo 'pwned'; ?>" + string(make([]byte, 600))),
		"invalid_image_dimensions": encodePNG(t, makeImage(100, 100)),
		"invalid_image":            {},
	}
	for code, data := range cases {
		if _, err := ProcessImage(data); !apperr.Is(err, code) {
			t.Errorf("%s: got %v", code, err)
		}
	}
	// GIF is valid image data but not an accepted type.
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	if _, err := ProcessImage(gif); !apperr.Is(err, "unsupported_image_type") {
		t.Errorf("gif: got %v", err)
	}
	// PNG header followed by garbage.
	broken := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{1}, 600)...)
	if _, err := ProcessImage(broken); !apperr.Is(err, "invalid_image") {
		t.Errorf("broken png: got %v", err)
	}
}

func TestApplyOrientationAllValues(t *testing.T) {
	src := makeImage(4, 2)
	for o := 1; o <= 8; o++ {
		out := applyOrientation(src, o)
		b := out.Bounds()
		if o >= 5 && (b.Dx() != 2 || b.Dy() != 4) {
			t.Errorf("orientation %d: expected swapped dims, got %v", o, b)
		}
		if o < 5 && (b.Dx() != 4 || b.Dy() != 2) {
			t.Errorf("orientation %d: expected same dims, got %v", o, b)
		}
	}
	// Orientation 6 (rotate 90 CW) moves top-left to top-right.
	out := applyOrientation(src, 6)
	if r, _, _, _ := out.At(1, 0).RGBA(); r>>8 != 255 {
		t.Fatal("expected red marker at top-right after 90° rotation")
	}
}
