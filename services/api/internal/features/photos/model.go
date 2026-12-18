package photos

import "time"

const (
	MaxPhotos         = 6
	MaxUploadBytes    = 10 << 20 // raw upload limit
	MaxSourcePixels   = 24_000_000
	MinSideLength     = 200
	MaxOutputSide     = 1600
	OutputJPEGQuality = 85
)

type Photo struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Position  int       `json:"position"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	CreatedAt time.Time `json:"createdAt"`
}

type PhotosResponse struct {
	Photos []Photo `json:"photos"`
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6"`
}

type storedPhoto struct {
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

type processedImage struct {
	Data   []byte
	Width  int
	Height int
}
