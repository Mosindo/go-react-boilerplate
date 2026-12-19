// Package imaging validates and normalises user uploaded photos.
//
// Every upload is fully decoded and re-encoded as JPEG. This guarantees the
// stored file really is an image, caps its dimensions, and strips all
// metadata (EXIF, including GPS coordinates) before anyone else can see it.
package imaging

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

const (
	MaxUploadBytes  = 10 << 20
	MaxSourcePixels = 40_000_000
	MaxDimension    = 1600
	MinDimension    = 200
	jpegQuality     = 82
)

var (
	ErrUnsupportedType = errors.New("unsupported image type")
	ErrTooLarge        = errors.New("image too large")
	ErrTooSmall        = errors.New("image too small")
	ErrCorrupt         = errors.New("image could not be decoded")
)

var allowedTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

type Result struct {
	Data     []byte
	MimeType string
	Width    int
	Height   int
}

// Process sniffs, validates, downsizes and re-encodes an image.
func Process(raw []byte) (Result, error) {
	if len(raw) == 0 {
		return Result{}, ErrCorrupt
	}
	if len(raw) > MaxUploadBytes {
		return Result{}, ErrTooLarge
	}
	sniffed := http.DetectContentType(raw)
	if !allowedTypes[sniffed] {
		return Result{}, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return Result{}, ErrCorrupt
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > MaxSourcePixels {
		return Result{}, ErrTooLarge
	}
	if cfg.Width < MinDimension || cfg.Height < MinDimension {
		return Result{}, ErrTooSmall
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Result{}, ErrCorrupt
	}

	dst := resize(src)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Result{}, err
	}
	bounds := dst.Bounds()
	return Result{Data: out.Bytes(), MimeType: "image/jpeg", Width: bounds.Dx(), Height: bounds.Dy()}, nil
}

func resize(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	scale := 1.0
	if w > MaxDimension || h > MaxDimension {
		if w >= h {
			scale = float64(MaxDimension) / float64(w)
		} else {
			scale = float64(MaxDimension) / float64(h)
		}
	}
	nw, nh := int(float64(w)*scale), int(float64(h)*scale)
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	if scale == 1.0 {
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
		return dst
	}
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}
