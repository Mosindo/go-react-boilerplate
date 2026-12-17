package photos

import (
	"errors"
	"io"
	"net/http"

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
	h.respond(c, "photos.list", photos, err)
}

func (h *Handler) Upload(c *gin.Context) {
	file, ok := h.openUpload(c)
	if !ok {
		return
	}
	defer file.Close()
	photos, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), file)
	h.respondStatus(c, "photos.upload", http.StatusCreated, photos, err)
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	file, ok := h.openUpload(c)
	if !ok {
		return
	}
	defer file.Close()
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, file)
	h.respond(c, "photos.replace", photos, err)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	photos, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	h.respond(c, "photos.delete", photos, err)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	photos, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	h.respond(c, "photos.reorder", photos, err)
}

// Media serves a stored image when the signed URL is valid. No session is
// required so that image components can load it, but URLs are unguessable,
// expire, and are only issued to viewers allowed to see the profile.
func (h *Handler) Media(c *gin.Context) {
	rc, err := h.service.OpenMedia(c.Request.Context(), c.Param("key"), c.Query("exp"), c.Query("sig"))
	if err != nil {
		httpx.Fail(c, "photos.media", err)
		return
	}
	defer rc.Close()
	c.Header("Content-Type", StoredMimeType)
	c.Header("Cache-Control", "private, max-age=1800, immutable")
	c.Header("Content-Security-Policy", "default-src 'none'")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *Handler) openUpload(c *gin.Context) (io.ReadCloser, bool) {
	// Hard cap on the whole request body before multipart parsing.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+MultipartMemory)
	if err := c.Request.ParseMultipartForm(MultipartMemory); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Fail(c, "photos.upload", ErrImageTooLarge)
		} else {
			httpx.Fail(c, "photos.upload", ErrMissingUpload)
		}
		return nil, false
	}
	file, _, err := c.Request.FormFile(FormFieldName)
	if err != nil {
		httpx.Fail(c, "photos.upload", ErrMissingUpload)
		return nil, false
	}
	return file, true
}

func (h *Handler) respond(c *gin.Context, op string, photos []PhotoResponse, err error) {
	h.respondStatus(c, op, http.StatusOK, photos, err)
}

func (h *Handler) respondStatus(c *gin.Context, op string, status int, photos []PhotoResponse, err error) {
	if err != nil {
		httpx.Fail(c, op, err)
		return
	}
	httpx.NoStore(c)
	c.JSON(status, PhotosResponse{Photos: photos})
}
