package matching

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, decideLimit gin.HandlerFunc) {
	r.GET("/discover", requireUser, handler.Discover)
	r.POST("/likes", requireUser, decideLimit, handler.Decide)
	r.GET("/likes/received", requireUser, handler.LikesReceived)
	r.GET("/matches", requireUser, handler.Matches)
	r.GET("/matches/:matchId", requireUser, handler.Match)
	r.DELETE("/matches/:matchId", requireUser, handler.Unmatch)
	r.GET("/profiles/:userId", requireUser, handler.ViewProfile)
}
