package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	r.GET("/interests", requireUser, handler.ListInterests)
	r.GET("/profile/me", requireUser, handler.GetOwn)
	r.PUT("/profile/me", requireUser, handler.Upsert)
	r.PUT("/profile/me/preferences", requireUser, handler.UpdatePreferences)
	r.PUT("/profile/me/privacy", requireUser, handler.UpdatePrivacy)
	r.PUT("/profile/me/location", requireUser, handler.UpdateLocation)
	r.GET("/profiles/:userId", requireUser, handler.GetCard)
}
