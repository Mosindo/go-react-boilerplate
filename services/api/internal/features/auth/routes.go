package auth

import "github.com/gin-gonic/gin"

// RouteGuards bundles the middlewares applied to auth routes.
type RouteGuards struct {
	RequireUser     gin.HandlerFunc
	CredentialLimit gin.HandlerFunc // login/register brute-force protection (per IP)
	RecoveryLimit   gin.HandlerFunc // password reset abuse protection (per IP)
}

func RegisterRoutes(r gin.IRouter, h *Handler, g RouteGuards) {
	r.POST("/auth/register", g.CredentialLimit, h.Register)
	r.POST("/auth/login", g.CredentialLimit, h.Login)
	r.POST("/auth/refresh", h.Refresh)
	r.POST("/auth/logout", h.Logout)
	r.POST("/auth/password/forgot", g.RecoveryLimit, h.ForgotPassword)
	r.POST("/auth/password/reset", g.RecoveryLimit, h.ResetPassword)

	r.GET("/me", g.RequireUser, h.Me)
	r.PUT("/me/password", g.RequireUser, g.CredentialLimit, h.ChangePassword)
	r.DELETE("/me", g.RequireUser, g.CredentialLimit, h.DeleteAccount)
}
