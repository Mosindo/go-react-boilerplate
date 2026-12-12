package auth

import (
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "a valid email and a password of at least 8 characters are required")
		return
	}
	tokens, user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailExists):
			httpx.Error(c, http.StatusConflict, "email_taken", "an account already exists for this email")
		case errors.Is(err, ErrWeakPassword), errors.Is(err, ErrInvalidEmail):
			httpx.BadRequest(c, err.Error())
		default:
			httpx.Internal(c, "auth.register", err)
		}
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusCreated, AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: toMeResponse(user)})
	logger.LogHandlerEvent(c, "auth.register.success", http.StatusCreated, map[string]string{"created_user_id": user.ID})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "email and password are required")
		return
	}
	tokens, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.Error(c, http.StatusUnauthorized, "invalid_credentials", "incorrect email or password")
			return
		}
		httpx.Internal(c, "auth.login", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: toMeResponse(user)})
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "refresh token required")
		return
	}
	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) || errors.Is(err, ErrUserNotFound) {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "your session has expired, please sign in again")
			return
		}
		httpx.Internal(c, "auth.refresh", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: toMeResponse(user)})
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "refresh token required")
		return
	}
	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		httpx.Internal(c, "auth.logout", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "account not found")
			return
		}
		httpx.Internal(c, "auth.me", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, toMeResponse(user))
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "email required")
		return
	}
	code, err := h.service.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		httpx.Internal(c, "auth.forgot_password", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusAccepted, ForgotPasswordResponse{Status: "ok", DevResetCode: code})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "email, code and a new password of at least 8 characters are required")
		return
	}
	if err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.Password); err != nil {
		switch {
		case errors.Is(err, ErrInvalidResetCode):
			httpx.Error(c, http.StatusBadRequest, "invalid_reset_code", "this code is invalid or has expired")
		case errors.Is(err, ErrWeakPassword):
			httpx.BadRequest(c, err.Error())
		default:
			httpx.Internal(c, "auth.reset_password", err)
		}
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "password confirmation required")
		return
	}
	userID := httpx.UserID(c)
	if err := h.service.DeleteAccount(c.Request.Context(), userID, req.Password); err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			httpx.Error(c, http.StatusUnauthorized, "invalid_credentials", "incorrect password")
		case errors.Is(err, ErrUserNotFound):
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "account not found")
		default:
			httpx.Internal(c, "auth.delete_account", err)
		}
		return
	}
	logger.LogHandlerEvent(c, "auth.delete_account.success", http.StatusNoContent, map[string]string{"deleted_user_id": userID})
	c.Status(http.StatusNoContent)
}
