package profiles

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	r.GET("/interests", requireUser, handler.ListInterests)

	me := r.Group("/me", requireUser)
	me.GET("/profile", handler.GetMine)
	me.PUT("/profile", handler.UpdateMine)
	me.PUT("/preferences", handler.UpdatePreferences)
	me.PUT("/interests", handler.SetInterests)
	me.PUT("/location", handler.UpdateLocation)
	me.DELETE("/location", handler.ClearLocation)
	me.PUT("/privacy", handler.UpdatePrivacy)

	r.GET("/profiles/:userId", requireUser, handler.GetCard)
}
