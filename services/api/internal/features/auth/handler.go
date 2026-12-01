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

func toMeResponse(user User) MeResponse {
	return MeResponse{
		ID:             user.ID,
		Email:          user.Email,
		OrganizationID: user.OrganizationID,
		CreatedAt:      user.CreatedAt,
	}
}

func authResponse(tokens Tokens, user User) AuthResponse {
	return AuthResponse{
		Token:        tokens.AccessToken,
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		User:         toMeResponse(user),
	}
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "a valid e-mail and password are required")
		return
	}

	tokens, user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, ErrWeakPassword):
			httpx.BadRequest(c, "weak_password", err.Error())
		case errors.Is(err, ErrInvalidEmail):
			httpx.BadRequest(c, "invalid_email", err.Error())
		case errors.Is(err, ErrEmailExists):
			httpx.Fail(c, http.StatusConflict, "email_exists", "an account already exists for this e-mail", nil)
		default:
			httpx.Internal(c, "auth.register", err)
		}
		return
	}

	httpx.NoStore(c)
	c.JSON(http.StatusCreated, authResponse(tokens, user))
	logger.LogHandlerEvent(c, "auth.register.success", http.StatusCreated, map[string]string{"created_user_id": user.ID})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "a valid e-mail and password are required")
		return
	}

	tokens, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.Fail(c, http.StatusUnauthorized, "invalid_credentials", "invalid e-mail or password", nil)
			return
		}
		httpx.Internal(c, "auth.login", err)
		return
	}

	httpx.NoStore(c)
	c.JSON(http.StatusOK, authResponse(tokens, user))
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "refresh token required")
		return
	}

	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) || errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, "invalid_refresh_token", "session expired, please sign in again", nil)
			return
		}
		httpx.Internal(c, "auth.refresh", err)
		return
	}

	httpx.NoStore(c)
	c.JSON(http.StatusOK, authResponse(tokens, user))
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "refresh token required")
		return
	}

	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			httpx.BadRequest(c, "invalid_refresh_token", "invalid refresh token")
			return
		}
		httpx.Internal(c, "auth.logout", err)
		return
	}

	httpx.NoStore(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "a valid e-mail is required")
		return
	}
	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		// Logged but not surfaced: the answer must not reveal account existence.
		logger.LogHandlerError(c, "auth.forgot_password", http.StatusAccepted, err)
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "if an account exists, a recovery code has been sent"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "e-mail, code and new password are required")
		return
	}
	err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.NewPassword)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrWeakPassword):
		httpx.BadRequest(c, "weak_password", err.Error())
	case errors.Is(err, ErrInvalidResetCode):
		httpx.BadRequest(c, "invalid_reset_code", "invalid or expired code")
	default:
		httpx.Internal(c, "auth.reset_password", err)
	}
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "user not found", nil)
			return
		}
		httpx.Internal(c, "auth.me", err)
		return
	}

	httpx.NoStore(c)
	c.JSON(http.StatusOK, toMeResponse(user))
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "password confirmation required")
		return
	}
	err := h.service.DeleteAccount(c.Request.Context(), httpx.UserID(c), req.Password)
	switch {
	case err == nil:
		logger.LogHandlerEvent(c, "auth.account_deleted", http.StatusNoContent, nil)
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusForbidden, "invalid_password", "incorrect password", nil)
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "user not found", nil)
	default:
		httpx.Internal(c, "auth.delete_account", err)
	}
}
