package photos

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"

	"example.com/api/internal/platform/httpx"
)

var (
	ErrUnsupportedType = httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_media_type", "only JPEG and PNG images are accepted")
	ErrInvalidImage    = httpx.NewError(http.StatusBadRequest, "invalid_image", "the file is not a valid image")
	ErrImageTooSmall   = httpx.NewError(http.StatusBadRequest, "image_too_small", "images must be at least 200x200 pixels")
	ErrImageTooLarge   = httpx.NewError(http.StatusRequestEntityTooLarge, "image_too_large", "image is too large (max 10 MB, 8000 px)")
)

// ProcessImage validates untrusted bytes and returns a freshly encoded JPEG.
//
//   - The real type is sniffed from the content, never trusted from the client.
//   - Dimensions are checked before decoding to defeat decompression bombs.
//   - Re-encoding drops every metadata block (EXIF GPS, camera serials, ...)
//     and neutralises polyglot files that hide another payload.
//   - Large images are downscaled so clients never download oversized files.
func ProcessImage(raw []byte) (ProcessedImage, error) {
	if len(raw) == 0 {
		return ProcessedImage{}, ErrInvalidImage
	}
	if len(raw) > MaxUploadBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}

	var decodeConfig func([]byte) (image.Config, error)
	var decode func([]byte) (image.Image, error)
	switch http.DetectContentType(raw) {
	case "image/jpeg":
		decodeConfig = func(b []byte) (image.Config, error) { return jpeg.DecodeConfig(bytes.NewReader(b)) }
		decode = func(b []byte) (image.Image, error) { return jpeg.Decode(bytes.NewReader(b)) }
	case "image/png":
		decodeConfig = func(b []byte) (image.Config, error) { return png.DecodeConfig(bytes.NewReader(b)) }
		decode = func(b []byte) (image.Image, error) { return png.Decode(bytes.NewReader(b)) }
	default:
		return ProcessedImage{}, ErrUnsupportedType
	}

	cfg, err := decodeConfig(raw)
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}
	if cfg.Width < MinDimension || cfg.Height < MinDimension {
		return ProcessedImage{}, ErrImageTooSmall
	}
	if cfg.Width > MaxDimension || cfg.Height > MaxDimension || cfg.Width*cfg.Height > MaxPixels {
		return ProcessedImage{}, ErrImageTooLarge
	}

	img, err := decode(raw)
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}
	img = downscale(img, TargetLongEdge)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, flatten(img), &jpeg.Options{Quality: JPEGQuality}); err != nil {
		return ProcessedImage{}, err
	}
	b := img.Bounds()
	return ProcessedImage{Data: out.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

// downscale reduces the image so its longest edge is at most maxEdge, using
// a box filter (average of covered source pixels) for good quality without
// external dependencies.
func downscale(src image.Image, maxEdge int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	long := w
	if h > long {
		long = h
	}
	if long <= maxEdge {
		return src
	}
	dw := w * maxEdge / long
	dh := h * maxEdge / long
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy0 := b.Min.Y + y*h/dh
		sy1 := b.Min.Y + (y+1)*h/dh
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < dw; x++ {
			sx0 := b.Min.X + x*w/dw
			sx1 := b.Min.X + (x+1)*w/dw
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var r, g, bl, a, n uint64
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					bl += uint64(cb)
					a += uint64(ca)
					n++
				}
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8((r / n) >> 8), G: uint8((g / n) >> 8), B: uint8((bl / n) >> 8), A: uint8((a / n) >> 8),
			})
		}
	}
	return dst
}

// flatten composites transparent pixels onto white (JPEG has no alpha).
func flatten(src image.Image) image.Image {
	if _, opaque := src.(interface{ Opaque() bool }); opaque && src.(interface{ Opaque() bool }).Opaque() {
		return src
	}
	b := src.Bounds()
	dst := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := src.At(x, y).RGBA()
			inv := 0xffff - a
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8((r + inv) >> 8), G: uint8((g + inv) >> 8), B: uint8((bl + inv) >> 8), A: 0xff,
			})
		}
	}
	return dst
}
