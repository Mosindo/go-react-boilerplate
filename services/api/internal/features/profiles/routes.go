package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/interests", h.Interests)
	g.GET("/profile/me", h.Me)
	g.PATCH("/profile/me", h.Update)
	g.PUT("/profile/me/location", h.SetLocation)
	g.DELETE("/profile/me/location", h.ClearLocation)
	g.PUT("/profile/me/preferences", h.UpdatePreferences)
	g.PUT("/profile/me/settings", h.UpdateSettings)
	g.GET("/profiles/:userId", h.Public)
}
