package photos

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, uploadLimit gin.HandlerFunc) {
	me := r.Group("/me/photos", requireUser)
	me.GET("", handler.List)
	me.POST("", uploadLimit, handler.Upload)
	me.PUT("/order", handler.Reorder)
	me.PUT("/:photoId", uploadLimit, handler.Replace)
	me.DELETE("/:photoId", handler.Delete)

	r.GET("/media/photos/:photoId", handler.Serve)
}
