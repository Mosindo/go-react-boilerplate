package auth

import "github.com/gin-gonic/gin"

// Limits groups the abuse limiters applied to public auth endpoints.
type Limits struct {
	Credentials gin.HandlerFunc // register, login, refresh
	Recovery    gin.HandlerFunc // forgot/reset password (per IP)
	Sensitive   gin.HandlerFunc // password change, account deletion (per user)
}

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc, limits Limits) {
	r.POST("/auth/register", limits.Credentials, handler.Register)
	r.POST("/auth/login", limits.Credentials, handler.Login)
	r.POST("/auth/refresh", limits.Credentials, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", limits.Recovery, handler.ForgotPassword)
	r.POST("/auth/password/reset", limits.Recovery, handler.ResetPassword)

	r.GET("/me", requireUser, handler.Me)
	r.POST("/me/password", requireUser, limits.Sensitive, handler.ChangePassword)
	r.DELETE("/me", requireUser, limits.Sensitive, handler.DeleteAccount)
}
