package discovery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, swipeLimit gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/discover", h.Discover)
	g.POST("/swipes", swipeLimit, h.Swipe)
	g.GET("/likes", h.ReceivedLikes)
}
