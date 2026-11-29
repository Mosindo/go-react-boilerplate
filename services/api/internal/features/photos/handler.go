package photos

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// MaxUploadBytes bounds the raw upload. Clients compress before upload, so
// this is generous while still preventing abuse.
const MaxUploadBytes = 10 << 20

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrUnsupportedImage), errors.Is(err, ErrImageTooSmall), errors.Is(err, ErrImageTooLarge):
		httpx.BadRequest(c, operation, "invalid_image", err.Error(), err)
	case errors.Is(err, ErrTooManyPhotos):
		httpx.Fail(c, operation, http.StatusConflict, "photo_limit", "you can upload up to 6 photos", err)
	case errors.Is(err, ErrLastPhoto):
		httpx.Fail(c, operation, http.StatusConflict, "last_photo", "your profile needs at least one photo; replace it instead", err)
	case errors.Is(err, ErrInvalidReorder):
		httpx.BadRequest(c, operation, "invalid_order", err.Error(), err)
	case errors.Is(err, ErrPhotoNotFound):
		httpx.Fail(c, operation, http.StatusNotFound, "not_found", "photo not found", err)
	default:
		httpx.Internal(c, operation, err)
	}
}

// readUpload extracts the "photo" multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+64<<10)
	file, header, err := c.Request.FormFile("photo")
	if err != nil {
		httpx.BadRequest(c, "photos.upload.read", "invalid_upload", "multipart field 'photo' is required (max 10 MB)", err)
		return nil, false
	}
	defer file.Close()
	if header.Size > MaxUploadBytes {
		httpx.Fail(c, "photos.upload.size", http.StatusRequestEntityTooLarge, "file_too_large", "photo must be 10 MB or less", nil)
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil || len(data) > MaxUploadBytes {
		httpx.Fail(c, "photos.upload.size", http.StatusRequestEntityTooLarge, "file_too_large", "photo must be 10 MB or less", err)
		return nil, false
	}
	return data, true
}

func (h *Handler) List(c *gin.Context) {
	views, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "photos.list", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: views})
}

func (h *Handler) Upload(c *gin.Context) {
	data, ok := readUpload(c)
	if !ok {
		return
	}
	views, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), data)
	if err != nil {
		h.fail(c, "photos.upload", err)
		return
	}
	c.JSON(http.StatusCreated, PhotosResponse{Photos: views})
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
	views, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, data)
	if err != nil {
		h.fail(c, "photos.replace", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: views})
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	views, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	if err != nil {
		h.fail(c, "photos.delete", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: views})
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if !httpx.BindJSON(c, "photos.reorder", &req) {
		return
	}
	views, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	if err != nil {
		h.fail(c, "photos.reorder", err)
		return
	}
	c.JSON(http.StatusOK, PhotosResponse{Photos: views})
}

// Serve streams a photo authorised by its signed URL. The response is always
// a JPEG we produced ourselves, served with nosniff and a private cache policy.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	f, photo, err := h.service.Open(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		if errors.Is(err, ErrPhotoNotFound) {
			httpx.Fail(c, "photos.serve", http.StatusNotFound, "not_found", "photo not found", nil)
			return
		}
		httpx.Internal(c, "photos.serve", err)
		return
	}
	defer f.Close()

	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("Content-Security-Policy", "default-src 'none'")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Header("ETag", `"`+photo.ID+"-"+strconv.FormatInt(photo.CreatedAt.UnixNano(), 36)+`"`)
	http.ServeContent(c.Writer, c.Request, "", photo.CreatedAt, f)
}
