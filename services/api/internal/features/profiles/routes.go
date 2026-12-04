package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	r.GET("/interests", requireUser, handler.Interests)
	r.GET("/me/profile", requireUser, handler.MyProfile)
	r.PUT("/me/profile", requireUser, handler.UpsertProfile)
	r.PUT("/me/preferences", requireUser, handler.UpdatePreferences)
	r.PUT("/me/location", requireUser, handler.UpdateLocation)
	r.PUT("/me/privacy", requireUser, handler.UpdatePrivacy)
	r.GET("/profiles/:userId", requireUser, handler.PublicProfile)
}
