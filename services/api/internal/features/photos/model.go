package photos

import "example.com/api/internal/features/profiles"

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}

type PhotosResponse struct {
	Photos []profiles.PhotoResponse `json:"photos"`
}

type StoredPhoto struct {
	ID         string
	StorageKey string
	Width      int
	Height     int
	Position   int
}
