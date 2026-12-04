package safety

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits ratelimit.Policy) {
	reports := limits.Limit(10, time.Hour, ratelimit.ByUser)
	blocks := limits.Limit(60, time.Hour, ratelimit.ByUser)

	r.GET("/blocks", requireUser, handler.ListBlocks)
	r.POST("/blocks", requireUser, blocks, handler.Block)
	r.DELETE("/blocks/:userId", requireUser, handler.Unblock)
	r.POST("/reports", requireUser, reports, handler.Report)
}
