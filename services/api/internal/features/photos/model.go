package photos

import "example.com/api/internal/features/profiles"

// Photo is the API representation of a photo.
type Photo = profiles.Photo

// StoredPhoto is a photo row.
type StoredPhoto = profiles.StoredPhoto

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds"`
}
