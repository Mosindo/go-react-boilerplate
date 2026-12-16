package matching

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Generous anti-bot limit: likes are free and unlimited for humans.
	swipes := ratelimit.Middleware(ratelimit.New(600, time.Hour), "swipes", ratelimit.ByUser)

	r.POST("/swipes", requireUser, swipes, handler.Swipe)
	r.POST("/swipes/passes/reset", requireUser, handler.ResetPasses)
	r.GET("/matches", requireUser, handler.List)
	r.GET("/matches/:matchId", requireUser, handler.Get)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
}
