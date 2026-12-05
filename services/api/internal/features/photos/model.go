package photos

import "example.com/api/internal/features/profiles"

const MaxPhotosPerUser = 6

type PhotosResponse struct {
	Photos []profiles.Photo `json:"photos"`
}

type ReorderInput struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}

type storedPhoto struct {
	ID         string
	StorageKey string
	Width      int
	Height     int
	Position   int
}
