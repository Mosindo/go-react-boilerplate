package photos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"
)

func testImage(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	return img
}

func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, testImage(w, h)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// jpegWithOrientation encodes a JPEG and injects an EXIF APP1 segment that
// carries the given orientation tag and a fake GPS IFD pointer.
func jpegWithOrientation(t *testing.T, w, h int, orientation uint16) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, testImage(w, h), nil); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()

	tiff := new(bytes.Buffer)
	tiff.WriteString("MM")
	binary.Write(tiff, binary.BigEndian, uint16(42))
	binary.Write(tiff, binary.BigEndian, uint32(8))
	binary.Write(tiff, binary.BigEndian, uint16(2)) // two entries
	// Orientation (SHORT, count 1)
	binary.Write(tiff, binary.BigEndian, uint16(0x0112))
	binary.Write(tiff, binary.BigEndian, uint16(3))
	binary.Write(tiff, binary.BigEndian, uint32(1))
	binary.Write(tiff, binary.BigEndian, orientation)
	binary.Write(tiff, binary.BigEndian, uint16(0))
	// GPS IFD pointer (LONG) — must not survive re-encoding
	binary.Write(tiff, binary.BigEndian, uint16(0x8825))
	binary.Write(tiff, binary.BigEndian, uint16(4))
	binary.Write(tiff, binary.BigEndian, uint32(1))
	binary.Write(tiff, binary.BigEndian, uint32(0))
	binary.Write(tiff, binary.BigEndian, uint32(0))

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	segment := []byte{0xFF, 0xE1}
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)

	out := append([]byte{}, raw[:2]...)
	out = append(out, segment...)
	return append(out, raw[2:]...)
}

func TestProcessUploadAcceptsPNGAndReencodesJPEG(t *testing.T) {
	out, err := ProcessUpload(encodePNG(t, 400, 300))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 400 || out.Height != 300 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, format, err := image.DecodeConfig(bytes.NewReader(out.Data)); err != nil || format != "jpeg" {
		t.Fatalf("expected jpeg output, got %q %v", format, err)
	}
}

func TestProcessUploadResizesLargeImages(t *testing.T) {
	out, err := ProcessUpload(encodePNG(t, 3200, 1600))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 1600 || out.Height != 800 {
		t.Fatalf("expected 1600x800, got %dx%d", out.Width, out.Height)
	}
}

func TestProcessUploadAppliesOrientationAndStripsExif(t *testing.T) {
	raw := jpegWithOrientation(t, 300, 220, 6)
	if got := jpegOrientation(raw); got != 6 {
		t.Fatalf("expected orientation 6 to be parsed, got %d", got)
	}
	out, err := ProcessUpload(raw)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != 220 || out.Height != 300 {
		t.Fatalf("expected rotated 220x300, got %dx%d", out.Width, out.Height)
	}
	if bytes.Contains(out.Data, []byte("Exif")) {
		t.Fatal("EXIF metadata must be stripped")
	}
}

func TestProcessUploadRejectsDangerousInputs(t *testing.T) {
	var gifBuf bytes.Buffer
	if err := gif.Encode(&gifBuf, testImage(300, 300), nil); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		data []byte
		want error
	}{
		"empty":       {nil, ErrCorruptImage},
		"html":        {[]byte("<html><script>alert(1)</script></html>"), ErrUnsupportedType},
		"gif":         {gifBuf.Bytes(), ErrUnsupportedType},
		"tiny":        {encodePNG(t, 50, 50), ErrImageTooSmall},
		"truncated":   {encodePNG(t, 400, 400)[:100], ErrCorruptImage},
		"fake header": {append([]byte("\x89PNG\r\n\x1a\n"), []byte("not really a png")...), ErrCorruptImage},
	}
	for name, tc := range cases {
		if _, err := ProcessUpload(tc.data); !errors.Is(err, tc.want) {
			t.Errorf("%s: expected %v, got %v", name, tc.want, err)
		}
	}
}

func TestSignerURLs(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 30, 0, 0, time.UTC)
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	s.now = func() time.Time { return now }
	url := s.URL("11111111-1111-1111-1111-111111111111")
	var exp, sig string
	if _, err := fmtSscan(url, &exp, &sig); err != nil {
		t.Fatalf("parse url %q: %v", url, err)
	}
	if !s.Verify("11111111-1111-1111-1111-111111111111", exp, sig) {
		t.Fatal("expected valid signature")
	}
	if s.Verify("22222222-2222-2222-2222-222222222222", exp, sig) {
		t.Fatal("signature must be bound to the photo id")
	}
	if s.Verify("11111111-1111-1111-1111-111111111111", exp, sig[:len(sig)-1]+"A") {
		t.Fatal("tampered signature must fail")
	}
	s.now = func() time.Time { return now.Add(3 * time.Hour) }
	if s.Verify("11111111-1111-1111-1111-111111111111", exp, sig) {
		t.Fatal("expired signature must fail")
	}
}

func fmtSscan(url string, exp, sig *string) (int, error) {
	const prefix = "/media/photos/11111111-1111-1111-1111-111111111111?exp="
	if len(url) <= len(prefix) || url[:len(prefix)] != prefix {
		return 0, errors.New("unexpected prefix")
	}
	rest := url[len(prefix):]
	for i := 0; i < len(rest); i++ {
		if rest[i] == '&' {
			*exp = rest[:i]
			*sig = rest[i+len("&sig="):]
			return 2, nil
		}
	}
	return 0, errors.New("missing sig")
}
