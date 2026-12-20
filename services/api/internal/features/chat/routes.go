package chat

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, messageLimit gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/conversations", h.List)
	g.GET("/conversations/:conversationId/messages", h.Messages)
	g.POST("/conversations/:conversationId/messages", messageLimit, h.Send)
	g.POST("/conversations/:conversationId/read", h.Read)
	g.DELETE("/conversations/:conversationId", h.Hide)
	g.DELETE("/matches/:matchId", h.Unmatch)
}
