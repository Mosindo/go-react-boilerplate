package auth

import (
	"time"

	"example.com/api/internal/platform/ratelimit"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Credential endpoints are rate limited per client IP to slow down
	// brute force and credential stuffing.
	credentialLimiter := ratelimit.New(20, time.Minute, 10)
	recoveryLimiter := ratelimit.New(5, 15*time.Minute, 5)
	byIP := ratelimit.Middleware(credentialLimiter, "auth", ratelimit.ByIP)
	recoveryByIP := ratelimit.Middleware(recoveryLimiter, "recovery", ratelimit.ByIP)

	r.POST("/auth/register", byIP, handler.Register)
	r.POST("/auth/login", byIP, handler.Login)
	r.POST("/auth/refresh", byIP, handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", recoveryByIP, handler.ForgotPassword)
	r.POST("/auth/password/reset", recoveryByIP, handler.ResetPassword)
	r.GET("/me", requireUser, handler.Me)
	r.DELETE("/me", requireUser, byIP, handler.DeleteAccount)
}
