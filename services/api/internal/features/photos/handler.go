package photos

import (
	"errors"
	"io"
	"net/http"
	"strings"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/imaging"
	"github.com/gin-gonic/gin"
)

var errMissingFile = platformerrors.Invalid("photo_required", "send the image in the multipart field \"photo\"")

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// readUpload reads the "photo" multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, imaging.MaxUploadBytes+(1<<20))
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, ErrImageTooLarge
		}
		return nil, errMissingFile
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, imaging.MaxUploadBytes+1))
	if err != nil {
		return nil, ErrImageCorrupted
	}
	if len(data) > imaging.MaxUploadBytes {
		return nil, ErrImageTooLarge
	}
	return data, nil
}

func (h *Handler) respondList(c *gin.Context, status int, op string) {
	photos, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, op, err)
		return
	}
	c.JSON(status, PhotosResponse{Photos: photos})
}

func (h *Handler) List(c *gin.Context) {
	h.respondList(c, http.StatusOK, "photos.list")
}

func (h *Handler) Upload(c *gin.Context) {
	data, err := readUpload(c)
	if err != nil {
		httpx.Fail(c, "photos.upload", err)
		return
	}
	if err := h.service.Add(c.Request.Context(), httpx.UserID(c), data); err != nil {
		httpx.Fail(c, "photos.upload", err)
		return
	}
	h.respondList(c, http.StatusCreated, "photos.upload")
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.PathUUID(c, "photoId")
	if !ok {
		return
	}
	data, err := readUpload(c)
	if err != nil {
		httpx.Fail(c, "photos.replace", err)
		return
	}
	if err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, data); err != nil {
		httpx.Fail(c, "photos.replace", err)
		return
	}
	h.respondList(c, http.StatusOK, "photos.replace")
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.PathUUID(c, "photoId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID); err != nil {
		httpx.Fail(c, "photos.delete", err)
		return
	}
	h.respondList(c, http.StatusOK, "photos.delete")
}

func (h *Handler) Reorder(c *gin.Context) {
	var in ReorderInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	ids := make([]string, len(in.PhotoIDs))
	for i, id := range in.PhotoIDs {
		ids[i] = strings.ToLower(id)
	}
	if err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), ids); err != nil {
		httpx.Fail(c, "photos.reorder", err)
		return
	}
	h.respondList(c, http.StatusOK, "photos.reorder")
}

// Media serves a stored photo behind a signed, expiring URL.
func (h *Handler) Media(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")
	f, err := h.service.OpenMedia(key, c.Query("exp"), c.Query("sig"))
	if err != nil {
		httpx.Fail(c, "photos.media", err)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		httpx.Fail(c, "photos.media", err)
		return
	}
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=3600, immutable")
	c.Header("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(c.Writer, c.Request, "", info.ModTime(), f)
}
