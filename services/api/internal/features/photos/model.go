package photos

import "errors"

const MaxPhotos = 6

var (
	ErrProfileRequired = errors.New("create your profile before adding photos")
	ErrTooManyPhotos   = errors.New("photo limit reached")
	ErrPhotoNotFound   = errors.New("photo not found")
	ErrInvalidOrder    = errors.New("invalid photo order")
	ErrMissingFile     = errors.New("missing photo file")
)

type Photo struct {
	ID         string `json:"id"`
	URL        string `json:"url"`
	Position   int    `json:"position"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	StorageKey string `json:"-"`
}

type NewPhoto struct {
	StorageKey string
	Mime       string
	Width      int
	Height     int
	SizeBytes  int
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}
