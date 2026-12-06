package photos

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, uploadLimit gin.HandlerFunc) {
	r.GET("/photos", requireUser, handler.List)
	r.POST("/photos", requireUser, uploadLimit, handler.Upload)
	r.PUT("/photos/order", requireUser, handler.Reorder)
	r.PUT("/photos/:photoId", requireUser, uploadLimit, handler.Replace)
	r.DELETE("/photos/:photoId", requireUser, handler.Delete)
	// Signed URL: no bearer token so native and web image loaders can fetch it.
	r.GET("/media/photos/:photoId", handler.Serve)
}
