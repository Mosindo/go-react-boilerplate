package safety

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, writeLimit gin.HandlerFunc) {
	r.GET("/blocks", requireUser, handler.ListBlocks)
	r.POST("/blocks", requireUser, writeLimit, handler.Block)
	r.DELETE("/blocks/:userId", requireUser, writeLimit, handler.Unblock)
	r.POST("/reports", requireUser, writeLimit, handler.Report)
}
