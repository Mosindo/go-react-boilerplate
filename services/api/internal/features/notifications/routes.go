package notifications

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/notifications", h.List)
	g.POST("/notifications/read-all", h.MarkAllRead)
	g.POST("/notifications/:notificationId/read", h.MarkRead)
	g.GET("/me/badges", h.Badges)
}
