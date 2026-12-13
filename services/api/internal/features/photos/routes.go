package photos

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, uploadLimit, writeLimit gin.HandlerFunc) {
	r.GET("/me/photos", requireUser, handler.List)
	r.POST("/me/photos", requireUser, uploadLimit, handler.Upload)
	r.PUT("/me/photos/order", requireUser, writeLimit, handler.Reorder)
	r.PUT("/me/photos/:photoId", requireUser, uploadLimit, handler.Replace)
	r.DELETE("/me/photos/:photoId", requireUser, writeLimit, handler.Delete)
	r.GET("/media/photos/:photoId", handler.Serve)
}
