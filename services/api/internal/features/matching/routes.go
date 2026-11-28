package matching

import (
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Not a product quota (likes are unlimited): only an anti-bot ceiling far
	// above human swiping speed.
	swipes := middleware.RateLimit(middleware.NewRateLimiter(300, 10*time.Minute), "swipes", middleware.ByUser)

	r.GET("/discovery", requireUser, handler.Discover)
	r.GET("/profiles/:userId", requireUser, handler.GetProfile)
	r.POST("/swipes", requireUser, swipes, handler.Swipe)
	r.GET("/matches", requireUser, handler.ListMatches)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
}
