package photos

import "time"

// MaxPhotos is the maximum number of photos per profile.
const MaxPhotos = 6

// Photo is the public representation of a profile photo.
type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type StoredPhoto struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
	CreatedAt  time.Time
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}

type ListResponse struct {
	Photos []Photo `json:"photos"`
}
