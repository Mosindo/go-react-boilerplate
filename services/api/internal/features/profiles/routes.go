package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/profile", h.Get)
	g.PUT("/profile", h.Upsert)
	g.PUT("/profile/location", h.SetLocation)
	g.DELETE("/profile/location", h.ClearLocation)
	g.PUT("/profile/visibility", h.SetVisibility)
	g.GET("/preferences", h.GetPreferences)
	g.PUT("/preferences", h.UpdatePreferences)
	g.GET("/interests", h.ListInterests)
}
