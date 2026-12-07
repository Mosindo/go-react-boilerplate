package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	r.GET("/interests", requireUser, h.ListInterests)
	r.GET("/me/profile", requireUser, h.GetMine)
	r.PUT("/me/profile", requireUser, h.UpsertMine)
	r.GET("/me/preferences", requireUser, h.GetPreferences)
	r.PUT("/me/preferences", requireUser, h.UpdatePreferences)
	r.PUT("/me/privacy", requireUser, h.UpdatePrivacy)
	r.PUT("/me/location", requireUser, h.UpdateLocation)
	r.DELETE("/me/location", requireUser, h.ClearLocation)
	r.GET("/profiles/:userId", requireUser, h.GetCard)
}
