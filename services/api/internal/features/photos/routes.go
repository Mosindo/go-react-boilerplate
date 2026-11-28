package photos

import (
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	uploads := middleware.RateLimit(middleware.NewRateLimiter(30, time.Hour), "uploads", middleware.ByUser)

	r.GET("/media/:key", handler.Media)
	r.GET("/profile/me/photos", requireUser, handler.List)
	r.POST("/profile/me/photos", requireUser, uploads, handler.Upload)
	r.PUT("/profile/me/photos/order", requireUser, handler.Reorder)
	r.PUT("/profile/me/photos/:photoId", requireUser, uploads, handler.Replace)
	r.DELETE("/profile/me/photos/:photoId", requireUser, handler.Delete)
}
