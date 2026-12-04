package photos

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits ratelimit.Policy) {
	uploads := limits.Limit(30, time.Hour, ratelimit.ByUser)

	r.GET("/me/photos", requireUser, handler.List)
	r.POST("/me/photos", requireUser, uploads, handler.Upload)
	r.PUT("/me/photos/order", requireUser, handler.Reorder)
	r.PUT("/me/photos/:photoId", requireUser, uploads, handler.Replace)
	r.DELETE("/me/photos/:photoId", requireUser, handler.Delete)

	// Public route: access is granted by the HMAC signature in the URL.
	r.GET("/media/*key", handler.Media)
}
