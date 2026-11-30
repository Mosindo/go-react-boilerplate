package discovery

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Anti-automation guard only: a human cannot swipe 2 profiles per second
	// for long. There is no daily like quota in the product.
	swipes := ratelimit.Middleware(ratelimit.New(120, time.Minute, 60), "swipe", ratelimit.ByUser)

	g := r.Group("", requireUser)
	g.GET("/discover", handler.Discover)
	g.POST("/swipes", swipes, handler.Swipe)
	g.DELETE("/swipes/passes", handler.ResetPasses)
	g.GET("/likes", handler.LikesReceived)
}
