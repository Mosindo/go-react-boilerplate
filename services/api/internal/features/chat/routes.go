package chat

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, messageLimiter gin.HandlerFunc) {
	r.GET("/matches", requireUser, handler.ListMatches)
	r.GET("/matches/:matchId", requireUser, handler.GetMatch)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
	r.GET("/matches/:matchId/messages", requireUser, handler.ListMessages)
	r.POST("/matches/:matchId/messages", requireUser, messageLimiter, handler.SendMessage)
	r.POST("/matches/:matchId/read", requireUser, handler.MarkRead)
	r.POST("/matches/:matchId/hide", requireUser, handler.Hide)
}
