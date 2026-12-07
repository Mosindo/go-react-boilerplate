package photos

import "time"

const (
	MaxPhotos       = 6
	MaxUploadBytes  = 10 << 20 // raw upload limit (10 MiB)
	MaxSourcePixels = 40_000_000
	MaxSourceSide   = 10_000
	MinSourceSide   = 200
	MaxOutputSide   = 1600
	JPEGQuality     = 82
)

type Photo struct {
	ID         string
	UserID     string
	StorageKey string
	MimeType   string
	SizeBytes  int
	Width      int
	Height     int
	Position   int
	CreatedAt  time.Time
}

type PhotoResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type PhotosResponse struct {
	Photos []PhotoResponse `json:"photos"`
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,max=6"`
}
