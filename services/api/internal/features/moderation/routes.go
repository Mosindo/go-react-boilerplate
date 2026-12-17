package moderation

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, reportLimiter gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/blocks", handler.ListBlocks)
	g.POST("/blocks", handler.Block)
	g.DELETE("/blocks/:userId", handler.Unblock)
	g.POST("/reports", reportLimiter, handler.Report)
}
