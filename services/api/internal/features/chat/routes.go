package chat

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	sending := ratelimit.Middleware(ratelimit.New(60, time.Minute), "messages", ratelimit.ByUser)

	r.GET("/matches/:matchId/messages", requireUser, handler.List)
	r.POST("/matches/:matchId/messages", requireUser, sending, handler.Send)
	r.POST("/matches/:matchId/read", requireUser, handler.MarkRead)
}
