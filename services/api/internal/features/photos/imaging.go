package photos

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	"example.com/api/internal/platform/apperr"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

const (
	MaxUploadBytes = 10 << 20 // 10 MiB
	maxPixels      = 40_000_000
	maxSourceDim   = 10_000
	minSourceDim   = 200
	maxOutputDim   = 1600
	jpegQuality    = 82
)

var (
	ErrUnsupportedType = apperr.New(http.StatusUnsupportedMediaType, "unsupported_image_type", "only JPEG, PNG and WebP images are accepted")
	ErrImageTooLarge   = apperr.New(http.StatusRequestEntityTooLarge, "image_too_large", "image must be 10 MB or less")
	ErrImageDimensions = apperr.Validation("invalid_image_dimensions", "image must be at least 200x200 pixels and at most 40 megapixels")
	ErrCorruptImage    = apperr.Validation("invalid_image", "the file is not a valid image")
)

var allowedTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// ProcessedImage is a sanitized JPEG ready to be stored.
type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessImage validates an untrusted upload and re-encodes it as JPEG.
// Re-encoding removes every metadata block (EXIF, GPS position, comments)
// and any payload appended to the file; the EXIF orientation is applied to
// the pixels first so photos display upright.
func ProcessImage(data []byte) (ProcessedImage, error) {
	if len(data) == 0 {
		return ProcessedImage{}, ErrCorruptImage
	}
	if len(data) > MaxUploadBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	// Content sniffing: never trust the client-provided filename or type.
	if !allowedTypes[http.DetectContentType(data)] {
		return ProcessedImage{}, ErrUnsupportedType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ProcessedImage{}, ErrCorruptImage
	}
	if cfg.Width < minSourceDim || cfg.Height < minSourceDim ||
		cfg.Width > maxSourceDim || cfg.Height > maxSourceDim ||
		cfg.Width*cfg.Height > maxPixels {
		return ProcessedImage{}, ErrImageDimensions
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ProcessedImage{}, ErrCorruptImage
	}

	img := resizeToFit(src, maxOutputDim)
	if format == "jpeg" {
		img = applyOrientation(img, jpegOrientation(data))
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return ProcessedImage{}, err
	}
	b := img.Bounds()
	return ProcessedImage{Data: out.Bytes(), Width: b.Dx(), Height: b.Dy()}, nil
}

// resizeToFit downsizes so that both sides are <= maxDim and always returns
// a fresh RGBA image (flattening any transparency onto white).
func resizeToFit(src image.Image, maxDim int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > maxDim || h > maxDim {
		if w >= h {
			h = max(1, h*maxDim/w)
			w = maxDim
		} else {
			w = max(1, w*maxDim/h)
			h = maxDim
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

// applyOrientation maps EXIF orientation values (1-8) to pixel transforms.
func applyOrientation(src *image.RGBA, orientation int) *image.RGBA {
	if orientation < 2 || orientation > 8 {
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
			case 2: // mirror horizontal
				dx, dy = w-1-x, y
			case 3: // rotate 180
				dx, dy = w-1-x, h-1-y
			case 4: // mirror vertical
				dx, dy = x, h-1-y
			case 5: // transpose
				dx, dy = y, x
			case 6: // rotate 90 CW
				dx, dy = h-1-y, x
			case 7: // transverse
				dx, dy = h-1-y, w-1-x
			case 8: // rotate 270 CW
				dx, dy = y, w-1-x
			}
			si := src.PixOffset(x+b.Min.X, y+b.Min.Y)
			di := dst.PixOffset(dx, dy)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
	return dst
}

// jpegOrientation extracts the EXIF orientation tag (0x0112) from a JPEG.
// It returns 1 (normal) when absent or malformed.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	pos := 2
	for pos+4 <= len(data) {
		if data[pos] != 0xFF {
			return 1
		}
		marker := data[pos+1]
		if marker == 0xDA || marker == 0xD9 { // start of scan / end of image
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(data[pos+2 : pos+4]))
		if segLen < 2 || pos+2+segLen > len(data) {
			return 1
		}
		segment := data[pos+4 : pos+2+segLen]
		if marker == 0xE1 && len(segment) > 14 && string(segment[:6]) == "Exif\x00\x00" {
			return tiffOrientation(segment[6:])
		}
		pos += 2 + segLen
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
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
	if ifd < 8 || ifd+2 > len(tiff) {
		return 1
	}
	entries := int(order.Uint16(tiff[ifd : ifd+2]))
	for i := 0; i < entries; i++ {
		off := ifd + 2 + i*12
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
