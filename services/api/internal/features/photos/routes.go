package photos

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	uploads := ratelimit.Middleware(ratelimit.New(30, time.Hour), "uploads", ratelimit.ByUser)

	r.GET("/profile/me/photos", requireUser, handler.List)
	r.POST("/profile/me/photos", requireUser, uploads, handler.Upload)
	r.PUT("/profile/me/photos/order", requireUser, handler.Reorder)
	r.PUT("/profile/me/photos/:photoId", requireUser, uploads, handler.Replace)
	r.DELETE("/profile/me/photos/:photoId", requireUser, handler.Delete)
	r.GET("/media/photos/:photoId", handler.Serve)
}
