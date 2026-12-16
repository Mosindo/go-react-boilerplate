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
		httpx.BadRequest(c, "a valid email and a password are required")
		return
	}
	tokens, user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	switch {
	case errors.Is(err, ErrInvalidEmail):
		httpx.Fail(c, http.StatusBadRequest, "invalid_email", err.Error(), nil)
		return
	case errors.Is(err, ErrWeakPassword):
		httpx.Fail(c, http.StatusBadRequest, "weak_password", err.Error(), nil)
		return
	case errors.Is(err, ErrEmailExists):
		httpx.Fail(c, http.StatusConflict, "email_exists", "an account already exists for this email", nil)
		return
	case err != nil:
		httpx.Internal(c, "auth.register", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, authResponse(tokens, user))
	logger.LogHandlerEvent(c, "auth.register.success", http.StatusCreated, map[string]string{"created_user_id": user.ID})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "a valid email and a password are required")
		return
	}
	tokens, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_credentials", "invalid email or password", nil)
		return
	case err != nil:
		httpx.Internal(c, "auth.login", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, authResponse(tokens, user))
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "refresh token required")
		return
	}
	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	switch {
	case errors.Is(err, ErrInvalidRefreshToken), errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_refresh_token", "session expired", nil)
		return
	case err != nil:
		httpx.Internal(c, "auth.refresh", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, authResponse(tokens, user))
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "refresh token required")
		return
	}
	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil && !errors.Is(err, ErrInvalidRefreshToken) {
		httpx.Internal(c, "auth.logout", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	switch {
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "user not found", nil)
		return
	case err != nil:
		httpx.Internal(c, "auth.me", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, meResponse(user))
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "a valid email is required")
		return
	}
	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		httpx.Internal(c, "auth.forgot_password", err)
		return
	}
	// Same answer whether or not the account exists.
	c.JSON(http.StatusAccepted, gin.H{"status": "if an account exists, a code has been sent"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "email, code and new password are required")
		return
	}
	err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.NewPassword)
	switch {
	case errors.Is(err, ErrWeakPassword):
		httpx.Fail(c, http.StatusBadRequest, "weak_password", err.Error(), nil)
	case errors.Is(err, ErrInvalidResetCode):
		httpx.Fail(c, http.StatusBadRequest, "invalid_code", "invalid or expired code", nil)
	case err != nil:
		httpx.Internal(c, "auth.reset_password", err)
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "current and new password are required")
		return
	}
	err := h.service.ChangePassword(c.Request.Context(), httpx.UserID(c), httpx.SessionID(c), req.CurrentPassword, req.NewPassword)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusForbidden, "invalid_credentials", "current password is incorrect", nil)
	case errors.Is(err, ErrWeakPassword):
		httpx.Fail(c, http.StatusBadRequest, "weak_password", err.Error(), nil)
	case err != nil:
		httpx.Internal(c, "auth.change_password", err)
	default:
		c.Status(http.StatusNoContent)
	}
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "password confirmation required")
		return
	}
	userID := httpx.UserID(c)
	err := h.service.DeleteAccount(c.Request.Context(), userID, req.Password)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusForbidden, "invalid_credentials", "password is incorrect", nil)
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusNotFound, "not_found", "account not found", nil)
	case err != nil:
		httpx.Internal(c, "auth.delete_account", err)
	default:
		logger.LogHandlerEvent(c, "auth.account_deleted", http.StatusNoContent, map[string]string{"deleted_user_id": userID})
		c.Status(http.StatusNoContent)
	}
}

func meResponse(user User) MeResponse {
	return MeResponse{
		ID:              user.ID,
		Email:           user.Email,
		CreatedAt:       user.CreatedAt,
		HasProfile:      user.HasProfile,
		PhotoCount:      user.PhotoCount,
		ProfileComplete: user.ProfileComplete,
	}
}

func authResponse(tokens Tokens, user User) AuthResponse {
	return AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: meResponse(user)}
}
