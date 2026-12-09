package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, locationLimit gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/interests", h.Interests)
	g.GET("/profile", h.Own)
	g.PUT("/profile", h.Update)
	g.PUT("/profile/preferences", h.UpdatePreferences)
	g.PUT("/profile/location", locationLimit, h.UpdateLocation)
	g.DELETE("/profile/location", h.ClearLocation)
	g.GET("/profiles/:userId", h.Public)
}
