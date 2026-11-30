package chat

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	sends := ratelimit.Middleware(ratelimit.New(60, time.Minute, 20), "message", ratelimit.ByUser)

	g := r.Group("", requireUser)
	g.GET("/conversations", handler.List)
	g.GET("/conversations/:matchId", handler.Get)
	g.GET("/conversations/:matchId/messages", handler.Messages)
	g.POST("/conversations/:matchId/messages", sends, handler.Send)
	g.POST("/conversations/:matchId/read", handler.MarkRead)
	g.POST("/conversations/:matchId/clear", handler.Clear)
	g.DELETE("/matches/:matchId", handler.Unmatch)
}
