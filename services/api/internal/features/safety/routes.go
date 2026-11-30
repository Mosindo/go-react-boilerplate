package safety

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	reports := ratelimit.Middleware(ratelimit.New(10, time.Hour, 5), "report", ratelimit.ByUser)

	g := r.Group("", requireUser)
	g.GET("/blocks", handler.ListBlocked)
	g.POST("/blocks", handler.Block)
	g.DELETE("/blocks/:userId", handler.Unblock)
	g.POST("/reports", reports, handler.Report)
}
