package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/interests", handler.Interests)
	g.GET("/profile", handler.GetMine)
	g.PUT("/profile", handler.UpsertMine)
	g.PUT("/profile/location", handler.SetLocation)
	g.DELETE("/profile/location", handler.ClearLocation)
	g.GET("/profiles/:userId", handler.GetPublic)
}
