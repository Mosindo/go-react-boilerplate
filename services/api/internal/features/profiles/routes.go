package profiles

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits ratelimit.Policy) {
	// Frequent position changes are only useful to locate someone else.
	location := limits.Limit(10, time.Hour, ratelimit.ByUser)

	r.GET("/interests", requireUser, handler.Interests)
	r.GET("/me/profile", requireUser, handler.MyProfile)
	r.PUT("/me/profile", requireUser, handler.UpsertProfile)
	r.PUT("/me/preferences", requireUser, handler.UpdatePreferences)
	r.PUT("/me/location", requireUser, location, handler.UpdateLocation)
	r.PUT("/me/privacy", requireUser, handler.UpdatePrivacy)
	r.GET("/profiles/:userId", requireUser, handler.PublicProfile)
}
