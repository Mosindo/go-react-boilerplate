package auth

import "github.com/gin-gonic/gin"

type Limits struct {
	Credentials gin.HandlerFunc // login/register/reset, keyed by IP
	Recovery    gin.HandlerFunc // forgot password, keyed by IP
}

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc, limits Limits) {
	r.POST("/auth/register", limits.Credentials, h.Register)
	r.POST("/auth/login", limits.Credentials, h.Login)
	r.POST("/auth/refresh", h.Refresh)
	r.POST("/auth/logout", h.Logout)
	r.POST("/auth/password/forgot", limits.Recovery, h.ForgotPassword)
	r.POST("/auth/password/reset", limits.Credentials, h.ResetPassword)

	r.GET("/me", requireUser, h.Me)
	r.PUT("/me/password", requireUser, limits.Credentials, h.ChangePassword)
	r.DELETE("/me", requireUser, limits.Credentials, h.DeleteAccount)
}
