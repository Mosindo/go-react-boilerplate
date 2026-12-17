package photos

import "time"

const (
	MaxPhotos       = 6
	MaxUploadBytes  = 10 << 20 // 10 MiB per image
	MinDimension    = 200
	MaxDimension    = 8000
	MaxPixels       = 40_000_000
	TargetLongEdge  = 1600
	JPEGQuality     = 82
	StoredMimeType  = "image/jpeg"
	FormFieldName   = "photo"
	MultipartMemory = 1 << 20
)

type StoredPhoto struct {
	ID         string
	UserID     string
	Position   int
	StorageKey string
	SizeBytes  int
	Width      int
	Height     int
	CreatedAt  time.Time
}

type PhotoResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Position int    `json:"position"`
}

type PhotosResponse struct {
	Photos []PhotoResponse `json:"photos"`
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}

// ProcessedImage is a sanitized JPEG ready to be stored.
type ProcessedImage struct {
	Data   []byte
	Width  int
	Height int
}
