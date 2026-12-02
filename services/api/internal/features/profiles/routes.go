package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, locationLimit gin.HandlerFunc) {
	r.GET("/interests", requireUser, h.Interests)
	r.GET("/me/profile", requireUser, h.GetMine)
	r.PUT("/me/profile", requireUser, h.UpdateMine)
	r.PUT("/me/preferences", requireUser, locationLimit, h.UpdatePreferences)
	r.PUT("/me/location", requireUser, locationLimit, h.UpdateLocation)
	r.DELETE("/me/location", requireUser, h.ClearLocation)
	r.PATCH("/me/privacy", requireUser, h.UpdatePrivacy)
	r.GET("/profiles/:userId", requireUser, h.GetPublic)
}
