package photos

import "example.com/api/internal/features/profiles"

const (
	MaxPhotos       = 6
	MaxUploadBytes  = 10 << 20 // 10 MiB request body
	MaxSourcePixels = 25_000_000
	MaxSourceSide   = 10_000
	MaxStoredSide   = 1600
	JPEGQuality     = 82
)

type PhotosResponse struct {
	Photos []profiles.Photo `json:"photos"`
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}

type storedPhoto struct {
	ID         string
	StorageKey string
	Position   int
}

type newPhoto struct {
	StorageKey string
	SizeBytes  int
	Width      int
	Height     int
}
