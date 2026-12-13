package photos

import (
	"errors"
	"io"
	"net/http"
	"time"

	"example.com/api/internal/platform/apperr"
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
	data, err := readUpload(c)
	if err != nil {
		httpx.Fail(c, "photos.upload", err)
		return
	}
	photos, err := h.service.Upload(c.Request.Context(), httpx.UserID(c), data)
	h.respondStatus(c, "photos.upload", http.StatusCreated, photos, err)
}

func (h *Handler) Replace(c *gin.Context) {
	photoID, err := httpx.UUIDParam(c, "photoId")
	if err != nil {
		httpx.Fail(c, "photos.replace", err)
		return
	}
	data, err := readUpload(c)
	if err != nil {
		httpx.Fail(c, "photos.replace", err)
		return
	}
	photos, err := h.service.Replace(c.Request.Context(), httpx.UserID(c), photoID, data)
	h.respond(c, "photos.replace", photos, err)
}

func (h *Handler) Delete(c *gin.Context) {
	photoID, err := httpx.UUIDParam(c, "photoId")
	if err != nil {
		httpx.Fail(c, "photos.delete", err)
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

// Serve streams a photo if the URL signature is valid. No bearer token is
// needed so images work with native image components and caches; URLs are
// only produced by endpoints that already authorized the viewer.
func (h *Handler) Serve(c *gin.Context) {
	photoID, err := httpx.UUIDParam(c, "photoId")
	if err != nil || !h.service.VerifyURL(photoID, c.Query("e"), c.Query("s")) {
		c.AbortWithStatusJSON(http.StatusForbidden, httpx.ErrorBody{Error: "invalid or expired link", Code: "invalid_media_signature"})
		return
	}
	obj, err := h.service.Open(c.Request.Context(), photoID)
	if err != nil {
		httpx.Fail(c, "photos.serve", err)
		return
	}
	defer obj.Close()

	headers := c.Writer.Header()
	headers.Set("Content-Type", "image/jpeg")
	headers.Set("Cache-Control", "private, max-age=3600, immutable")
	headers.Set("Cross-Origin-Resource-Policy", "cross-origin")
	headers.Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(c.Writer, c.Request, "", time.Time{}, obj)
}

// readUpload reads the "photo" multipart field with a hard size cap.
func readUpload(c *gin.Context) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadBytes+64<<10)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, ErrImageTooLarge
		}
		return nil, apperr.Validation("missing_photo", "send the image in a multipart field named \"photo\"")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, ErrImageTooLarge
		}
		return nil, err
	}
	if len(data) > MaxUploadBytes {
		return nil, ErrImageTooLarge
	}
	return data, nil
}

func (h *Handler) respond(c *gin.Context, op string, photos []Photo, err error) {
	h.respondStatus(c, op, http.StatusOK, photos, err)
}

func (h *Handler) respondStatus(c *gin.Context, op string, status int, photos []Photo, err error) {
	if err != nil {
		httpx.Fail(c, op, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(status, PhotosResponse{Photos: photos})
}
