package photos

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"
)

var (
	ErrUnsupportedType = errors.New("unsupported image type")
	ErrImageTooLarge   = errors.New("image dimensions too large")
	ErrImageInvalid    = errors.New("invalid image")
)

type processedImage struct {
	Data   []byte
	Width  int
	Height int
}

// processImage validates an untrusted upload and re-encodes it as JPEG.
// Re-encoding drops every metadata block (EXIF GPS position, device info)
// and neutralises polyglot files; dimension checks run before full decoding
// to prevent decompression bombs.
func processImage(raw []byte) (processedImage, error) {
	if len(raw) == 0 {
		return processedImage{}, ErrImageInvalid
	}
	switch http.DetectContentType(raw) {
	case "image/jpeg", "image/png":
	default:
		return processedImage{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") {
		return processedImage{}, ErrImageInvalid
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxSourceSide || cfg.Height > MaxSourceSide || cfg.Width*cfg.Height > MaxSourcePixels {
		return processedImage{}, ErrImageTooLarge
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return processedImage{}, ErrImageInvalid
	}
	img = downscale(img, MaxStoredSide)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, flatten(img), &jpeg.Options{Quality: JPEGQuality}); err != nil {
		return processedImage{}, err
	}
	b := img.Bounds()
	return processedImage{Data: out.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

// downscale shrinks img so its longest side is at most maxSide, using box
// sampling (average of source pixels), which is good enough for photos that
// clients have usually already resized.
func downscale(img image.Image, maxSide int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		return img
	}
	var nw, nh int
	if w >= h {
		nw, nh = maxSide, max(1, h*maxSide/w)
	} else {
		nh, nw = maxSide, max(1, w*maxSide/h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		sy0 := b.Min.Y + y*h/nh
		sy1 := max(sy0+1, b.Min.Y+(y+1)*h/nh)
		for x := 0; x < nw; x++ {
			sx0 := b.Min.X + x*w/nw
			sx1 := max(sx0+1, b.Min.X+(x+1)*w/nw)
			var r, g, bl, a, n uint64
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					bl += uint64(cb)
					a += uint64(ca)
					n++
				}
			}
			dst.Set(x, y, color.RGBA64{R: uint16(r / n), G: uint16(g / n), B: uint16(bl / n), A: uint16(a / n)})
		}
	}
	return dst
}

// flatten composites transparent images on white since JPEG has no alpha.
func flatten(img image.Image) image.Image {
	b := img.Bounds()
	switch img.(type) {
	case *image.YCbCr, *image.Gray:
		return img
	}
	dst := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			inv := 0xffff - a
			dst.Set(x, y, color.RGBA64{
				R: uint16(r + inv), G: uint16(g + inv), B: uint16(bl + inv), A: 0xffff,
			})
		}
	}
	return dst
}
