package auth

import (
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

const weakPasswordMessage = "Le mot de passe doit contenir 8 caractères minimum, dont au moins une lettre et un chiffre."

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	switch {
	case err == nil:
		h.writeSession(c, http.StatusCreated, tokens, user)
	case errors.Is(err, ErrInvalidEmail):
		httpx.BadRequest(c, "invalid_email", "Adresse e-mail invalide.")
	case errors.Is(err, ErrWeakPassword):
		httpx.BadRequest(c, "weak_password", weakPasswordMessage)
	case errors.Is(err, ErrEmailExists):
		httpx.Fail(c, http.StatusConflict, "email_taken", "Un compte existe déjà avec cet e-mail.", err)
	default:
		httpx.Internal(c, err)
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	switch {
	case err == nil:
		h.writeSession(c, http.StatusOK, tokens, user)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_credentials", "E-mail ou mot de passe incorrect.", err)
	case errors.Is(err, ErrTooManyAttempts):
		httpx.Fail(c, http.StatusTooManyRequests, "rate_limited", "Trop de tentatives sur ce compte. Réessayez plus tard.", err)
	case errors.Is(err, ErrAccountSuspended):
		httpx.Fail(c, http.StatusForbidden, "account_suspended", "Ce compte est suspendu.", err)
	default:
		httpx.Internal(c, err)
	}
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	switch {
	case err == nil:
		h.writeSession(c, http.StatusOK, tokens, user)
	case errors.Is(err, ErrInvalidRefreshToken):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_refresh_token", "Session expirée, reconnectez-vous.", err)
	default:
		httpx.Internal(c, err)
	}
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		httpx.Internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, toMeResponse(user))
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_token", "Session invalide.", err)
	default:
		httpx.Internal(c, err)
	}
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "sent"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.Password, c.Request.UserAgent(), c.ClientIP())
	switch {
	case err == nil:
		h.writeSession(c, http.StatusOK, tokens, user)
	case errors.Is(err, ErrWeakPassword):
		httpx.BadRequest(c, "weak_password", weakPasswordMessage)
	case errors.Is(err, ErrTooManyAttempts):
		httpx.Fail(c, http.StatusTooManyRequests, "rate_limited", "Trop de tentatives sur ce compte. Réessayez plus tard.", err)
	case errors.Is(err, ErrInvalidResetCode):
		httpx.BadRequest(c, "invalid_reset_code", "Code invalide ou expiré.")
	case errors.Is(err, ErrAccountSuspended):
		httpx.Fail(c, http.StatusForbidden, "account_suspended", "Ce compte est suspendu.", err)
	default:
		httpx.Internal(c, err)
	}
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	err := h.service.DeleteAccount(c.Request.Context(), httpx.UserID(c), req.Password)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Fail(c, http.StatusForbidden, "invalid_password", "Mot de passe incorrect.", err)
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusUnauthorized, "invalid_token", "Session invalide.", err)
	default:
		httpx.Internal(c, err)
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
