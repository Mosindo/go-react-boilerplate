package photos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"math"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

var (
	ErrUnsupportedImage = errors.New("unsupported image type (use JPEG, PNG or WebP)")
	ErrImageTooSmall    = errors.New("image is too small (minimum 300x300)")
	ErrImageTooLarge    = errors.New("image dimensions are too large")
)

const (
	minImageSide   = 300
	maxImageSide   = 12000
	maxImagePixels = 40_000_000
	outputLongSide = 1440
	outputQuality  = 85
)

var allowedFormats = map[string]struct{}{"jpeg": {}, "png": {}, "webp": {}}

// ProcessedImage is a sanitized JPEG ready to store.
type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessImage validates and re-encodes an uploaded photo. Re-encoding is a
// security measure: it drops every metadata block (EXIF GPS coordinates,
// camera serials...) and neutralises polyglot files that embed scripts.
// Dimensions are checked from the header before the full decode to defeat
// decompression bombs.
func ProcessImage(raw []byte) (ProcessedImage, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrUnsupportedImage
	}
	if _, ok := allowedFormats[format]; !ok {
		return ProcessedImage{}, ErrUnsupportedImage
	}
	if cfg.Width > maxImageSide || cfg.Height > maxImageSide || cfg.Width*cfg.Height > maxImagePixels {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if cfg.Width < minImageSide || cfg.Height < minImageSide {
		return ProcessedImage{}, ErrImageTooSmall
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrUnsupportedImage
	}

	orientation := 1
	if format == "jpeg" {
		orientation = jpegOrientation(raw)
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	scale := 1.0
	if long := math.Max(float64(w), float64(h)); long > outputLongSide {
		scale = outputLongSide / long
	}
	tw, th := max(1, int(math.Round(float64(w)*scale))), max(1, int(math.Round(float64(h)*scale)))

	resized := image.NewRGBA(image.Rect(0, 0, tw, th))
	// White background so transparent PNG areas do not turn black in JPEG.
	draw.Draw(resized, resized.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(resized, resized.Bounds(), src, b, draw.Over, nil)

	oriented := applyOrientation(resized, orientation)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, oriented, &jpeg.Options{Quality: outputQuality}); err != nil {
		return ProcessedImage{}, err
	}
	ob := oriented.Bounds()
	return ProcessedImage{Data: out.Bytes(), Width: ob.Dx(), Height: ob.Dy()}, nil
}

// jpegOrientation reads the EXIF Orientation tag (0x0112) if present.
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
		if marker == 0xDA || marker == 0xD9 { // start of scan / end of image
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if segLen < 2 || i+2+segLen > len(data) {
			return 1
		}
		seg := data[i+4 : i+2+segLen]
		if marker == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + segLen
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
	if ifd+2 > len(tiff) {
		return 1
	}
	count := int(order.Uint16(tiff[ifd : ifd+2]))
	for e := 0; e < count; e++ {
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

// applyOrientation maps pixels so the stored image is always upright.
func applyOrientation(src *image.RGBA, orientation int) *image.RGBA {
	if orientation <= 1 || orientation > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if orientation >= 5 {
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
			dst.SetRGBA(dx, dy, src.RGBAAt(x, y))
		}
	}
	return dst
}
