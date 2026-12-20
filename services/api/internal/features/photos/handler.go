package photos

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/imageproc"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	media   media.Resolver
	store   storage.Store
}

func NewHandler(service *Service, resolver media.Resolver, store storage.Store) *Handler {
	return &Handler{service: service, media: resolver, store: store}
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case httpx.HandleValidation(c, err):
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusNotFound, httpx.CodeNotFound, "Photo not found.")
	case errors.Is(err, ErrLimitReached):
		httpx.Fail(c, http.StatusConflict, httpx.CodeConflict, "You can upload up to 6 photos.")
	case errors.Is(err, ErrInvalidOrder):
		httpx.FailValidation(c, map[string]string{"photoIds": "must list every photo exactly once"})
	case errors.Is(err, imageproc.ErrUnsupportedType):
		httpx.Fail(c, http.StatusUnsupportedMediaType, httpx.CodeUnsupportedMedia, "Only JPEG and PNG photos are supported.")
	case errors.Is(err, imageproc.ErrTooLarge):
		httpx.Fail(c, http.StatusRequestEntityTooLarge, httpx.CodePayloadTooLarge, "This photo is too large (8 MB max).")
	case errors.Is(err, imageproc.ErrTooSmall):
		httpx.FailValidation(c, map[string]string{"photo": "must be at least 200x200 pixels"})
	case errors.Is(err, imageproc.ErrCorrupt):
		httpx.FailValidation(c, map[string]string{"photo": "could not be read"})
	default:
		httpx.FailInternal(c, op, err)
	}
}

// readUpload extracts the `photo` multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, bool) {
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.Fail(c, http.StatusRequestEntityTooLarge, httpx.CodePayloadTooLarge, "This photo is too large (8 MB max).")
			return nil, false
		}
		httpx.FailValidation(c, map[string]string{"photo": "required"})
		return nil, false
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, imageproc.MaxUploadBytes+1))
	if err != nil {
		httpx.FailValidation(c, map[string]string{"photo": "could not be read"})
		return nil, false
	}
	if len(raw) > imageproc.MaxUploadBytes {
		httpx.Fail(c, http.StatusRequestEntityTooLarge, httpx.CodePayloadTooLarge, "This photo is too large (8 MB max).")
		return nil, false
	}
	return raw, true
}

func (h *Handler) Add(c *gin.Context) {
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	photo, err := h.service.Add(c.Request.Context(), httpx.UserID(c), raw, h.media.For(c))
	if err != nil {
		h.fail(c, "photos.add", err)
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
	photo, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, raw, h.media.For(c))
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
	if !httpx.BindJSON(c, &req) {
		return
	}
	for i := range req.PhotoIDs {
		req.PhotoIDs[i] = strings.ToLower(strings.TrimSpace(req.PhotoIDs[i]))
	}
	list, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs, h.media.For(c))
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"photos": list})
}

// Serve streams a stored photo when the signed URL is valid.
func (h *Handler) Serve(c *gin.Context) {
	key := c.Param("key")
	if !storage.ValidKey(key) || !h.media.Signer.Verify(key, c.Query("exp"), c.Query("sig")) {
		httpx.Fail(c, http.StatusNotFound, httpx.CodeNotFound, "Not found.")
		return
	}
	f, err := h.store.Open(key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.Fail(c, http.StatusNotFound, httpx.CodeNotFound, "Not found.")
			return
		}
		httpx.FailInternal(c, "photos.serve", err)
		return
	}
	defer f.Close()
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=21600, immutable")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Header("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, f)
}
