package photos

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

var (
	ErrUnsupportedType = errors.New("only JPEG, PNG and WebP images are accepted")
	ErrInvalidImage    = errors.New("the file is not a valid image")
	ErrImageTooLarge   = errors.New("image dimensions are too large")
	ErrImageTooSmall   = errors.New("image is too small (minimum 200px)")
	ErrFileTooLarge    = errors.New("file is too large (max 10 MB)")
	ErrEmptyFile       = errors.New("empty file")
)

var allowedTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// ProcessedImage is a sanitized JPEG ready to be stored.
type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// Process validates an untrusted upload and re-encodes it as JPEG.
//
//   - the type is sniffed from the bytes, never trusted from the client;
//   - dimensions are checked from the header before full decoding, which
//     defeats decompression bombs;
//   - re-encoding drops every metadata block (EXIF GPS position, device
//     serials...) and any polyglot payload appended to the file;
//   - large images are downscaled to keep storage and bandwidth low.
func Process(raw []byte) (ProcessedImage, error) {
	if len(raw) == 0 {
		return ProcessedImage{}, ErrEmptyFile
	}
	if len(raw) > MaxUploadBytes {
		return ProcessedImage{}, ErrFileTooLarge
	}
	if !allowedTypes[http.DetectContentType(raw)] && !isWebP(raw) {
		return ProcessedImage{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}
	if format != "jpeg" && format != "png" && format != "webp" {
		return ProcessedImage{}, ErrUnsupportedType
	}
	if cfg.Width > MaxSourceSide || cfg.Height > MaxSourceSide || cfg.Width*cfg.Height > MaxSourcePixels {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if cfg.Width < MinSourceSide || cfg.Height < MinSourceSide {
		return ProcessedImage{}, ErrImageTooSmall
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrInvalidImage
	}

	w, h := fitWithin(src.Bounds().Dx(), src.Bounds().Dy(), MaxOutputSide)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	// Flatten transparency onto white before JPEG encoding.
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: JPEGQuality}); err != nil {
		return ProcessedImage{}, err
	}
	return ProcessedImage{Data: out.Bytes(), Width: w, Height: h}, nil
}

func isWebP(b []byte) bool {
	return len(b) >= 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WEBP"
}

// fitWithin scales (w, h) so the longest side is at most max, keeping ratio.
func fitWithin(w, h, max int) (int, int) {
	if w <= max && h <= max {
		return w, h
	}
	if w >= h {
		return max, maxInt(1, h*max/w)
	}
	return maxInt(1, w*max/h), max
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
