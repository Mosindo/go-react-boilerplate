package photos

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, uploadLimiter gin.HandlerFunc) {
	r.POST("/me/photos", requireUser, uploadLimiter, handler.Upload)
	r.PUT("/me/photos/order", requireUser, handler.Reorder)
	r.PUT("/me/photos/:photoId", requireUser, uploadLimiter, handler.Replace)
	r.DELETE("/me/photos/:photoId", requireUser, handler.Delete)
	r.GET("/media/photos/:photoId", handler.Serve)
}
