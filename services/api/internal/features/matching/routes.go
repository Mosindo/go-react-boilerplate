package matching

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, swipeLimit gin.HandlerFunc) {
	r.GET("/discovery", requireUser, h.Discover)
	r.POST("/swipes", requireUser, swipeLimit, h.Swipe)
	r.DELETE("/swipes/passes", requireUser, h.ResetPasses)
	r.GET("/matches", requireUser, h.ListMatches)
	r.GET("/matches/:matchId", requireUser, h.GetMatch)
	r.DELETE("/matches/:matchId", requireUser, h.Unmatch)
}
