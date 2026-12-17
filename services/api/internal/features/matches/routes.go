package matches

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, swipeLimiter gin.HandlerFunc) {
	r.POST("/swipes", requireUser, swipeLimiter, handler.Swipe)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
}
