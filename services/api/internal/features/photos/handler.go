package photos

import (
	"errors"
	"io"
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Upload(c *gin.Context) {
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	photo, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), raw)
	if err != nil {
		writeError(c, "photos.upload", err)
		return
	}
	c.JSON(http.StatusCreated, photo)
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	photo, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, raw)
	if err != nil {
		writeError(c, "photos.replace", err)
		return
	}
	c.JSON(http.StatusOK, photo)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID); err != nil {
		writeError(c, "photos.delete", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "photoIds must list your photos")
		return
	}
	list, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	if err != nil {
		writeError(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, ListResponse{Photos: list})
}

// Serve streams a photo for a valid signed URL.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	f, err := h.service.Open(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrPhotoNotFound) {
			httpx.NotFound(c, "photo not found")
			return
		}
		httpx.Internal(c, "photos.serve", err)
		return
	}
	defer f.Close()
	headers := c.Writer.Header()
	headers.Set("Content-Type", "image/jpeg")
	headers.Set("Cache-Control", "private, max-age=3600")
	headers.Set("Cross-Origin-Resource-Policy", "cross-origin")
	headers.Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, f)
}

func readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+64<<10)
	file, header, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.Error(c, http.StatusRequestEntityTooLarge, "file_too_large", "photos must be 8 MB or less")
			return nil, false
		}
		httpx.BadRequest(c, "a photo file is required (multipart field \"photo\")")
		return nil, false
	}
	defer file.Close()
	if header.Size > MaxUploadBytes {
		httpx.Error(c, http.StatusRequestEntityTooLarge, "file_too_large", "photos must be 8 MB or less")
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		httpx.BadRequest(c, "could not read the uploaded file")
		return nil, false
	}
	if len(raw) > MaxUploadBytes {
		httpx.Error(c, http.StatusRequestEntityTooLarge, "file_too_large", "photos must be 8 MB or less")
		return nil, false
	}
	return raw, true
}

func writeError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrUnsupportedType):
		httpx.Error(c, http.StatusUnsupportedMediaType, "unsupported_media_type", "use a JPEG, PNG or WebP image")
	case errors.Is(err, ErrImageTooSmall):
		httpx.BadRequest(c, "photos must be at least 200×200 pixels")
	case errors.Is(err, ErrImageTooLarge):
		httpx.BadRequest(c, "image dimensions are too large")
	case errors.Is(err, ErrCorruptImage):
		httpx.BadRequest(c, "this image could not be read")
	case errors.Is(err, ErrPhotoLimit):
		httpx.Error(c, http.StatusConflict, "photo_limit", "you can add up to 6 photos")
	case errors.Is(err, ErrPhotoNotFound):
		httpx.NotFound(c, "photo not found")
	case errors.Is(err, ErrInvalidOrder):
		httpx.BadRequest(c, ErrInvalidOrder.Error())
	default:
		httpx.Internal(c, op, err)
	}
}
