package media

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"io"
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

var (
	ErrUnsupportedType = errors.New("unsupported image type")
	ErrInvalidImage    = errors.New("invalid image")
	ErrImageTooSmall   = errors.New("image too small")
	ErrImageTooLarge   = errors.New("image dimensions too large")
)

const (
	minDimension    = 200
	maxDimension    = 8000
	maxPixels       = 40_000_000
	targetLongSide  = 1440
	jpegQuality     = 82
	OutputMimeType  = "image/jpeg"
	OutputExtension = ".jpg"
)

var allowedMimeTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// Processed is a sanitised, re-encoded image ready to be stored.
type Processed struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessUpload validates an untrusted upload by content (never by filename or
// client-declared type), guards against decompression bombs, downsizes it and
// re-encodes it as JPEG. Re-encoding strips every metadata block (EXIF GPS,
// device information) and neutralises polyglot files.
func ProcessUpload(raw []byte) (Processed, error) {
	sniffed := http.DetectContentType(raw)
	if !allowedMimeTypes[sniffed] {
		return Processed{}, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return Processed{}, ErrInvalidImage
	}
	if cfg.Width < minDimension || cfg.Height < minDimension {
		return Processed{}, ErrImageTooSmall
	}
	if cfg.Width > maxDimension || cfg.Height > maxDimension || cfg.Width*cfg.Height > maxPixels {
		return Processed{}, ErrImageTooLarge
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Processed{}, ErrInvalidImage
	}

	dst := resize(src)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Processed{}, err
	}
	bounds := dst.Bounds()
	return Processed{Data: buf.Bytes(), Width: bounds.Dx(), Height: bounds.Dy()}, nil
}

func resize(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	long := w
	if h > long {
		long = h
	}

	if long <= targetLongSide {
		// Still redraw onto an opaque RGBA canvas so transparency is flattened
		// on white instead of black once encoded as JPEG.
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
		return dst
	}

	scale := float64(targetLongSide) / float64(long)
	nw, nh := int(float64(w)*scale+0.5), int(float64(h)*scale+0.5)
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	return dst
}

// ReadLimited reads at most limit bytes and fails if the stream is larger.
func ReadLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrFileTooLarge
	}
	return data, nil
}

var ErrFileTooLarge = errors.New("file too large")
