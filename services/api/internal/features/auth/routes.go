package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes wires the auth endpoints. authLimit protects credential
// endpoints against brute force, recoveryLimit is stricter for e-mail sending.
func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, authLimit, recoveryLimit gin.HandlerFunc) {
	g := r.Group("/auth")
	g.POST("/register", authLimit, h.Register)
	g.POST("/login", authLimit, h.Login)
	g.POST("/refresh", authLimit, h.Refresh)
	g.POST("/logout", h.Logout)
	g.POST("/password/forgot", recoveryLimit, h.ForgotPassword)
	g.POST("/password/reset", recoveryLimit, h.ResetPassword)
	r.DELETE("/me", requireUser, authLimit, h.DeleteAccount)
}
