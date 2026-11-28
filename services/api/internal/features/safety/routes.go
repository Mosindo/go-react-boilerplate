package safety

import (
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	reports := middleware.RateLimit(middleware.NewRateLimiter(20, time.Hour), "reports", middleware.ByUser)

	r.GET("/blocks", requireUser, handler.ListBlocks)
	r.POST("/blocks", requireUser, handler.Block)
	r.DELETE("/blocks/:userId", requireUser, handler.Unblock)
	r.POST("/reports", requireUser, reports, handler.Report)
}
