package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	r.GET("/interests", requireUser, handler.Interests)
	r.GET("/profile", requireUser, handler.GetMine)
	r.PUT("/profile", requireUser, handler.Upsert)
	r.PUT("/profile/location", requireUser, handler.SetLocation)
	r.DELETE("/profile/location", requireUser, handler.ClearLocation)
	r.PUT("/profile/visibility", requireUser, handler.SetVisibility)
	r.GET("/profiles/:userId", requireUser, handler.View)
}
