package chat

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, messageLimit gin.HandlerFunc) {
	r.GET("/conversations", requireUser, handler.Conversations)
	r.GET("/conversations/:matchId/messages", requireUser, handler.Messages)
	r.POST("/conversations/:matchId/messages", requireUser, messageLimit, handler.Send)
	r.POST("/conversations/:matchId/read", requireUser, handler.MarkRead)
}
