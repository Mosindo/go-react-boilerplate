package photos

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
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
	h.respond(c, photos, err)
}

func (h *Handler) Upload(c *gin.Context) {
	file, ok := formFile(c)
	if !ok {
		return
	}
	defer file.Close()
	photos, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), file)
	h.respond(c, photos, err)
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	file, ok := formFile(c)
	if !ok {
		return
	}
	defer file.Close()
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, file)
	h.respond(c, photos, err)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	photos, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	h.respond(c, photos, err)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	h.respond(c, photos, err)
}

// Media serves a photo behind a signed, expiring URL. 404 is returned for any
// invalid signature so that keys cannot be probed.
func (h *Handler) Media(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")
	file, err := h.service.Open(c.Request.Context(), key, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) || errors.Is(err, storage.ErrInvalidKey) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		httpx.Internal(c, err)
		return
	}
	defer file.Close()

	modTime := time.Time{}
	if f, ok := file.(*os.File); ok {
		if info, err := f.Stat(); err == nil {
			modTime = info.ModTime()
		}
	}
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=43200, immutable")
	// Images are embedded by the web client from another origin.
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	http.ServeContent(c.Writer, c.Request, "photo.jpg", modTime, file)
}

func formFile(c *gin.Context) (io.ReadCloser, bool) {
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "La photo est trop lourde.", err)
			return nil, false
		}
		httpx.Fail(c, http.StatusBadRequest, "photo_required", "Ajoutez une photo (champ « photo »).", err)
		return nil, false
	}
	return file, true
}

func (h *Handler) respond(c *gin.Context, photos []PhotoResponse, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, PhotosResponse{Photos: photos})
	case errors.Is(err, ErrFileTooLarge):
		httpx.Fail(c, http.StatusRequestEntityTooLarge, "file_too_large", "La photo est trop lourde.", err)
	case errors.Is(err, ErrUnsupportedType):
		httpx.Fail(c, http.StatusUnsupportedMediaType, "unsupported_type", "Formats acceptés : JPEG, PNG ou WebP.", err)
	case errors.Is(err, ErrInvalidImage):
		httpx.BadRequest(c, "invalid_image", "Image illisible ou corrompue.")
	case errors.Is(err, ErrImageTooSmall):
		httpx.BadRequest(c, "image_too_small", "La photo doit faire au moins 200 × 200 pixels.")
	case errors.Is(err, ErrImageTooLarge):
		httpx.BadRequest(c, "image_too_large", "Les dimensions de la photo sont trop grandes.")
	case errors.Is(err, ErrLimitReached):
		httpx.Fail(c, http.StatusConflict, "photo_limit", "Vous pouvez ajouter 6 photos maximum.", err)
	case errors.Is(err, ErrLastPhoto):
		httpx.Fail(c, http.StatusConflict, "last_photo", "Votre profil doit garder au moins une photo.", err)
	case errors.Is(err, ErrInvalidOrder):
		httpx.BadRequest(c, "invalid_order", "Ordre des photos invalide.")
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusNotFound, "photo_not_found", "Photo introuvable.", err)
	default:
		httpx.Internal(c, err)
	}
}
