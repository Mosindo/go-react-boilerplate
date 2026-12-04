package auth

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits ratelimit.Policy) {
	credentials := limits.Limit(10, time.Minute, ratelimit.ByIP)
	recovery := limits.Limit(5, 15*time.Minute, ratelimit.ByIP)
	refresh := limits.Limit(30, time.Minute, ratelimit.ByIP)
	deletion := limits.Limit(5, 15*time.Minute, ratelimit.ByUser)

	r.POST("/auth/register", credentials, handler.Register)
	r.POST("/auth/login", credentials, handler.Login)
	r.POST("/auth/refresh", refresh, handler.Refresh)
	r.POST("/auth/logout", refresh, handler.Logout)
	r.POST("/auth/password/forgot", recovery, handler.ForgotPassword)
	r.POST("/auth/password/reset", recovery, handler.ResetPassword)

	r.GET("/me", requireUser, handler.Me)
	r.DELETE("/me", requireUser, deletion, handler.DeleteAccount)
}
