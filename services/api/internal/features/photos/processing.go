package photos

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"
)

const (
	MaxUploadBytes = 10 << 20 // 10 MiB raw image
	// MaxRequestBytes bounds the whole multipart request (image + envelope).
	MaxRequestBytes  = MaxUploadBytes + 64<<10
	maxSourcePixels  = 24_000_000
	maxSourceSide    = 10_000
	minSourceSide    = 200
	maxOutputSide    = 1600
	outputJPEGQualty = 82
)

var (
	ErrUnsupportedType = errors.New("only JPEG and PNG images are accepted")
	ErrImageTooLarge   = errors.New("image dimensions are too large")
	ErrImageTooSmall   = errors.New("image is too small (min 200px)")
	ErrCorruptImage    = errors.New("image could not be decoded")
)

// decodeSlots bounds how many images are decoded at once: a decoded 24 MP
// image needs ~100 MB, so concurrency must not scale with request volume.
var decodeSlots = make(chan struct{}, 2)

// Processed is a sanitised JPEG ready to store.
type Processed struct {
	Data   []byte
	Width  int
	Height int
}

// Process validates and normalises an uploaded image:
//   - the type is sniffed from the bytes (the client-declared type is ignored),
//   - dimensions are checked before full decoding (decompression bombs),
//   - the image is re-encoded as JPEG, which drops every metadata block
//     (EXIF, GPS position, camera serials) and any appended payload,
//   - oversized images are downscaled.
func Process(raw []byte) (Processed, error) {
	mime := http.DetectContentType(raw)
	if mime != "image/jpeg" && mime != "image/png" {
		return Processed{}, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return Processed{}, ErrCorruptImage
	}
	if cfg.Width > maxSourceSide || cfg.Height > maxSourceSide || cfg.Width*cfg.Height > maxSourcePixels {
		return Processed{}, ErrImageTooLarge
	}
	if cfg.Width < minSourceSide || cfg.Height < minSourceSide {
		return Processed{}, ErrImageTooSmall
	}
	switch cfg.ColorModel {
	case color.RGBA64Model, color.NRGBA64Model, color.Gray16Model:
		// 16-bit images double decode memory and are never produced by phones.
		return Processed{}, ErrUnsupportedType
	}

	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Processed{}, ErrCorruptImage
	}

	out := downscale(flatten(src), maxOutputSide)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: outputJPEGQualty}); err != nil {
		return Processed{}, err
	}
	b := out.Bounds()
	return Processed{Data: buf.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

// flatten draws the image on an opaque white RGBA canvas (PNG transparency).
func flatten(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	return dst
}

// downscale reduces the image so its longest side is <= maxSide, using a box
// filter (averages every source pixel covered by a destination pixel).
func downscale(src *image.RGBA, maxSide int) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	longest := w
	if h > longest {
		longest = h
	}
	if longest <= maxSide {
		return src
	}
	scale := float64(maxSide) / float64(longest)
	dw := int(float64(w)*scale + 0.5)
	dh := int(float64(h)*scale + 0.5)
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy0 := y * h / dh
		sy1 := (y + 1) * h / dh
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < dw; x++ {
			sx0 := x * w / dw
			sx1 := (x + 1) * w / dw
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var r, g, bl, a, n uint32
			for sy := sy0; sy < sy1; sy++ {
				off := sy*src.Stride + sx0*4
				for sx := sx0; sx < sx1; sx++ {
					r += uint32(src.Pix[off])
					g += uint32(src.Pix[off+1])
					bl += uint32(src.Pix[off+2])
					a += uint32(src.Pix[off+3])
					off += 4
					n++
				}
			}
			d := y*dst.Stride + x*4
			dst.Pix[d] = uint8(r / n)
			dst.Pix[d+1] = uint8(g / n)
			dst.Pix[d+2] = uint8(bl / n)
			dst.Pix[d+3] = uint8(a / n)
		}
	}
	return dst
}
