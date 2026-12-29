package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts auth endpoints. authLimit protects credential
// endpoints against brute force; resetLimit is stricter for recovery;
// refreshLimit is looser, as many phones can share one carrier IP and refresh
// tokens cannot be guessed.
func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, authLimit, refreshLimit, resetLimit gin.HandlerFunc) {
	r.POST("/auth/register", authLimit, handler.Register)
	r.POST("/auth/login", authLimit, handler.Login)
	r.POST("/auth/refresh", refreshLimit, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", resetLimit, handler.ForgotPassword)
	r.POST("/auth/password/reset", resetLimit, handler.ResetPassword)
	r.GET("/me", requireUser, handler.Me)
	r.PUT("/me/password", requireUser, authLimit, handler.ChangePassword)
	r.DELETE("/me", requireUser, authLimit, handler.DeleteAccount)
}
