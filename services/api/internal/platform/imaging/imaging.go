// Package imaging validates and normalises uploaded photos. Every upload is
// fully decoded and re-encoded as JPEG, which strips all metadata (including
// EXIF GPS coordinates), neutralises polyglot files and bounds the size.
package imaging

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

const (
	MaxUploadBytes = 10 << 20 // 10 MiB raw upload
	MaxSourcePixel = 24_000_000
	MinSourceSide  = 200
	MaxOutputSide  = 1440
	jpegQuality    = 82
)

var (
	ErrUnsupportedType = errors.New("unsupported image type")
	ErrTooLarge        = errors.New("image too large")
	ErrTooSmall        = errors.New("image too small")
	ErrCorrupted       = errors.New("image could not be decoded")
)

var allowedTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

// slots bounds concurrent decodes: each one can use ~100 MB for a maximal image.
var slots = make(chan struct{}, 3)

type Result struct {
	Data   []byte
	Width  int
	Height int
}

// Process sniffs the real content type (never trusting the client), checks
// dimensions before decoding to defeat decompression bombs, fixes EXIF
// orientation, downsizes and re-encodes to JPEG.
func Process(data []byte) (Result, error) {
	if len(data) == 0 {
		return Result{}, ErrCorrupted
	}
	if len(data) > MaxUploadBytes {
		return Result{}, ErrTooLarge
	}
	if _, ok := allowedTypes[http.DetectContentType(data)]; !ok {
		return Result{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Result{}, ErrCorrupted
	}
	if format != "jpeg" && format != "png" && format != "webp" {
		return Result{}, ErrUnsupportedType
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > MaxSourcePixel {
		return Result{}, ErrTooLarge
	}
	if cfg.Width < MinSourceSide || cfg.Height < MinSourceSide {
		return Result{}, ErrTooSmall
	}

	slots <- struct{}{}
	defer func() { <-slots }()

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Result{}, ErrCorrupted
	}
	// Downscale first, then rotate the small image: rotating a full-size
	// image pixel by pixel would cost hundreds of MB and seconds of CPU.
	img = fit(img, MaxOutputSide)
	if format == "jpeg" {
		img = applyOrientation(img, jpegOrientation(data))
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Result{}, err
	}
	b := img.Bounds()
	return Result{Data: out.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

func fit(src image.Image, maxSide int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		return toRGBA(src)
	}
	if w >= h {
		h = h * maxSide / w
		w = maxSide
	} else {
		w = w * maxSide / h
		h = maxSide
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

func toRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// jpegOrientation extracts the EXIF orientation tag (1-8) from a JPEG, or 1.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		if marker == 0xDA || marker == 0xD9 { // start of scan / end of image
			return 1
		}
		size := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if size < 2 || i+2+size > len(data) {
			return 1
		}
		segment := data[i+4 : i+2+size]
		if marker == 0xE1 && len(segment) > 14 && string(segment[:6]) == "Exif\x00\x00" {
			return tiffOrientation(segment[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	offset := int(order.Uint32(tiff[4:8]))
	if offset < 8 || offset+2 > len(tiff) {
		return 1
	}
	count := int(order.Uint16(tiff[offset : offset+2]))
	for n := 0; n < count; n++ {
		entry := offset + 2 + n*12
		if entry+12 > len(tiff) {
			return 1
		}
		if order.Uint16(tiff[entry:entry+2]) == 0x0112 {
			value := int(order.Uint16(tiff[entry+8 : entry+10]))
			if value >= 1 && value <= 8 {
				return value
			}
			return 1
		}
	}
	return 1
}

// applyOrientation rotates/flips the image so pixels match EXIF orientation.
func applyOrientation(src image.Image, orientation int) image.Image {
	if orientation <= 1 || orientation > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	swap := orientation >= 5
	dw, dh := w, h
	if swap {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch orientation {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
