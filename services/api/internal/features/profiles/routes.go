package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, writeLimit, locationLimit gin.HandlerFunc) {
	r.GET("/interests", handler.Interests)
	r.GET("/me/profile", requireUser, handler.GetOwn)
	r.PUT("/me/profile", requireUser, writeLimit, handler.Upsert)
	r.PUT("/me/preferences", requireUser, writeLimit, handler.UpdatePreferences)
	r.PUT("/me/location", requireUser, locationLimit, handler.UpdateLocation)
	r.DELETE("/me/location", requireUser, writeLimit, handler.ClearLocation)
	r.PUT("/me/interests", requireUser, writeLimit, handler.ReplaceInterests)
	r.PUT("/me/settings", requireUser, writeLimit, handler.UpdateSettings)
	r.GET("/profiles/:userId", requireUser, handler.GetPublic)
}
