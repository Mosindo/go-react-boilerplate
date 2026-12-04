package matching

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits ratelimit.Policy) {
	// Likes are unlimited for humans; this only stops scripted mass-swiping.
	swipes := limits.Limit(120, time.Minute, ratelimit.ByUser)

	r.GET("/discovery", requireUser, handler.Discover)
	r.POST("/swipes", requireUser, swipes, handler.Swipe)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
}
