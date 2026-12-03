package photos

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

var errNoFile = errors.New("missing photo file")
var errTooBig = errors.New("file too large")

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var cases = []httpx.Case{
	{Err: errNoFile, Status: http.StatusBadRequest, Code: "photo_required", Message: "multipart field 'photo' is required"},
	{Err: errTooBig, Status: http.StatusRequestEntityTooLarge, Code: "photo_too_large", Message: "photo must be 10 MB or less"},
	{Err: ErrUnsupportedType, Status: http.StatusUnsupportedMediaType, Code: "unsupported_photo_type", Message: "only JPEG and PNG photos are accepted"},
	{Err: ErrImageInvalid, Status: http.StatusBadRequest, Code: "invalid_photo", Message: "the file is not a valid image"},
	{Err: ErrImageTooLarge, Status: http.StatusBadRequest, Code: "photo_dimensions_too_large", Message: "image dimensions are too large"},
	{Err: ErrTooManyPhotos, Status: http.StatusConflict, Code: "too_many_photos", Message: "you can upload up to 6 photos"},
	{Err: ErrLastPhoto, Status: http.StatusConflict, Code: "last_photo", Message: "your profile needs at least one photo; replace it instead"},
	{Err: ErrInvalidOrder, Status: http.StatusBadRequest, Code: "invalid_order", Message: "photo order must list every photo exactly once"},
	{Err: ErrDuplicateIDs, Status: http.StatusBadRequest, Code: "invalid_order", Message: "photo order must list every photo exactly once"},
	{Err: ErrProfileRequired, Status: http.StatusConflict, Code: "profile_required", Message: "create your profile first"},
	{Err: ErrNotFound, Status: http.StatusNotFound, Code: "not_found", Message: "photo not found"},
}

// readUpload reads the "photo" multipart field with a hard size limit.
func readUpload(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+1024*64)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, errTooBig
		}
		return nil, errNoFile
	}
	defer file.Close()
	var buf bytes.Buffer
	n, err := io.Copy(&buf, io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		return nil, errNoFile
	}
	if n > MaxUploadBytes {
		return nil, errTooBig
	}
	return buf.Bytes(), nil
}

func (h *Handler) respond(c *gin.Context, op string, status int, photos []profiles.Photo, err error) {
	if err != nil {
		httpx.FailWith(c, op, err, cases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(status, PhotosResponse{Photos: photos})
}

func (h *Handler) Upload(c *gin.Context) {
	raw, err := readUpload(c)
	if err != nil {
		h.respond(c, "photos.upload", 0, nil, err)
		return
	}
	photos, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), raw)
	h.respond(c, "photos.upload", http.StatusCreated, photos, err)
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	raw, err := readUpload(c)
	if err != nil {
		h.respond(c, "photos.replace", 0, nil, err)
		return
	}
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, raw)
	h.respond(c, "photos.replace", http.StatusOK, photos, err)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	photos, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	h.respond(c, "photos.delete", http.StatusOK, photos, err)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	h.respond(c, "photos.reorder", http.StatusOK, photos, err)
}

// Media serves a stored photo for a valid signed URL.
func (h *Handler) Media(c *gin.Context) {
	f, err := h.service.OpenMedia(c.Request.Context(), c.Param("key"), c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.Status(http.StatusNotFound)
			return
		}
		httpx.FailInternal(c, "photos.media", err)
		return
	}
	defer f.Close()
	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=21600, immutable")
	c.Header("Content-Security-Policy", "default-src 'none'")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, f)
}
