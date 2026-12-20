// Package imageproc validates and normalises uploaded photos.
//
// Every upload is sniffed from its bytes (never trusting the filename or the
// declared content type), bounded in pixel count before full decoding (to
// defeat decompression bombs), decoded, downscaled and re-encoded as JPEG.
// Re-encoding drops all metadata, including EXIF GPS coordinates.
package imageproc

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"

	"golang.org/x/image/draw"
)

const (
	// MaxUploadBytes is the largest accepted upload.
	MaxUploadBytes = 8 << 20
	// MaxPixels bounds the decoded image size.
	MaxPixels = 40_000_000
	// MaxSide is the longest side of the stored image.
	MaxSide = 1600
	// MinSide rejects tiny images.
	MinSide     = 200
	jpegQuality = 85
)

var (
	ErrUnsupportedType = errors.New("unsupported image type")
	ErrTooLarge        = errors.New("image too large")
	ErrTooSmall        = errors.New("image too small")
	ErrCorrupt         = errors.New("image could not be decoded")
)

// Result is a normalised JPEG image.
type Result struct {
	Data   []byte
	Width  int
	Height int
}

// Process validates raw upload bytes and returns a normalised JPEG.
func Process(raw []byte) (Result, error) {
	if len(raw) > MaxUploadBytes {
		return Result{}, ErrTooLarge
	}

	contentType := http.DetectContentType(raw)
	var decodeConfig func([]byte) (image.Config, error)
	var decode func([]byte) (image.Image, error)
	switch contentType {
	case "image/jpeg":
		decodeConfig = func(b []byte) (image.Config, error) { return jpeg.DecodeConfig(bytes.NewReader(b)) }
		decode = func(b []byte) (image.Image, error) { return jpeg.Decode(bytes.NewReader(b)) }
	case "image/png":
		decodeConfig = func(b []byte) (image.Config, error) { return png.DecodeConfig(bytes.NewReader(b)) }
		decode = func(b []byte) (image.Image, error) { return png.Decode(bytes.NewReader(b)) }
	default:
		return Result{}, ErrUnsupportedType
	}

	cfg, err := decodeConfig(raw)
	if err != nil {
		return Result{}, ErrCorrupt
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > MaxPixels {
		return Result{}, ErrTooLarge
	}
	if cfg.Width < MinSide || cfg.Height < MinSide {
		return Result{}, ErrTooSmall
	}

	src, err := decode(raw)
	if err != nil {
		return Result{}, ErrCorrupt
	}

	bounds := src.Bounds()
	w, h := targetSize(bounds.Dx(), bounds.Dy())
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	// Flatten transparency onto white so PNGs with alpha look right as JPEG.
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Result{}, err
	}
	return Result{Data: out.Bytes(), Width: w, Height: h}, nil
}

func targetSize(w, h int) (int, int) {
	if w <= MaxSide && h <= MaxSide {
		return w, h
	}
	if w >= h {
		return MaxSide, max(1, h*MaxSide/w)
	}
	return max(1, w*MaxSide/h), MaxSide
}
