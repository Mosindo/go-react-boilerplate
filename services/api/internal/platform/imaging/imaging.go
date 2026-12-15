// Package imaging validates and sanitizes user-uploaded photos.
//
// Every accepted upload is fully decoded and re-encoded as a fresh JPEG. This
// strips all metadata (EXIF GPS coordinates included), neutralizes polyglot
// files and caps the stored resolution.
package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"time"
)

var (
	ErrTooLarge         = errors.New("image too large")
	ErrUnsupportedType  = errors.New("unsupported image type")
	ErrInvalidImage     = errors.New("invalid image")
	ErrDimensionsTooBig = errors.New("image dimensions too large")
	ErrTooSmall         = errors.New("image too small")
	ErrBusy             = errors.New("image processing busy")
)

// decodeSlots bounds concurrent full decodes server-wide: each one can need
// a few hundred MB at the maximum resolution.
var decodeSlots = make(chan struct{}, 4)

const (
	MaxUploadBytes = 10 << 20 // 10 MiB raw upload
	MaxPixels      = 16_000_000
	MinEdge        = 200
	MaxStoredEdge  = 1600
	jpegQuality    = 85
)

type Result struct {
	Data   []byte
	Width  int
	Height int
	Mime   string
}

// Process reads at most MaxUploadBytes from r and returns a sanitized JPEG.
func Process(r io.Reader) (Result, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxUploadBytes+1))
	if err != nil {
		return Result{}, ErrInvalidImage
	}
	if len(raw) > MaxUploadBytes {
		return Result{}, ErrTooLarge
	}
	if len(raw) == 0 {
		return Result{}, ErrInvalidImage
	}

	// Trust the bytes, never the client-provided filename or Content-Type.
	var decode func(io.Reader) (image.Image, error)
	var decodeConfig func(io.Reader) (image.Config, error)
	switch http.DetectContentType(raw) {
	case "image/jpeg":
		decode, decodeConfig = jpeg.Decode, jpeg.DecodeConfig
	case "image/png":
		decode, decodeConfig = png.Decode, png.DecodeConfig
	default:
		return Result{}, ErrUnsupportedType
	}

	cfg, err := decodeConfig(bytes.NewReader(raw))
	if err != nil {
		return Result{}, ErrInvalidImage
	}
	// Reject decompression bombs before allocating pixel buffers.
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > MaxPixels {
		return Result{}, ErrDimensionsTooBig
	}
	if cfg.Width < MinEdge || cfg.Height < MinEdge {
		return Result{}, ErrTooSmall
	}
	// 16-bit images double the decode cost and are never needed for photos.
	switch cfg.ColorModel {
	case color.RGBA64Model, color.NRGBA64Model, color.Gray16Model, color.Alpha16Model:
		return Result{}, ErrUnsupportedType
	}

	select {
	case decodeSlots <- struct{}{}:
		defer func() { <-decodeSlots }()
	case <-time.After(15 * time.Second):
		return Result{}, ErrBusy
	}

	img, err := decode(bytes.NewReader(raw))
	if err != nil {
		return Result{}, ErrInvalidImage
	}

	out := flatten(img)
	out = downscale(out, MaxStoredEdge)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Result{}, err
	}
	b := out.Bounds()
	return Result{Data: buf.Bytes(), Width: b.Dx(), Height: b.Dy(), Mime: "image/jpeg"}, nil
}

// flatten draws img on an opaque white RGBA canvas (handles PNG alpha).
func flatten(img image.Image) *image.RGBA {
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst
}

// downscale reduces src so that its longest edge is at most maxEdge using
// area averaging (box filter), which gives good quality for reductions.
func downscale(src *image.RGBA, maxEdge int) *image.RGBA {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	longest := sw
	if sh > longest {
		longest = sh
	}
	if longest <= maxEdge {
		return src
	}
	dw := sw * maxEdge / longest
	dh := sh * maxEdge / longest
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy0 := y * sh / dh
		sy1 := (y + 1) * sh / dh
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < dw; x++ {
			sx0 := x * sw / dw
			sx1 := (x + 1) * sw / dw
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var r, g, bl, n uint32
			for sy := sy0; sy < sy1; sy++ {
				row := src.Pix[sy*src.Stride:]
				for sx := sx0; sx < sx1; sx++ {
					i := sx * 4
					r += uint32(row[i])
					g += uint32(row[i+1])
					bl += uint32(row[i+2])
					n++
				}
			}
			o := y*dst.Stride + x*4
			dst.Pix[o] = uint8(r / n)
			dst.Pix[o+1] = uint8(g / n)
			dst.Pix[o+2] = uint8(bl / n)
			dst.Pix[o+3] = 255
		}
	}
	return dst
}
