package profiles

import "github.com/gin-gonic/gin"

// locationLimit is deliberately strict: frequent position changes would let
// someone trilaterate another member from approximate distances.
func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, writeLimit, locationLimit gin.HandlerFunc) {
	r.GET("/interests", requireUser, h.Interests)
	r.GET("/me/profile", requireUser, h.GetMine)
	r.PUT("/me/profile", requireUser, writeLimit, h.UpsertMine)
	r.PUT("/me/preferences", requireUser, writeLimit, h.UpdatePreferences)
	r.PUT("/me/privacy", requireUser, writeLimit, h.UpdatePrivacy)
	r.PUT("/me/location", requireUser, locationLimit, h.UpdateLocation)
	r.DELETE("/me/location", requireUser, h.ClearLocation)
	r.GET("/profiles/:userId", requireUser, h.GetCard)
}
