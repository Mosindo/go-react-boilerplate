package media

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
	MaxUploadBytes   = 10 << 20 // 10 MiB raw upload
	maxSourcePixels  = 40_000_000
	maxSourceSide    = 10_000
	minSourceSide    = 200
	maxOutputSide    = 1440
	outputJPEGQualty = 82
)

var (
	ErrEmptyFile        = errors.New("empty file")
	ErrFileTooLarge     = errors.New("file too large")
	ErrUnsupportedType  = errors.New("unsupported image type")
	ErrInvalidImage     = errors.New("invalid image")
	ErrImageTooSmall    = errors.New("image too small")
	ErrImageDimensions  = errors.New("image dimensions too large")
	allowedContentTypes = map[string]struct{}{
		"image/jpeg": {},
		"image/png":  {},
		"image/webp": {},
	}
)

// ProcessedImage is a sanitised JPEG ready to be stored.
type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessPhoto validates an uploaded image by sniffing its real content (the
// client-declared type is ignored), guards against decompression bombs,
// applies EXIF orientation, downsizes it and re-encodes it as JPEG. The
// re-encoding strips every metadata block (EXIF GPS position included) and
// neutralises polyglot files.
func ProcessPhoto(raw []byte) (ProcessedImage, error) {
	if len(raw) == 0 {
		return ProcessedImage{}, ErrEmptyFile
	}
	if len(raw) > MaxUploadBytes {
		return ProcessedImage{}, ErrFileTooLarge
	}
	if _, ok := allowedContentTypes[http.DetectContentType(raw)]; !ok {
		return ProcessedImage{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}
	if format != "jpeg" && format != "png" && format != "webp" {
		return ProcessedImage{}, ErrUnsupportedType
	}
	if cfg.Width > maxSourceSide || cfg.Height > maxSourceSide || cfg.Width*cfg.Height > maxSourcePixels {
		return ProcessedImage{}, ErrImageDimensions
	}
	if cfg.Width < minSourceSide || cfg.Height < minSourceSide {
		return ProcessedImage{}, ErrImageTooSmall
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}
	if format == "jpeg" {
		src = applyOrientation(src, readJPEGOrientation(raw))
	}

	dst := resizeToFit(src, maxOutputSide)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: outputJPEGQualty}); err != nil {
		return ProcessedImage{}, err
	}
	b := dst.Bounds()
	return ProcessedImage{Data: out.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

func resizeToFit(src image.Image, maxSide int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
		return dst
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
