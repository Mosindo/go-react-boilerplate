package photos

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/imaging"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var errPayloadTooLarge = errors.New("payload too large")
var errMissingFile = errors.New("missing photo file")

var errorMap = []httpx.Mapped{
	{Err: ErrPhotoNotFound, Status: http.StatusNotFound, Code: "photo_not_found", Message: ErrPhotoNotFound.Error()},
	{Err: ErrTooManyPhotos, Status: http.StatusConflict, Code: "too_many_photos", Message: ErrTooManyPhotos.Error()},
	{Err: ErrLastPhoto, Status: http.StatusConflict, Code: "last_photo", Message: ErrLastPhoto.Error()},
	{Err: ErrInvalidOrder, Status: http.StatusBadRequest, Code: "invalid_order", Message: ErrInvalidOrder.Error()},
	{Err: imaging.ErrUnsupportedType, Status: http.StatusUnsupportedMediaType, Code: "unsupported_image", Message: "only JPEG, PNG and WebP images are accepted"},
	{Err: imaging.ErrTooLarge, Status: http.StatusRequestEntityTooLarge, Code: "image_too_large", Message: "image is too large (max 10 MB, 40 MP)"},
	{Err: imaging.ErrTooSmall, Status: http.StatusBadRequest, Code: "image_too_small", Message: "image must be at least 200x200 pixels"},
	{Err: imaging.ErrCorrupt, Status: http.StatusBadRequest, Code: "image_corrupt", Message: "image could not be read"},
	{Err: errPayloadTooLarge, Status: http.StatusRequestEntityTooLarge, Code: "image_too_large", Message: "image is too large (max 10 MB)"},
	{Err: errMissingFile, Status: http.StatusBadRequest, Code: "missing_file", Message: "send the image in the multipart field \"photo\""},
}

// readUpload extracts the "photo" multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, imaging.MaxUploadBytes+64*1024)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, errPayloadTooLarge
		}
		return nil, errMissingFile
	}
	defer file.Close()
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, io.LimitReader(file, imaging.MaxUploadBytes+1)); err != nil {
		return nil, errPayloadTooLarge
	}
	if buf.Len() > imaging.MaxUploadBytes {
		return nil, errPayloadTooLarge
	}
	return buf.Bytes(), nil
}

func (h *Handler) respond(c *gin.Context, op string, status int, photos []PhotoResponse, err error) {
	if err != nil {
		httpx.Fail(c, op, err, errorMap...)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(status, PhotosResponse{Photos: photos})
}

func (h *Handler) List(c *gin.Context) {
	photos, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "photos.list", http.StatusOK, photos, err)
}

func (h *Handler) Upload(c *gin.Context) {
	raw, err := readUpload(c)
	if err != nil {
		httpx.Fail(c, "photos.upload", err, errorMap...)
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
		httpx.Fail(c, "photos.replace", err, errorMap...)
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
	for _, id := range req.PhotoIDs {
		if !httpx.IsUUID(id) {
			httpx.BadRequest(c, "invalid_order", ErrInvalidOrder.Error())
			return
		}
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	h.respond(c, "photos.reorder", http.StatusOK, photos, err)
}

// Media serves a photo behind a valid signed URL.
func (h *Handler) Media(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	photo, file, err := h.service.OpenMedia(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		httpx.Fail(c, "photos.media", err, errorMap...)
		return
	}
	defer file.Close()
	c.Header("Content-Type", photo.MimeType)
	c.Header("Cache-Control", "private, max-age=3600, immutable")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(c.Writer, c.Request, "", photo.CreatedAt, file)
}
