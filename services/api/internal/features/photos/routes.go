package photos

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, uploadLimit gin.HandlerFunc) {
	r.GET("/media/:key", h.Media)
	authed := r.Group("/me/photos", requireUser)
	authed.POST("", uploadLimit, h.Upload)
	authed.PUT("/order", h.Reorder)
	authed.PUT("/:photoId", uploadLimit, h.Replace)
	authed.DELETE("/:photoId", h.Delete)
}
