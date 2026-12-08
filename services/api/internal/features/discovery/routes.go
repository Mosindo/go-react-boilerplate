package discovery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, swipeLimit gin.HandlerFunc) {
	g := r.Group("/discovery", requireUser)
	g.GET("/candidates", handler.Candidates)
	g.POST("/swipes", swipeLimit, handler.Swipe)
	g.DELETE("/passes", handler.ResetPasses)
}
