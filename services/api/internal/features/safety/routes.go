package safety

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	reports := ratelimit.Middleware(ratelimit.New(20, time.Hour), "reports", ratelimit.ByUser)

	r.GET("/blocks", requireUser, handler.ListBlocks)
	r.POST("/blocks", requireUser, handler.Block)
	r.DELETE("/blocks/:userId", requireUser, handler.Unblock)
	r.POST("/reports", requireUser, reports, handler.Report)
}
