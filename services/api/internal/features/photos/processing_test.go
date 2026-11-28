package photos

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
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

func TestProcessReencodesAndDownscales(t *testing.T) {
	out, err := Process(encodePNG(t, 2400, 1200))
	if err != nil {
		t.Fatal(err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be a JPEG: %v", err)
	}
}

func TestProcessStripsMetadata(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 300))
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	src := buf.Bytes()
	// Inject an APP1/EXIF segment right after SOI.
	exif := append([]byte{0xFF, 0xE1, 0x00, 0x10}, []byte("Exif\x00\x00GPSDATA!")...)
	withExif := append(append([]byte{}, src[:2]...), append(exif, src[2:]...)...)

	out, err := Process(withExif)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out.Data, []byte("GPSDATA")) || bytes.Contains(out.Data, []byte("Exif")) {
		t.Fatal("metadata must be stripped")
	}
}

func TestProcessRejectsDangerousInput(t *testing.T) {
	cases := map[string][]byte{
		"html":      []byte("<html><script>alert(1)</script></html>"),
		"gif":       []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"truncated": encodePNG(t, 300, 300)[:100],
		"too small": encodePNG(t, 50, 50),
	}
	for name, data := range cases {
		if _, err := Process(data); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestProcessRejects16BitImages(t *testing.T) {
	img := image.NewRGBA64(image.Rect(0, 0, 300, 300))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if _, err := Process(buf.Bytes()); err != ErrUnsupportedType {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
}

func TestProcessRejectsDecompressionBomb(t *testing.T) {
	// A PNG header claiming 20000x20000 pixels.
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1)))
	data := buf.Bytes()
	// IHDR width/height live at bytes 16..24.
	data[16], data[17], data[18], data[19] = 0x00, 0x00, 0x4E, 0x20
	data[20], data[21], data[22], data[23] = 0x00, 0x00, 0x4E, 0x20
	// Fix the IHDR CRC (covers chunk type + data, bytes 12..29).
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	if _, err := Process(data); err != ErrImageTooLarge {
		t.Fatalf("expected ErrImageTooLarge, got %v", err)
	}
}
