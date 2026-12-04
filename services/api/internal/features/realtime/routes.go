package realtime

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, limits ratelimit.Policy) {
	r.GET("/realtime", limits.Limit(30, time.Minute, ratelimit.ByIP), handler.Connect)
}
