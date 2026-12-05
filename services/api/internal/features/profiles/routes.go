package profiles

import "github.com/gin-gonic/gin"

// locationLimit caps position changes: frequent moves would let someone
// triangulate another member's coarse location from displayed distances.
func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, locationLimit gin.HandlerFunc) {
	g := r.Group("", requireUser)
	g.GET("/interests", h.Interests)
	g.GET("/me/profile", h.GetMine)
	g.PUT("/me/profile", h.SaveProfile)
	g.PUT("/me/preferences", h.SavePreferences)
	g.PUT("/me/location", locationLimit, h.SetLocation)
	g.DELETE("/me/location", h.ClearLocation)
	g.PUT("/me/settings", h.UpdateSettings)
	g.GET("/profiles/:userId", h.View)
}
