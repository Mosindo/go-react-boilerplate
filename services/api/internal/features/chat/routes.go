package chat

import (
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	sends := middleware.RateLimit(middleware.NewRateLimiter(60, time.Minute), "messages", middleware.ByUser)

	r.GET("/conversations/:conversationId/messages", requireUser, handler.ListMessages)
	r.POST("/conversations/:conversationId/messages", requireUser, sends, handler.Send)
	r.POST("/conversations/:conversationId/read", requireUser, handler.MarkRead)
	r.DELETE("/conversations/:conversationId", requireUser, handler.Hide)
}
