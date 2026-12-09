package realtime

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, connectLimit gin.HandlerFunc) {
	r.GET("/realtime", connectLimit, h.Connect)
}
