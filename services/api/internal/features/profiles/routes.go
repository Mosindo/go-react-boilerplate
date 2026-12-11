package profiles

import "github.com/gin-gonic/gin"

// locationLimit throttles location changes so distances cannot be used to trilaterate members.
func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, locationLimit gin.HandlerFunc) {
	r.GET("/interests", requireUser, handler.ListInterests)
	r.GET("/me/profile", requireUser, handler.GetMine)
	r.PUT("/me/profile", requireUser, handler.UpsertMine)
	r.PUT("/me/preferences", requireUser, handler.UpdatePreferences)
	r.PUT("/me/location", requireUser, locationLimit, handler.UpdateLocation)
	r.GET("/profiles/:userId", requireUser, handler.GetPublic)
}
