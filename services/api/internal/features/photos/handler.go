package photos

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
)

var errUploadTooLarge = errors.New("photo must be 10 MB or smaller")

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "photos.list", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: items})
}

func (h *Handler) Upload(c *gin.Context) {
	raw, err := readUpload(c)
	if err != nil {
		h.fail(c, "photos.upload.read", err)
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
	photoID, ok := httpx.PathUUID(c, "photoId", "photos.replace.validate")
	if !ok {
		return
	}
	raw, err := readUpload(c)
	if err != nil {
		h.fail(c, "photos.replace.read", err)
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
	photoID, ok := httpx.PathUUID(c, "photoId", "photos.delete.validate")
	if !ok {
		return
	}
	items, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	if err != nil {
		h.fail(c, "photos.delete", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: items})
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "photos.reorder.bind", "invalid request", err)
		return
	}
	ids := make([]string, 0, len(req.PhotoIDs))
	for _, id := range req.PhotoIDs {
		id = strings.ToLower(strings.TrimSpace(id))
		if !httpx.IsUUID(id) {
			httpx.Fail(c, http.StatusBadRequest, "photos.reorder.validate", "invalid photo id", nil)
			return
		}
		ids = append(ids, id)
	}
	items, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), ids)
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: items})
}

// Serve streams a photo identified by a signed URL. It is intentionally not
// behind the bearer middleware so <Image> components can load it directly.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.PathUUID(c, "photoId", "photos.serve.validate")
	if !ok {
		return
	}
	obj, err := h.service.Open(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrPhotoNotFound) || errors.Is(err, storage.ErrNotFound) {
			httpx.Fail(c, http.StatusNotFound, "photos.serve", "photo not found", nil)
			return
		}
		httpx.Fail(c, http.StatusInternalServerError, "photos.serve", "could not load photo", err)
		return
	}
	defer obj.Reader.Close()
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("Content-Disposition", "inline")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.DataFromReader(http.StatusOK, obj.Size, "image/jpeg", obj.Reader, map[string]string{
		"Last-Modified": obj.ModTime.UTC().Format(http.TimeFormat),
		"X-Photo-Bytes": strconv.FormatInt(obj.Size, 10),
	})
}

func readUpload(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+(1<<20))
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, errUploadTooLarge
		}
		return nil, errMissingFile
	}
	if fileHeader.Size > MaxUploadBytes {
		return nil, errUploadTooLarge
	}
	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxUploadBytes {
		return nil, errUploadTooLarge
	}
	return raw, nil
}

var errMissingFile = errors.New("a photo file is required in the 'photo' field")

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, errUploadTooLarge):
		httpx.Fail(c, http.StatusRequestEntityTooLarge, operation, err.Error(), nil)
	case errors.Is(err, errMissingFile), errors.Is(err, ErrUnsupportedType), errors.Is(err, ErrImageTooSmall),
		errors.Is(err, ErrImageTooLarge), errors.Is(err, ErrCorruptImage), errors.Is(err, ErrInvalidOrder):
		httpx.Fail(c, http.StatusBadRequest, operation, err.Error(), nil)
	case errors.Is(err, ErrTooManyPhotos), errors.Is(err, ErrProfileRequired):
		httpx.Fail(c, http.StatusConflict, operation, err.Error(), nil)
	case errors.Is(err, ErrPhotoNotFound):
		httpx.Fail(c, http.StatusNotFound, operation, "photo not found", nil)
	default:
		httpx.Fail(c, http.StatusInternalServerError, operation, "could not process photo", err)
	}
}
