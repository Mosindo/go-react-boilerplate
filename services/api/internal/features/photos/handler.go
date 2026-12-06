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

func (h *Handler) List(c *gin.Context) {
	photos, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "photos.list", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
}

func (h *Handler) Upload(c *gin.Context) {
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	photo, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), raw)
	if err != nil {
		h.fail(c, "photos.upload", err)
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
		h.fail(c, "photos.replace", err)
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
		h.fail(c, "photos.delete", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
}

// Serve streams an image behind a signed, expiring URL.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	f, err := h.service.Open(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.NotFound(c, "Image introuvable.")
			return
		}
		httpx.Internal(c, "photos.serve", err)
		return
	}
	defer f.Close()

	headers := c.Writer.Header()
	headers.Set("Content-Type", "image/jpeg")
	headers.Set("Cache-Control", "private, max-age=3600, immutable")
	headers.Set("Cross-Origin-Resource-Policy", "cross-origin")
	headers.Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, f)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrUnsupportedType):
		httpx.Fail(c, http.StatusUnsupportedMediaType, "unsupported_type", "Format non pris en charge (JPEG, PNG ou WebP).", nil)
	case errors.Is(err, ErrImageTooSmall):
		httpx.BadRequest(c, "image_too_small", "Image trop petite (200 × 200 pixels minimum).")
	case errors.Is(err, ErrImageTooLarge):
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "image_too_large", "Image trop grande.", nil)
	case errors.Is(err, ErrCorruptImage):
		httpx.BadRequest(c, "corrupt_image", "Image illisible.")
	case errors.Is(err, ErrLimitReached):
		httpx.Fail(c, http.StatusConflict, "photo_limit", "Vous avez atteint la limite de 6 photos.", nil)
	case errors.Is(err, ErrProfileNeeded):
		httpx.Fail(c, http.StatusConflict, "profile_required", "Créez d'abord votre profil.", nil)
	case errors.Is(err, ErrInvalidOrder):
		httpx.BadRequest(c, "invalid_order", "Ordre des photos invalide.")
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(c, "Photo introuvable.")
	default:
		httpx.Internal(c, op, err)
	}
}

// readUpload reads the multipart "file" field within the size limit.
func readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+64<<10)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "Fichier trop volumineux (10 Mo maximum).", nil)
			return nil, false
		}
		httpx.BadRequest(c, "file_required", "Fichier manquant (champ « file »).")
		return nil, false
	}
	if fileHeader.Size > MaxUploadBytes {
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "Fichier trop volumineux (10 Mo maximum).", nil)
		return nil, false
	}
	f, err := fileHeader.Open()
	if err != nil {
		httpx.BadRequest(c, "file_required", "Fichier illisible.")
		return nil, false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxUploadBytes+1))
	if err != nil || len(raw) > MaxUploadBytes {
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "Fichier trop volumineux (10 Mo maximum).", nil)
		return nil, false
	}
	return raw, true
}
