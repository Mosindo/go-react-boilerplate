package profiles

import (
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Frequent location updates would make trilateration easier; there is no
	// legitimate reason to move more than a few times per hour.
	location := middleware.RateLimit(middleware.NewRateLimiter(20, time.Hour), "location", middleware.ByUser)

	r.GET("/interests", requireUser, handler.ListInterests)
	r.GET("/profile/me", requireUser, handler.GetMine)
	r.PATCH("/profile/me", requireUser, handler.UpdateMine)
	r.PUT("/profile/me/preferences", requireUser, handler.UpdatePreferences)
	r.PUT("/profile/me/location", requireUser, location, handler.UpdateLocation)
}
