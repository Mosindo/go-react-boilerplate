package photos

import (
	"errors"
	"io"
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/logger"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var photoErrors = httpx.ErrorMapping{
	ErrProfileRequired:          {Status: http.StatusConflict, Code: "profile_required", Message: "create your profile before adding photos"},
	ErrTooManyPhotos:            {Status: http.StatusConflict, Code: "photo_limit", Message: "you can add up to 6 photos"},
	ErrPhotoNotFound:            {Status: http.StatusNotFound, Code: "photo_not_found", Message: "photo not found"},
	ErrInvalidOrder:             {Status: http.StatusBadRequest, Code: "invalid_order", Message: "the order must list each of your photos once"},
	ErrMissingFile:              {Status: http.StatusBadRequest, Code: "missing_file", Message: "send the image in a multipart field named \"photo\""},
	imaging.ErrTooLarge:         {Status: http.StatusRequestEntityTooLarge, Code: "file_too_large", Message: "photos must be 10 MB or less"},
	imaging.ErrUnsupportedType:  {Status: http.StatusUnsupportedMediaType, Code: "unsupported_type", Message: "only JPEG and PNG photos are accepted"},
	imaging.ErrInvalidImage:     {Status: http.StatusBadRequest, Code: "invalid_image", Message: "this file is not a valid image"},
	imaging.ErrDimensionsTooBig: {Status: http.StatusBadRequest, Code: "image_too_big", Message: "image dimensions are too large"},
	imaging.ErrBusy:             {Status: http.StatusServiceUnavailable, Code: "busy", Message: "server busy, please retry"},
	imaging.ErrTooSmall:         {Status: http.StatusBadRequest, Code: "image_too_small", Message: "photos must be at least 200×200 pixels"},
}

// photoPart streams the "photo" field of a multipart body without buffering
// the whole request in memory or on disk.
func photoPart(c *gin.Context) (io.Reader, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, imaging.MaxUploadBytes+(1<<20))
	reader, err := c.Request.MultipartReader()
	if err != nil {
		return nil, ErrMissingFile
	}
	for {
		part, err := reader.NextPart()
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				return nil, imaging.ErrTooLarge
			}
			return nil, ErrMissingFile
		}
		if part.FormName() == "photo" {
			return part, nil
		}
	}
}

func (h *Handler) respond(c *gin.Context, op string, status int, items []Photo, err error) {
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			err = imaging.ErrTooLarge
		}
		httpx.HandleError(c, op, err, photoErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(status, gin.H{"photos": items})
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "photos.list", http.StatusOK, items, err)
}

func (h *Handler) Upload(c *gin.Context) {
	part, err := photoPart(c)
	if err != nil {
		h.respond(c, "photos.upload.read", 0, nil, err)
		return
	}
	items, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), part)
	h.respond(c, "photos.upload", http.StatusCreated, items, err)
	if err == nil {
		logger.LogHandlerEvent(c, "photos.upload.success", http.StatusCreated, nil)
	}
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	part, err := photoPart(c)
	if err != nil {
		h.respond(c, "photos.replace.read", 0, nil, err)
		return
	}
	items, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, part)
	h.respond(c, "photos.replace", http.StatusOK, items, err)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	items, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	h.respond(c, "photos.delete", http.StatusOK, items, err)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "photos.reorder.bind", err)
		return
	}
	items, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	h.respond(c, "photos.reorder", http.StatusOK, items, err)
}

// Media serves a photo behind a signed URL.
func (h *Handler) Media(c *gin.Context) {
	key := c.Param("prefix") + "/" + c.Param("file")
	f, valid, err := h.service.Open(c.Request.Context(), key, c.Query("exp"), c.Query("sig"))
	if !valid {
		httpx.Fail(c, http.StatusForbidden, "forbidden", "invalid or expired link")
		return
	}
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.Fail(c, http.StatusNotFound, "not_found", "not found")
			return
		}
		httpx.HandleError(c, "media.open", err, nil)
		return
	}
	defer f.Close()
	headers := c.Writer.Header()
	headers.Set("Content-Type", "image/jpeg")
	headers.Set("Cache-Control", "private, max-age=3600, immutable")
	// Images may be embedded by the web client served from another origin.
	headers.Set("Cross-Origin-Resource-Policy", "cross-origin")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, f)
}
