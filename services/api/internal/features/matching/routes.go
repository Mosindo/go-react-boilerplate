package matching

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, swipeLimit gin.HandlerFunc) {
	r.GET("/discovery", requireUser, handler.Deck)
	r.POST("/discovery/:userId/like", requireUser, swipeLimit, handler.Like)
	r.POST("/discovery/:userId/pass", requireUser, swipeLimit, handler.Pass)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
}
