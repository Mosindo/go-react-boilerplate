package photos

import "time"

const (
	MaxPhotos       = 6
	MaxUploadBytes  = 10 << 20 // 10 MiB raw upload
	MaxSourcePixels = 40_000_000
	MinDimension    = 200
	MaxOutputSide   = 1440
	JPEGQuality     = 85
)

type Photo struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
	SizeBytes  int64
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
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6"`
}
