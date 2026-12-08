package notifications

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("/notifications", requireUser)
	g.GET("", handler.List)
	g.GET("/unread-count", handler.UnreadCount)
	g.POST("/read-all", handler.MarkAllRead)
	g.POST("/:notificationId/read", handler.MarkRead)
}
