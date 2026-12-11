package photos

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/http"

	// Registered decoders: only these formats are accepted.
	_ "image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"example.com/api/internal/platform/httpx"
)

const (
	MaxUploadBytes  = 10 << 20 // 10 MiB raw upload
	maxSourcePixels = 24_000_000
	maxSourceSide   = 10_000
	minSourceSide   = 200
	maxOutputSide   = 1600
	jpegQuality     = 85
	sniffLength     = 512
)

var (
	ErrUnsupportedType = httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_type", "only JPEG, PNG and WebP images are accepted")
	ErrInvalidImage    = httpx.BadRequest("invalid_image", "the file is not a valid image")
	ErrImageTooSmall   = httpx.BadRequest("image_too_small", "images must be at least 200x200 pixels")
	ErrImageTooLarge   = httpx.NewError(http.StatusRequestEntityTooLarge, "image_too_large", "images must be smaller than 10 MB and 24 megapixels")
)

var decodeSlots = make(chan struct{}, 2)

var allowedContentTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// ProcessedImage is a normalized JPEG ready for storage.
type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessImage validates an upload by sniffing its bytes (never trusting the declared type or
// file name), guards against decompression bombs, downsizes it and re-encodes it as JPEG.
// Re-encoding strips every metadata block (EXIF GPS coordinates included) and any payload
// appended to the image.
func ProcessImage(data []byte) (ProcessedImage, error) {
	if len(data) == 0 {
		return ProcessedImage{}, ErrInvalidImage
	}
	if len(data) > MaxUploadBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	sniff := data
	if len(sniff) > sniffLength {
		sniff = sniff[:sniffLength]
	}
	if !allowedContentTypes[http.DetectContentType(sniff)] {
		return ProcessedImage{}, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}
	if cfg.Width > maxSourceSide || cfg.Height > maxSourceSide || cfg.Width*cfg.Height > maxSourcePixels {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if cfg.Width < minSourceSide || cfg.Height < minSourceSide {
		return ProcessedImage{}, ErrImageTooSmall
	}

	// Decoding is memory hungry: bound how many images are decoded at once.
	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}

	width, height := fitWithin(src.Bounds().Dx(), src.Bounds().Dy(), maxOutputSide)
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return ProcessedImage{}, err
	}
	return ProcessedImage{Data: buf.Bytes(), Width: width, Height: height}, nil
}

func fitWithin(width, height, maxSide int) (int, int) {
	if width <= maxSide && height <= maxSide {
		return width, height
	}
	if width >= height {
		return maxSide, max(1, height*maxSide/width)
	}
	return max(1, width*maxSide/height), maxSide
}
