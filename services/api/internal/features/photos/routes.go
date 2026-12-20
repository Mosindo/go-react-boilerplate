package photos

import (
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/imageproc"
	"github.com/gin-gonic/gin"
)

// uploadBodyLimit leaves room for multipart framing around the image.
const uploadBodyLimit = imageproc.MaxUploadBytes + 512*1024

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, uploadLimit gin.HandlerFunc) {
	g := r.Group("/profile/photos", requireUser)
	g.POST("", uploadLimit, httpx.LimitBody(uploadBodyLimit), h.Add)
	g.PUT("/order", h.Reorder)
	g.PUT("/:photoId", uploadLimit, httpx.LimitBody(uploadBodyLimit), h.Replace)
	g.DELETE("/:photoId", h.Delete)

	r.GET("/media/:key", h.Serve)
}
