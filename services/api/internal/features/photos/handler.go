package photos

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	urls    *media.URLs
}

func NewHandler(service *Service, urls *media.URLs) *Handler {
	return &Handler{service: service, urls: urls}
}

func (h *Handler) List(c *gin.Context) {
	photos, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "photos.list", err)
		return
	}
	h.respond(c, http.StatusOK, photos)
}

func (h *Handler) Upload(c *gin.Context) {
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	photos, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), raw)
	if err != nil {
		h.fail(c, "photos.upload", err)
		return
	}
	h.respond(c, http.StatusCreated, photos)
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := photoIDParam(c)
	if !ok {
		return
	}
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, raw)
	if err != nil {
		h.fail(c, "photos.replace", err)
		return
	}
	h.respond(c, http.StatusOK, photos)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := photoIDParam(c)
	if !ok {
		return
	}
	photos, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	if err != nil {
		h.fail(c, "photos.delete", err)
		return
	}
	h.respond(c, http.StatusOK, photos)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	for _, id := range req.PhotoIDs {
		if !httpx.IsUUID(id) {
			httpx.Fail(c, http.StatusBadRequest, "invalid_order", ErrInvalidOrder.Error(), nil)
			return
		}
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	h.respond(c, http.StatusOK, photos)
}

// Serve streams a photo for a valid signed URL. It is mounted without the
// bearer middleware so image components can load it directly.
func (h *Handler) Serve(c *gin.Context) {
	photoID := c.Param("photoId")
	if !httpx.IsUUID(photoID) || !h.urls.VerifyPhoto(photoID, c.Query("exp"), c.Query("sig")) {
		httpx.Fail(c, http.StatusNotFound, "photo_not_found", "photo not found", nil)
		return
	}
	rc, photo, err := h.service.Open(c.Request.Context(), photoID)
	if err != nil {
		if errors.Is(err, ErrPhotoNotFound) || errors.Is(err, storage.ErrNotFound) {
			httpx.Fail(c, http.StatusNotFound, "photo_not_found", "photo not found", nil)
			return
		}
		httpx.Internal(c, "photos.serve", err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", photo.MimeType)
	c.Header("Content-Length", strconv.Itoa(photo.SizeBytes))
	c.Header("Cache-Control", "private, max-age=3600, immutable")
	c.Header("Content-Security-Policy", "default-src 'none'")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *Handler) respond(c *gin.Context, status int, photos []Photo) {
	out := make([]PhotoResponse, 0, len(photos))
	for _, p := range photos {
		out = append(out, PhotoResponse{ID: p.ID, URL: h.urls.Photo(c, p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	c.JSON(status, PhotosResponse{Photos: out})
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrPhotoNotFound):
		httpx.Fail(c, http.StatusNotFound, "photo_not_found", "photo not found", nil)
	case errors.Is(err, ErrTooManyPhotos):
		httpx.Fail(c, http.StatusConflict, "too_many_photos", err.Error(), nil)
	case errors.Is(err, ErrInvalidOrder):
		httpx.Fail(c, http.StatusBadRequest, "invalid_order", err.Error(), nil)
	case errors.Is(err, ErrProfileRequired):
		httpx.Fail(c, http.StatusConflict, "profile_required", err.Error(), nil)
	case errors.Is(err, ErrUnsupportedType):
		httpx.Fail(c, http.StatusUnsupportedMediaType, "unsupported_type", err.Error(), nil)
	case errors.Is(err, ErrFileTooLarge):
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", err.Error(), nil)
	case errors.Is(err, ErrInvalidImage), errors.Is(err, ErrImageTooLarge), errors.Is(err, ErrImageTooSmall), errors.Is(err, ErrEmptyFile):
		httpx.Fail(c, http.StatusBadRequest, "invalid_image", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}

func photoIDParam(c *gin.Context) (string, bool) {
	id := strings.TrimSpace(c.Param("photoId"))
	if !httpx.IsUUID(id) {
		httpx.Fail(c, http.StatusNotFound, "photo_not_found", "photo not found", nil)
		return "", false
	}
	return id, true
}

// readUpload reads the "photo" multipart field with a hard byte limit.
func readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+64<<10)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", ErrFileTooLarge.Error(), nil)
			return nil, false
		}
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "a multipart field named \"photo\" is required", err)
		return nil, false
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "could not read upload", err)
		return nil, false
	}
	return raw, true
}
