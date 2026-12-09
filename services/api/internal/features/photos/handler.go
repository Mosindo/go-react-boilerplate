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

// readUpload extracts the "photo" multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+64<<10)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpx.Fail(c, "photos.upload.read", ErrImageTooLarge)
			return nil, false
		}
		httpx.BadRequest(c, "missing_photo", "fichier photo manquant")
		return nil, false
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		httpx.Fail(c, "photos.upload.read", ErrCorruptImage)
		return nil, false
	}
	return raw, true
}

func (h *Handler) List(c *gin.Context) {
	list, err := h.service.List(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "photos.list", http.StatusOK, list, err)
}

func (h *Handler) Upload(c *gin.Context) {
	raw, ok := readUpload(c)
	if !ok {
		return
	}
	list, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), raw)
	h.respond(c, "photos.upload", http.StatusCreated, list, err)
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
	list, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, raw)
	h.respond(c, "photos.replace", http.StatusOK, list, err)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	list, err := h.service.Delete(c.Request.Context(), httpx.UserID(c), photoID)
	h.respond(c, "photos.delete", http.StatusOK, list, err)
}

func (h *Handler) Reorder(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, "photos.reorder.bind", err)
		return
	}
	list, err := h.service.Reorder(c.Request.Context(), httpx.UserID(c), req.PhotoIDs)
	h.respond(c, "photos.reorder", http.StatusOK, list, err)
}

// Serve streams a photo authorised by a signed URL. Responses are private
// and cannot be sniffed or rendered as anything but an image.
func (h *Handler) Serve(c *gin.Context) {
	photoID, ok := httpx.UUIDParam(c, "photoId")
	if !ok {
		return
	}
	path, err := h.service.Resolve(c.Request.Context(), photoID, c.Query("exp"), c.Query("sig"))
	if err != nil {
		httpx.Fail(c, "photos.serve", err)
		return
	}
	headers := c.Writer.Header()
	headers.Set("Content-Type", "image/jpeg")
	headers.Set("Cache-Control", "private, max-age=3600")
	headers.Set("Content-Security-Policy", "default-src 'none'")
	headers.Set("Cross-Origin-Resource-Policy", "cross-origin")
	http.ServeFile(c.Writer, c.Request, path)
}

func (h *Handler) respond(c *gin.Context, op string, status int, list any, err error) {
	if err != nil {
		httpx.Fail(c, op, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(status, gin.H{"photos": list})
}
