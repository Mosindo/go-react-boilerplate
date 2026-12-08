package auth

import "github.com/gin-gonic/gin"

type RouteGuards struct {
	RequireUser gin.HandlerFunc
	// Credentials throttles endpoints that accept secrets (login, register, reset).
	Credentials gin.HandlerFunc
}

func RegisterRoutes(r gin.IRouter, handler *Handler, guards RouteGuards) {
	r.POST("/auth/register", guards.Credentials, handler.Register)
	r.POST("/auth/login", guards.Credentials, handler.Login)
	r.POST("/auth/refresh", handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", guards.Credentials, handler.ForgotPassword)
	r.POST("/auth/password/reset", guards.Credentials, handler.ResetPassword)

	r.GET("/me", guards.RequireUser, handler.Me)
	r.POST("/me/password", guards.RequireUser, guards.Credentials, handler.ChangePassword)
	r.DELETE("/me", guards.RequireUser, guards.Credentials, handler.DeleteAccount)
}
