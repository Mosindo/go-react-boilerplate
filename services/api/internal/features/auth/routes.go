package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes wires the auth endpoints. authLimiter protects the
// credential endpoints against brute force (per IP).
func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, authLimiter gin.HandlerFunc) {
	r.POST("/auth/register", authLimiter, handler.Register)
	r.POST("/auth/login", authLimiter, handler.Login)
	r.POST("/auth/refresh", authLimiter, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", authLimiter, handler.ForgotPassword)
	r.POST("/auth/password/reset", authLimiter, handler.ResetPassword)
	r.GET("/me", requireUser, handler.Me)
	r.DELETE("/me", requireUser, authLimiter, handler.DeleteAccount)
}
