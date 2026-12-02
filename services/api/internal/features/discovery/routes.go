package discovery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, feedLimit gin.HandlerFunc) {
	r.GET("/discovery", requireUser, feedLimit, h.Feed)
}
