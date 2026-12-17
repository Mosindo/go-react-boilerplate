package chat

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, messageLimiter gin.HandlerFunc) {
	g := r.Group("/conversations", requireUser)
	g.GET("", handler.List)
	g.GET("/:conversationId", handler.Get)
	g.DELETE("/:conversationId", handler.Clear)
	g.GET("/:conversationId/messages", handler.Messages)
	g.POST("/:conversationId/messages", messageLimiter, handler.Send)
	g.POST("/:conversationId/read", handler.MarkRead)
}
