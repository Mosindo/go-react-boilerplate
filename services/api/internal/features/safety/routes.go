package safety

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, reportLimiter gin.HandlerFunc) {
	r.POST("/blocks", requireUser, handler.Block)
	r.GET("/blocks", requireUser, handler.ListBlocks)
	r.DELETE("/blocks/:userId", requireUser, handler.Unblock)
	r.POST("/reports", requireUser, reportLimiter, handler.Report)
}
