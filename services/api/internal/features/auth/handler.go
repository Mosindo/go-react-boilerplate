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

const weakPasswordMessage = "Le mot de passe doit contenir 8 à 72 caractères, dont au moins une lettre et un chiffre."

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}

	tokens, user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailExists):
			httpx.Fail(c, http.StatusConflict, "email_taken", "Un compte existe déjà avec cet e-mail.", nil)
		case errors.Is(err, ErrWeakPassword):
			httpx.BadRequest(c, "weak_password", weakPasswordMessage)
		case errors.Is(err, ErrInvalidEmail):
			httpx.BadRequest(c, "invalid_email", "Adresse e-mail invalide.")
		default:
			httpx.Internal(c, "auth.register", err)
		}
		return
	}

	h.writeSession(c, http.StatusCreated, tokens, user)
	logger.LogHandlerEvent(c, "auth.register.success", http.StatusCreated, map[string]string{"created_user_id": user.ID})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}

	tokens, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.Fail(c, http.StatusUnauthorized, "invalid_credentials", "E-mail ou mot de passe incorrect.", nil)
			return
		}
		httpx.Internal(c, "auth.login", err)
		return
	}
	h.writeSession(c, http.StatusOK, tokens, user)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}

	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) || errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, "invalid_refresh_token", "Session expirée. Reconnectez-vous.", nil)
			return
		}
		httpx.Internal(c, "auth.refresh", err)
		return
	}
	h.writeSession(c, http.StatusOK, tokens, user)
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil && !errors.Is(err, ErrInvalidRefreshToken) {
		httpx.Internal(c, "auth.logout", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		httpx.Internal(c, "auth.forgot_password", err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "sent"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.NewPassword)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrWeakPassword):
		httpx.BadRequest(c, "weak_password", weakPasswordMessage)
	case errors.Is(err, ErrInvalidResetCode):
		httpx.BadRequest(c, "invalid_reset_code", "Code invalide ou expiré.")
	default:
		httpx.Internal(c, "auth.reset_password", err)
	}
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, "invalid_token", "Session invalide.", nil)
			return
		}
		httpx.Internal(c, "auth.me", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, toMeResponse(user))
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	err := h.service.ChangePassword(c.Request.Context(), httpx.UserID(c), httpx.SessionID(c), req.CurrentPassword, req.NewPassword)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusForbidden, "invalid_password", "Mot de passe actuel incorrect.", nil)
	case errors.Is(err, ErrWeakPassword):
		httpx.BadRequest(c, "weak_password", weakPasswordMessage)
	default:
		httpx.Internal(c, "auth.change_password", err)
	}
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	userID := httpx.UserID(c)
	err := h.service.DeleteAccount(c.Request.Context(), userID, req.Password)
	switch {
	case err == nil:
		logger.LogHandlerEvent(c, "auth.account_deleted", http.StatusNoContent, map[string]string{"deleted_user_id": userID})
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusForbidden, "invalid_password", "Mot de passe incorrect.", nil)
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_token", "Session invalide.", nil)
	default:
		httpx.Internal(c, "auth.delete_account", err)
	}
}

func (h *Handler) writeSession(c *gin.Context, status int, tokens Tokens, user User) {
	c.Header("Cache-Control", "no-store")
	c.JSON(status, AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		User:         toMeResponse(user),
	})
}
