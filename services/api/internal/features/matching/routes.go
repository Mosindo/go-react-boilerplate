package matching

import "github.com/gin-gonic/gin"

// swipeLimit protects against scripted abuse only; it is far above human
// usage and is not a product restriction on likes.
func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, swipeLimit gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/discovery", h.Discover)
	g.POST("/discovery/:userId/like", swipeLimit, h.Like)
	g.POST("/discovery/:userId/pass", swipeLimit, h.Pass)
	g.DELETE("/matches/:matchId", h.Unmatch)
}
