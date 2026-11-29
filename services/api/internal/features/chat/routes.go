package chat

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, sendLimit gin.HandlerFunc) {
	r.GET("/conversations/:conversationId/messages", requireUser, handler.Messages)
	r.POST("/conversations/:conversationId/messages", requireUser, sendLimit, handler.Send)
	r.POST("/conversations/:conversationId/read", requireUser, handler.MarkRead)
}
