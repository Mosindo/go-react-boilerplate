package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/me/profile", handler.Me)
	g.PUT("/me/profile", handler.UpdateProfile)
	g.PUT("/me/location", handler.UpdateLocation)
	g.PUT("/me/preferences", handler.UpdatePreferences)
	g.PATCH("/me/privacy", handler.UpdatePrivacy)
	g.GET("/interests", handler.Interests)
	g.GET("/profiles/:userId", handler.View)
}
