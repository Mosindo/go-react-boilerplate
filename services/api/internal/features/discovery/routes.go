package discovery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, swipeLimit, undoLimit gin.HandlerFunc) {
	r.GET("/discover", requireUser, handler.Feed)
	r.POST("/swipes", requireUser, swipeLimit, handler.Swipe)
	r.DELETE("/swipes/:userId", requireUser, undoLimit, handler.UndoSwipe)
	r.GET("/likes", requireUser, handler.Likes)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
}
