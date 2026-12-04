package photos

import (
	"bytes"
	"encoding/binary"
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
	ErrFileTooLarge     = errors.New("file too large")
	ErrUnsupportedType  = errors.New("unsupported image type")
	ErrInvalidImage     = errors.New("invalid image")
	ErrImageTooSmall    = errors.New("image too small")
	ErrImageTooLarge    = errors.New("image dimensions too large")
	allowedContentTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}
)

const (
	maxLongSide   = 1600
	minShortSide  = 200
	maxSourceSide = 10000
	maxPixels     = 24_000_000
	jpegQuality   = 82
)

var decodeSlots = make(chan struct{}, 2)

// Processed is a sanitised JPEG ready to store.
type Processed struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessImage validates and re-encodes an uploaded image:
//   - content type is sniffed from the bytes (the client-provided type is ignored);
//   - only JPEG, PNG and WebP are accepted;
//   - dimensions are bounded before full decoding (decompression-bomb guard);
//   - EXIF orientation is applied, then the image is downscaled and re-encoded
//     as JPEG, which strips every metadata block (GPS position included).
func ProcessImage(r io.Reader, maxBytes int64) (Processed, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return Processed{}, ErrInvalidImage
	}
	if int64(len(raw)) > maxBytes {
		return Processed{}, ErrFileTooLarge
	}
	if !allowedContentTypes[http.DetectContentType(raw)] {
		return Processed{}, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return Processed{}, ErrInvalidImage
	}
	if cfg.Width > maxSourceSide || cfg.Height > maxSourceSide || cfg.Width*cfg.Height > maxPixels {
		return Processed{}, ErrImageTooLarge
	}
	if min(cfg.Width, cfg.Height) < minShortSide {
		return Processed{}, ErrImageTooSmall
	}

	// Full decodes are memory-heavy: allow only two at a time per process.
	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Processed{}, ErrInvalidImage
	}
	// Downscale first (cheap) then rotate the already-small image.
	img = downscale(img, maxLongSide)
	img = applyOrientation(img, jpegOrientation(raw))

	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Processed{}, err
	}
	b := img.Bounds()
	return Processed{Data: out.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

func downscale(src image.Image, maxSide int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		return toRGBA(src)
	}
	var nw, nh int
	if w >= h {
		nw, nh = maxSide, h*maxSide/w
	} else {
		nw, nh = w*maxSide/h, maxSide
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

func toRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// applyOrientation rotates/flips according to the EXIF orientation tag (1-8).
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

// jpegOrientation extracts the EXIF orientation tag from a JPEG, or 1.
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
		size := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if size < 2 || i+2+size > len(data) {
			return 1
		}
		segment := data[i+4 : i+2+size]
		if marker == 0xE1 && len(segment) > 14 && string(segment[:6]) == "Exif\x00\x00" {
			return exifOrientation(segment[6:])
		}
		if marker == 0xDA { // start of scan: no more metadata
			return 1
		}
		i += 2 + size
	}
	return 1
}

func exifOrientation(tiff []byte) int {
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
	ifd := int(order.Uint32(tiff[4:8]))
	if ifd+2 > len(tiff) {
		return 1
	}
	entries := int(order.Uint16(tiff[ifd : ifd+2]))
	for e := 0; e < entries; e++ {
		off := ifd + 2 + e*12
		if off+12 > len(tiff) {
			return 1
		}
		if order.Uint16(tiff[off:off+2]) == 0x0112 {
			v := int(order.Uint16(tiff[off+8 : off+10]))
			if v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}
