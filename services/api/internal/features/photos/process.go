package photos

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

var (
	ErrUnsupportedType = errors.New("unsupported image type")
	ErrImageTooSmall   = errors.New("image too small")
	ErrImageTooLarge   = errors.New("image too large")
	ErrCorruptImage    = errors.New("corrupt image")
)

var allowedTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

type processed struct {
	data   []byte
	width  int
	height int
}

// processImage sniffs the real content type (never trusting the client's
// filename or header), bounds the decoded size to stop decompression bombs,
// downsizes, and re-encodes to a fresh JPEG. Re-encoding drops every metadata
// block (EXIF GPS position, camera serial...) and neutralizes polyglot files.
func processImage(raw []byte) (processed, error) {
	if !allowedTypes[http.DetectContentType(raw)] {
		return processed{}, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return processed{}, ErrCorruptImage
	}
	if cfg.Width < MinDimension || cfg.Height < MinDimension {
		return processed{}, ErrImageTooSmall
	}
	if cfg.Width*cfg.Height > MaxSourcePixels {
		return processed{}, ErrImageTooLarge
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return processed{}, ErrCorruptImage
	}

	w, h := fitWithin(src.Bounds().Dx(), src.Bounds().Dy(), MaxOutputSide)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	// Paint white first so transparent PNG/WebP areas don't become black.
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: JPEGQuality}); err != nil {
		return processed{}, err
	}
	return processed{data: out.Bytes(), width: w, height: h}, nil
}

func fitWithin(w, h, maxSide int) (int, int) {
	if w <= maxSide && h <= maxSide {
		return w, h
	}
	if w >= h {
		return maxSide, max(1, h*maxSide/w)
	}
	return max(1, w*maxSide/h), maxSide
}
