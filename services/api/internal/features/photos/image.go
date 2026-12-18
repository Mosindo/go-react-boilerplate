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
	ErrImageTooSmall   = errors.New("image must be at least 200x200 pixels")
	ErrImageTooLarge   = errors.New("image dimensions are too large")
	ErrCorruptImage    = errors.New("image could not be decoded")
)

var allowedSniffedTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// processImage validates an untrusted upload and re-encodes it as a fresh
// JPEG. Re-encoding strips every metadata block (EXIF GPS position, camera
// serials…) and neutralizes polyglot files; the declared content type and file
// name sent by the client are never trusted.
func processImage(raw []byte) (processedImage, error) {
	if !allowedSniffedTypes[http.DetectContentType(raw)] {
		return processedImage{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return processedImage{}, ErrCorruptImage
	}
	if format != "jpeg" && format != "png" && format != "webp" {
		return processedImage{}, ErrUnsupportedType
	}
	if cfg.Width < MinSideLength || cfg.Height < MinSideLength {
		return processedImage{}, ErrImageTooSmall
	}
	// Reject decompression bombs before allocating the pixel buffer.
	if cfg.Width*cfg.Height > MaxSourcePixels || cfg.Width > 8000 || cfg.Height > 8000 {
		return processedImage{}, ErrImageTooLarge
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return processedImage{}, ErrCorruptImage
	}

	dstW, dstH := fitWithin(src.Bounds().Dx(), src.Bounds().Dy(), MaxOutputSide)
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	// Flatten transparency on white, then scale.
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: OutputJPEGQuality}); err != nil {
		return processedImage{}, err
	}
	return processedImage{Data: out.Bytes(), Width: dstW, Height: dstH}, nil
}

func fitWithin(w, h, maxSide int) (int, int) {
	if w <= maxSide && h <= maxSide {
		return w, h
	}
	if w >= h {
		return maxSide, max(1, h*maxSide/w)
	}
	return max(1, w*maxSide/h), maxSide
}
