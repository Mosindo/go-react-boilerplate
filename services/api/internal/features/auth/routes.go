package auth

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Brute-force protection on credential endpoints (per client IP).
	credentials := ratelimit.Middleware(ratelimit.New(20, 10*time.Minute), "auth", ratelimit.ByIP)
	recovery := ratelimit.Middleware(ratelimit.New(5, 15*time.Minute), "recovery", ratelimit.ByIP)
	sensitive := ratelimit.Middleware(ratelimit.New(10, 15*time.Minute), "account", ratelimit.ByUser)

	r.POST("/auth/register", credentials, handler.Register)
	r.POST("/auth/login", credentials, handler.Login)
	r.POST("/auth/refresh", handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", recovery, handler.ForgotPassword)
	r.POST("/auth/password/reset", recovery, handler.ResetPassword)

	r.GET("/me", requireUser, handler.Me)
	r.PUT("/me/password", requireUser, sensitive, handler.ChangePassword)
	r.DELETE("/me", requireUser, sensitive, handler.DeleteAccount)
}
