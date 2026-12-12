package discovery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, swipeLimiter gin.HandlerFunc) {
	r.GET("/discovery", requireUser, handler.Feed)
	r.POST("/discovery/swipes", requireUser, swipeLimiter, handler.Swipe)
}
