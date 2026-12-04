package chat

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits ratelimit.Policy) {
	send := limits.Limit(60, time.Minute, ratelimit.ByUser)

	r.GET("/conversations", requireUser, handler.ListConversations)
	r.GET("/conversations/:conversationId", requireUser, handler.GetConversation)
	r.DELETE("/conversations/:conversationId", requireUser, handler.Clear)
	r.GET("/conversations/:conversationId/messages", requireUser, handler.ListMessages)
	r.POST("/conversations/:conversationId/messages", requireUser, send, handler.SendMessage)
	r.POST("/conversations/:conversationId/read", requireUser, handler.MarkRead)
}
