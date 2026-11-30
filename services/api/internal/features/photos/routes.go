package photos

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	uploads := ratelimit.Middleware(ratelimit.New(30, time.Hour, 10), "photo_upload", ratelimit.ByUser)

	g := r.Group("/photos", requireUser)
	g.GET("", handler.List)
	g.POST("", uploads, handler.Upload)
	g.PUT("/order", handler.Reorder)
	g.PUT("/:photoId", uploads, handler.Replace)
	g.DELETE("/:photoId", handler.Delete)

	r.GET("/media/photos/:file", handler.Serve)
}
