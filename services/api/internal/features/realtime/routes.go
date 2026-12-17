package realtime

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	r.POST("/realtime/ticket", requireUser, handler.Ticket)
	r.GET("/realtime", handler.Connect)
}
