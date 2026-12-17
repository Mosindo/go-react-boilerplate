package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes wires auth endpoints. authLimiter throttles credential
// endpoints per client IP to slow down brute force and enumeration.
func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, authLimiter gin.HandlerFunc) {
	r.POST("/auth/register", authLimiter, handler.Register)
	r.POST("/auth/login", authLimiter, handler.Login)
	r.POST("/auth/refresh", authLimiter, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", authLimiter, handler.ForgotPassword)
	r.POST("/auth/password/reset", authLimiter, handler.ResetPassword)

	r.GET("/me", requireUser, handler.Me)
	r.POST("/me/password", requireUser, authLimiter, handler.ChangePassword)
	r.DELETE("/me", requireUser, authLimiter, handler.DeleteAccount)
}
