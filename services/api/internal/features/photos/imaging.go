package photos

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	"example.com/api/internal/platform/apperr"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

const (
	MaxUploadBytes = 10 << 20 // raw upload limit
	maxEdge        = 1600     // longest side after processing
	maxSourceEdge  = 10000
	maxSourcePix   = 24_000_000 // decompression-bomb guard (a 16-bit 24 MP PNG decodes to ~190 MB)
	jpegQuality    = 85
)

var (
	ErrUnsupportedType = apperr.New(http.StatusUnsupportedMediaType, "unsupported_image", "Formats acceptés : JPEG, PNG ou WebP.")
	ErrImageTooLarge   = apperr.New(http.StatusRequestEntityTooLarge, "image_too_large", "L'image dépasse 10 Mo.")
	ErrImageInvalid    = apperr.BadRequest("invalid_image", "Image illisible ou corrompue.")
	ErrImageTooSmall   = apperr.BadRequest("image_too_small", "L'image doit mesurer au moins 200 × 200 pixels.")
)

var allowedTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// decodeSlots bounds how many images are decoded at once, so parallel uploads cannot
// exhaust the memory of the process.
var decodeSlots = make(chan struct{}, 2)

type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}

// ProcessImage validates an upload by content (never by file name or client MIME type),
// normalizes its orientation, downsizes it and re-encodes it as JPEG. Re-encoding strips
// every metadata block (EXIF GPS position included) and neutralizes polyglot files.
func ProcessImage(raw []byte) (ProcessedImage, error) {
	if len(raw) == 0 {
		return ProcessedImage{}, ErrImageInvalid
	}
	if len(raw) > MaxUploadBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if !allowedTypes[http.DetectContentType(raw)] {
		return ProcessedImage{}, ErrUnsupportedType
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrImageInvalid
	}
	if cfg.Width > maxSourceEdge || cfg.Height > maxSourceEdge || cfg.Width*cfg.Height > maxSourcePix {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if cfg.Width < 200 || cfg.Height < 200 {
		return ProcessedImage{}, ErrImageTooSmall
	}
	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots }()

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ProcessedImage{}, ErrImageInvalid
	}

	// Downscale first, then fix the orientation on the small RGBA buffer.
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > maxEdge || h > maxEdge {
		if w >= h {
			h = h * maxEdge / w
			w = maxEdge
		} else {
			w = w * maxEdge / h
			h = maxEdge
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	src = nil
	if format == "jpeg" {
		dst = applyOrientation(dst, jpegOrientation(raw))
	}
	w, h = dst.Bounds().Dx(), dst.Bounds().Dy()

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return ProcessedImage{}, err
	}
	return ProcessedImage{Data: out.Bytes(), Width: w, Height: h}, nil
}

// jpegOrientation extracts the EXIF orientation tag (1..8) from a JPEG, defaulting to 1.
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
		size := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if size < 2 || i+2+size > len(data) {
			return 1
		}
		segment := data[i+4 : i+2+size]
		if marker == 0xE1 && len(segment) > 14 && string(segment[:6]) == "Exif\x00\x00" {
			return tiffOrientation(segment[6:])
		}
		i += 2 + size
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
	offset := int(order.Uint32(tiff[4:8]))
	if offset < 8 || offset+2 > len(tiff) {
		return 1
	}
	count := int(order.Uint16(tiff[offset : offset+2]))
	for n := 0; n < count; n++ {
		entry := offset + 2 + n*12
		if entry+12 > len(tiff) {
			return 1
		}
		if order.Uint16(tiff[entry:entry+2]) == 0x0112 {
			v := int(order.Uint16(tiff[entry+8 : entry+10]))
			if v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// applyOrientation returns src transformed so that it displays upright.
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
		row := src.Pix[y*src.Stride : y*src.Stride+w*4]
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
			o := dy*dst.Stride + dx*4
			copy(dst.Pix[o:o+4], row[x*4:x*4+4])
		}
	}
	return dst
}
