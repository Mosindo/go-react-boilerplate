package auth

import "github.com/gin-gonic/gin"

type RouteGuards struct {
	RequireUser     gin.HandlerFunc
	CredentialLimit gin.HandlerFunc // per-IP limit on login/register/refresh
	RecoveryLimit   gin.HandlerFunc // stricter per-IP limit on password recovery
}

func RegisterRoutes(r gin.IRouter, handler *Handler, guards RouteGuards) {
	r.POST("/auth/register", guards.CredentialLimit, handler.Register)
	r.POST("/auth/login", guards.CredentialLimit, handler.Login)
	r.POST("/auth/refresh", guards.CredentialLimit, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", guards.RecoveryLimit, handler.ForgotPassword)
	r.POST("/auth/password/reset", guards.RecoveryLimit, handler.ResetPassword)
	r.POST("/auth/password/change", guards.RequireUser, guards.RecoveryLimit, handler.ChangePassword)

	r.GET("/me", guards.RequireUser, handler.Me)
	r.DELETE("/me", guards.RequireUser, guards.RecoveryLimit, handler.DeleteAccount)
}
