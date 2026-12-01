package photos

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	photos, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "photos.list", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
}

// readUpload reads the "photo" multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, media.MaxUploadBytes+512*1024)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "photo must be 10 MB or less", nil)
			return nil, false
		}
		httpx.BadRequest(c, "invalid_upload", "a 'photo' file field is required")
		return nil, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, media.MaxUploadBytes+1))
	if err != nil {
		httpx.BadRequest(c, "invalid_upload", "could not read upload")
		return nil, false
	}
	return data, true
}

func (h *Handler) Upload(c *gin.Context) {
	data, ok := readUpload(c)
	if !ok {
		return
	}
	photos, err := h.service.Add(c.Request.Context(), httpx.UserID(c), data)
	if err != nil {
		h.fail(c, "photos.upload", err)
		return
	}
	c.JSON(http.StatusCreated, PhotosResponse{Photos: photos})
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	data, ok := readUpload(c)
	if !ok {
		return
	}
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, data)
	if err != nil {
		h.fail(c, "photos.replace", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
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
	c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "photoIds must list your photos")
		return
	}
	ids := make([]string, len(req.PhotoIDs))
	for i, id := range req.PhotoIDs {
		ids[i] = strings.ToLower(id)
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), ids)
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
}

// Serve streams a photo behind a signed, expiring URL.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	obj, err := h.service.Open(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Fail(c, http.StatusNotFound, "not_found", "photo not found", nil)
			return
		}
		httpx.Internal(c, "photos.serve", err)
		return
	}
	defer obj.Body.Close()
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=3600, immutable")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Header("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(c.Writer, c.Request, "", obj.ModTime, obj.Body)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, media.ErrFileTooLarge):
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "photo must be 10 MB or less", nil)
	case errors.Is(err, media.ErrUnsupportedType):
		httpx.Fail(c, http.StatusUnsupportedMediaType, "unsupported_type", "only JPEG, PNG and WebP photos are accepted", nil)
	case errors.Is(err, media.ErrInvalidImage), errors.Is(err, media.ErrEmptyFile):
		httpx.BadRequest(c, "invalid_image", "this file is not a valid image")
	case errors.Is(err, media.ErrImageTooSmall):
		httpx.BadRequest(c, "image_too_small", "photo must be at least 200×200 pixels")
	case errors.Is(err, media.ErrImageDimensions):
		httpx.BadRequest(c, "image_too_large", "photo dimensions are too large")
	case errors.Is(err, ErrLimitReached):
		httpx.Fail(c, http.StatusConflict, "photo_limit", err.Error(), nil)
	case errors.Is(err, ErrProfileNeeded):
		httpx.Fail(c, http.StatusConflict, "profile_required", err.Error(), nil)
	case errors.Is(err, ErrLastPhoto):
		httpx.Fail(c, http.StatusConflict, "last_photo", err.Error(), nil)
	case errors.Is(err, ErrBadOrder):
		httpx.BadRequest(c, "invalid_order", err.Error())
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusNotFound, "not_found", "photo not found", nil)
	default:
		httpx.Internal(c, op, err)
	}
}
