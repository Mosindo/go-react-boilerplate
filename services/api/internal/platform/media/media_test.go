package media

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
	"time"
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

func TestProcessPhotoReencodesAndResizes(t *testing.T) {
	out, err := ProcessPhoto(encodePNG(t, 2000, 1000))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if out.Width != maxOutputSide || out.Height != 720 {
		t.Fatalf("unexpected size %dx%d", out.Width, out.Height)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("output must be a JPEG: %v", err)
	}
}

func TestProcessPhotoRejectsDangerousInput(t *testing.T) {
	cases := map[string][]byte{
		"empty":    {},
		"html":     []byte("<html><script>alert(1)</script></html>"),
		"svg":      []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		"tiny":     encodePNG(t, 50, 50),
		"truncPNG": encodePNG(t, 400, 400)[:100],
	}
	for name, data := range cases {
		if _, err := ProcessPhoto(data); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
	big := make([]byte, MaxUploadBytes+1)
	if _, err := ProcessPhoto(big); err != ErrFileTooLarge {
		t.Errorf("expected ErrFileTooLarge, got %v", err)
	}
}

func TestApplyOrientationSwapsDimensions(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	out := applyOrientation(src, 6)
	if out.Bounds().Dx() != 2 || out.Bounds().Dy() != 4 {
		t.Fatalf("expected 2x4, got %v", out.Bounds())
	}
	if r, _, _, _ := out.At(1, 0).RGBA(); r>>8 != 255 {
		t.Fatalf("top-left pixel should move to top-right after 90° rotation")
	}
}

func TestReadJPEGOrientation(t *testing.T) {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	seg := append([]byte("Exif\x00\x00"), tiff...)
	size := len(seg) + 2
	data := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte(size >> 8), byte(size)}
	data = append(data, seg...)
	data = append(data, 0xFF, 0xD9)
	if got := readJPEGOrientation(data); got != 6 {
		t.Fatalf("expected orientation 6, got %d", got)
	}
	if got := readJPEGOrientation([]byte("not a jpeg")); got != 1 {
		t.Fatalf("expected default orientation, got %d", got)
	}
}

func TestSignerRoundTripAndExpiry(t *testing.T) {
	now := time.Date(2026, 5, 1, 10, 30, 0, 0, time.UTC)
	s := NewSigner([]byte("a-very-long-application-secret-value-123"), 2*time.Hour)
	s.now = func() time.Time { return now }
	id := "3f1c2a4e-1b2c-4d5e-8f90-123456789abc"
	u := s.PhotoURL(id)
	if u != s.PhotoURL(id) {
		t.Fatal("urls must be stable within the same hour")
	}
	var exp, sig string
	for _, part := range bytes.Split([]byte(u[bytes.IndexByte([]byte(u), '?')+1:]), []byte("&")) {
		kv := bytes.SplitN(part, []byte("="), 2)
		switch string(kv[0]) {
		case "exp":
			exp = string(kv[1])
		case "sig":
			sig = string(kv[1])
		}
	}
	if !s.Verify(id, exp, sig) {
		t.Fatal("signature should verify")
	}
	if s.Verify("00000000-1b2c-4d5e-8f90-123456789abc", exp, sig) {
		t.Fatal("signature must be bound to the photo id")
	}
	now = now.Add(4 * time.Hour)
	if s.Verify(id, exp, sig) {
		t.Fatal("expired signature must fail")
	}
}

func TestLocalStorageRejectsTraversal(t *testing.T) {
	st, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := st.Save(ctx, "../evil.jpg", []byte("x")); err != ErrInvalidKey {
		t.Fatalf("expected ErrInvalidKey, got %v", err)
	}
	key, _ := NewPhotoKey()
	if err := st.Save(ctx, key, []byte("data")); err != nil {
		t.Fatal(err)
	}
	obj, err := st.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	_ = obj.Body.Close()
	if err := st.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Open(ctx, key); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
