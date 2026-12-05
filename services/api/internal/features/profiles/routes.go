package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/interests", h.Interests)
	g.GET("/me/profile", h.GetMine)
	g.PUT("/me/profile", h.SaveProfile)
	g.PUT("/me/preferences", h.SavePreferences)
	g.PUT("/me/location", h.SetLocation)
	g.DELETE("/me/location", h.ClearLocation)
	g.PUT("/me/settings", h.UpdateSettings)
	g.GET("/profiles/:userId", h.View)
}
