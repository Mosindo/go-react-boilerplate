package chat

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, messageLimit gin.HandlerFunc) {
	g := r.Group("/matches", requireUser)
	g.GET("", handler.ListMatches)
	g.GET("/:matchId", handler.GetMatch)
	g.DELETE("/:matchId", handler.Unmatch)
	g.GET("/:matchId/messages", handler.ListMessages)
	g.POST("/:matchId/messages", messageLimit, handler.Send)
	g.POST("/:matchId/read", handler.MarkRead)
}
