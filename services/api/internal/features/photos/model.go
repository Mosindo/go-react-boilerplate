package photos

const MaxPhotos = 6

type StoredPhoto struct {
	ID         string
	UserID     string
	Position   int
	StorageKey string
	Width      int
	Height     int
}

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}
