package auth

import "github.com/gin-gonic/gin"

type RouteGuards struct {
	RequireUser gin.HandlerFunc
	// Credentials limits brute-force attempts on login/register/reset.
	Credentials gin.HandlerFunc
	// Recovery limits password reset emails.
	Recovery gin.HandlerFunc
}

func RegisterRoutes(r gin.IRouter, h *Handler, g RouteGuards) {
	r.POST("/auth/register", g.Credentials, h.Register)
	r.POST("/auth/login", g.Credentials, h.Login)
	r.POST("/auth/refresh", h.Refresh)
	r.POST("/auth/logout", h.Logout)
	r.POST("/auth/password/forgot", g.Recovery, h.ForgotPassword)
	r.POST("/auth/password/reset", g.Credentials, h.ResetPassword)
	r.GET("/me", g.RequireUser, h.Me)
	r.DELETE("/me", g.RequireUser, g.Credentials, h.DeleteAccount)
}
