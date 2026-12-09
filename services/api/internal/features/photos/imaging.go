package photos

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	apperr "example.com/api/internal/platform/errors"
)

const (
	MaxUploadBytes = 10 << 20
	minDimension   = 200
	maxDimension   = 8000
	maxPixels      = 12_000_000
	targetMaxSide  = 1600
	jpegQuality    = 85
)

var (
	ErrUnsupportedType = apperr.Unsupported("unsupported_image", "format non pris en charge (JPEG ou PNG uniquement)")
	ErrImageTooLarge   = apperr.TooLarge("image_too_large", "image trop volumineuse (10 Mo maximum)")
	ErrImageDimensions = apperr.BadRequest("invalid_dimensions", "dimensions d'image invalides (200 px minimum)")
	ErrCorruptImage    = apperr.BadRequest("corrupt_image", "image illisible")
)

// decodeSlots bounds concurrent full-image decodes so parallel uploads cannot
// exhaust memory (worst case ~12 Mpx x 8 bytes per decode).
var decodeSlots = make(chan struct{}, 2)

type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessUpload validates an uploaded image and re-encodes it as a JPEG of
// at most 1600 px on its longest side. Re-encoding drops every metadata
// block (EXIF, GPS position, camera serials) and neutralises polyglot files.
func ProcessUpload(raw []byte) (ProcessedImage, error) {
	if len(raw) == 0 {
		return ProcessedImage{}, ErrCorruptImage
	}
	if len(raw) > MaxUploadBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	switch http.DetectContentType(raw) {
	case "image/jpeg", "image/png":
	default:
		return ProcessedImage{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") {
		return ProcessedImage{}, ErrCorruptImage
	}
	if cfg.Width < minDimension || cfg.Height < minDimension ||
		cfg.Width > maxDimension || cfg.Height > maxDimension ||
		cfg.Width*cfg.Height > maxPixels {
		return ProcessedImage{}, ErrImageDimensions
	}

	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrCorruptImage
	}
	out := flattenAndResize(img, targetMaxSide)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return ProcessedImage{}, err
	}
	b := out.Bounds()
	return ProcessedImage{Data: buf.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

// flattenAndResize composites transparency onto white and downsamples with
// a box filter when the image exceeds maxSide.
func flattenAndResize(src image.Image, maxSide int) *image.RGBA {
	sb := src.Bounds()
	flat := image.NewRGBA(image.Rect(0, 0, sb.Dx(), sb.Dy()))
	draw.Draw(flat, flat.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), src, sb.Min, draw.Over)

	w, h := sb.Dx(), sb.Dy()
	if w <= maxSide && h <= maxSide {
		return flat
	}
	var dw, dh int
	if w >= h {
		dw, dh = maxSide, max(1, h*maxSide/w)
	} else {
		dh, dw = maxSide, max(1, w*maxSide/h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		y0, y1 := y*h/dh, max((y+1)*h/dh, y*h/dh+1)
		for x := 0; x < dw; x++ {
			x0, x1 := x*w/dw, max((x+1)*w/dw, x*w/dw+1)
			var r, g, b, n uint64
			for sy := y0; sy < y1; sy++ {
				off := sy*flat.Stride + x0*4
				for sx := x0; sx < x1; sx++ {
					r += uint64(flat.Pix[off])
					g += uint64(flat.Pix[off+1])
					b += uint64(flat.Pix[off+2])
					off += 4
					n++
				}
			}
			o := y*dst.Stride + x*4
			dst.Pix[o] = uint8(r / n)
			dst.Pix[o+1] = uint8(g / n)
			dst.Pix[o+2] = uint8(b / n)
			dst.Pix[o+3] = 255
		}
	}
	return dst
}
