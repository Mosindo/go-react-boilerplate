package photos

import "time"

const MaxPhotosPerUser = 6

type Photo struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
	SizeBytes  int
	CreatedAt  time.Time
}

// View is the client-facing representation; URL is a signed, relative path.
type View struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type PhotosResponse struct {
	Photos []View `json:"photos"`
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,unique,dive,uuid"`
}
