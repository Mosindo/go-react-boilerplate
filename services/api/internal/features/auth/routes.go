package auth

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts authentication routes. authLimit throttles
// credential endpoints per client IP to slow brute-force attempts;
// refreshLimit is separate so routine token refreshes never lock users out
// of signing in (e.g. many members behind one NAT).
func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser, authLimit, refreshLimit gin.HandlerFunc) {
	r.POST("/auth/register", authLimit, handler.Register)
	r.POST("/auth/login", authLimit, handler.Login)
	r.POST("/auth/refresh", refreshLimit, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", authLimit, handler.ForgotPassword)
	r.POST("/auth/password/reset", authLimit, handler.ResetPassword)
	r.GET("/me", requireUser, handler.Me)
	r.DELETE("/me", requireUser, authLimit, handler.DeleteAccount)
}
