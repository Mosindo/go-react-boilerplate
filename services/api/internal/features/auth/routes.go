package auth

import (
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r gin.IRouter, handler *Handler, requireUser gin.HandlerFunc) {
	// Brute-force protection on unauthenticated credential endpoints.
	credentials := middleware.RateLimit(middleware.NewRateLimiter(30, 15*time.Minute), "auth", middleware.ByIP)
	forgot := middleware.RateLimit(middleware.NewRateLimiter(10, time.Hour), "recovery-request", middleware.ByIP)
	// Reset attempts are additionally capped per code (5 tries), see Service.
	reset := middleware.RateLimit(middleware.NewRateLimiter(30, time.Hour), "recovery-reset", middleware.ByIP)
	sensitive := middleware.RateLimit(middleware.NewRateLimiter(10, 15*time.Minute), "account", middleware.ByUser)

	r.POST("/auth/register", credentials, handler.Register)
	r.POST("/auth/login", credentials, handler.Login)
	r.POST("/auth/refresh", handler.Refresh)
	r.POST("/auth/logout", handler.Logout)
	r.POST("/auth/password/forgot", forgot, handler.ForgotPassword)
	r.POST("/auth/password/reset", reset, handler.ResetPassword)

	r.GET("/me", requireUser, handler.Me)
	r.PUT("/me/password", requireUser, sensitive, handler.ChangePassword)
	r.DELETE("/me", requireUser, sensitive, handler.DeleteAccount)
}
