package photos

const MaxPhotos = 6

type ReorderRequest struct {
	PhotoIDs []string `json:"photoIds" binding:"required,min=1,max=6,dive,uuid"`
}

type storedPhoto struct {
	ID         string
	StorageKey string
	Position   int
	Width      int
	Height     int
}
