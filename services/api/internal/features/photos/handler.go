package photos

import (
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service        *Service
	maxUploadBytes int64
}

func NewHandler(service *Service, maxUploadBytes int64) *Handler {
	return &Handler{service: service, maxUploadBytes: maxUploadBytes}
}

func (h *Handler) List(c *gin.Context) {
	photos, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "photos.list", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"photos": photos})
}

func (h *Handler) Upload(c *gin.Context) {
	raw, ok := h.readUpload(c)
	if !ok {
		return
	}
	photos, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), raw)
	if err != nil {
		h.fail(c, "photos.upload", err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"photos": photos})
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	raw, ok := h.readUpload(c)
	if !ok {
		return
	}
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, raw)
	if err != nil {
		h.fail(c, "photos.replace", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"photos": photos})
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	photos, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	if err != nil {
		h.fail(c, "photos.delete", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"photos": photos})
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "photoIds must list your photos")
		return
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"photos": photos})
}

// Serve streams a photo for a valid signed URL. No bearer token is needed so
// native image components and caches work; the signature is the capability.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	path, err := h.service.Resolve(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrPhotoNotFound) {
			httpx.Fail(c, http.StatusNotFound, "not_found", "photo not found", nil)
			return
		}
		httpx.Internal(c, "photos.serve", err)
		return
	}
	c.Header("Content-Type", media.OutputMimeType)
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.File(path)
}

func (h *Handler) readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUploadBytes+64<<10)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "photo is too large", nil)
			return nil, false
		}
		httpx.BadRequest(c, "multipart field \"photo\" is required")
		return nil, false
	}
	defer file.Close()
	raw, err := media.ReadLimited(file, h.maxUploadBytes)
	if err != nil {
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "photo is too large", nil)
		return nil, false
	}
	return raw, true
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrPhotoNotFound):
		httpx.Fail(c, http.StatusNotFound, "not_found", "photo not found", nil)
	case errors.Is(err, ErrTooManyPhotos):
		httpx.Fail(c, http.StatusConflict, "too_many_photos", err.Error(), nil)
	case errors.Is(err, ErrLastPhoto):
		httpx.Fail(c, http.StatusConflict, "last_photo", err.Error(), nil)
	case errors.Is(err, ErrInvalidOrder):
		httpx.Fail(c, http.StatusBadRequest, "invalid_order", err.Error(), nil)
	case errors.Is(err, media.ErrUnsupportedType):
		httpx.Fail(c, http.StatusUnsupportedMediaType, "unsupported_type", "only JPEG, PNG or WebP photos are accepted", nil)
	case errors.Is(err, media.ErrInvalidImage):
		httpx.Fail(c, http.StatusBadRequest, "invalid_image", "the file is not a valid image", nil)
	case errors.Is(err, media.ErrImageTooSmall):
		httpx.Fail(c, http.StatusBadRequest, "image_too_small", "photos must be at least 200x200 pixels", nil)
	case errors.Is(err, media.ErrImageTooLarge):
		httpx.Fail(c, http.StatusBadRequest, "image_too_large", "photo dimensions are too large", nil)
	default:
		httpx.Internal(c, operation, err)
	}
}
