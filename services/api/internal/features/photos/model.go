package photos

import "example.com/api/internal/features/profiles"

const MaxPhotos = 6

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6"`
}

type PhotosResponse struct {
	Photos []profiles.PhotoResponse `json:"photos"`
}
