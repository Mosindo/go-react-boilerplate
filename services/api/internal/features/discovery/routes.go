package discovery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, swipeLimit gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/discovery", h.Feed)
	g.GET("/profiles/:userId", h.Profile)
	g.GET("/likes/received", h.LikesReceived)
	g.POST("/swipes", swipeLimit, h.Swipe)
}
