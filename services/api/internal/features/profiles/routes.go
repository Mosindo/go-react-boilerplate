package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, locationLimit gin.HandlerFunc) {
	r.GET("/interests", h.Interests)
	authed := r.Group("", requireUser)
	authed.GET("/me", h.GetMe)
	authed.PUT("/me/profile", h.UpdateProfile)
	authed.PUT("/me/preferences", h.UpdatePreferences)
	authed.PUT("/me/location", locationLimit, h.UpdateLocation)
	authed.PUT("/me/privacy", h.UpdatePrivacy)
	authed.GET("/profiles/:userId", h.View)
}
