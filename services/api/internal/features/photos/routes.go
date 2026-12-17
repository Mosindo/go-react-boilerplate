package photos

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, uploadLimiter gin.HandlerFunc) {
	g := r.Group("/me/photos", requireUser)
	g.GET("", handler.List)
	g.POST("", uploadLimiter, handler.Upload)
	g.PUT("/order", handler.Reorder)
	g.PUT("/:photoId", uploadLimiter, handler.Replace)
	g.DELETE("/:photoId", handler.Delete)

	r.GET("/media/:key", handler.Media)
}
