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

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.Register(c.Request.Context(), req, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if httpx.HandleValidation(c, err) {
			return
		}
		if errors.Is(err, ErrEmailExists) {
			httpx.Fail(c, http.StatusConflict, httpx.CodeConflict, "An account already exists with this email.")
			return
		}
		httpx.FailInternal(c, "auth.register", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusCreated, AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: toMeResponse(user)})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.Login(c.Request.Context(), req, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.Fail(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "Incorrect email or password.")
			return
		}
		httpx.FailInternal(c, "auth.login", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: toMeResponse(user)})
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			httpx.Fail(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "Your session has expired. Please sign in again.")
			return
		}
		httpx.FailInternal(c, "auth.refresh", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, AuthResponse{AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken, User: toMeResponse(user)})
}

func (h *Handler) Logout(c *gin.Context) {
	var req RefreshRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil && !errors.Is(err, ErrInvalidRefreshToken) {
		httpx.FailInternal(c, "auth.logout", err)
		return
	}
	// Logging out an already invalid session is a success from the client's view.
	c.Status(http.StatusNoContent)
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		httpx.FailInternal(c, "auth.forgot_password", err)
		return
	}
	c.Status(http.StatusAccepted)
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.ResetPassword(c.Request.Context(), req); err != nil {
		if httpx.HandleValidation(c, err) {
			return
		}
		if errors.Is(err, ErrInvalidResetCode) {
			httpx.FailValidation(c, map[string]string{"code": "invalid or expired"})
			return
		}
		httpx.FailInternal(c, "auth.reset_password", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "Account not found.")
			return
		}
		httpx.FailInternal(c, "auth.me", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, toMeResponse(user))
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	err := h.service.ChangePassword(c.Request.Context(), httpx.UserID(c), c.GetString(httpx.ContextSessionID), req)
	if err != nil {
		if httpx.HandleValidation(c, err) {
			return
		}
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.FailValidation(c, map[string]string{"currentPassword": "incorrect"})
			return
		}
		if errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "Account not found.")
			return
		}
		httpx.FailInternal(c, "auth.change_password", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.DeleteAccount(c.Request.Context(), httpx.UserID(c), req.Password); err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.FailValidation(c, map[string]string{"password": "incorrect"})
			return
		}
		if errors.Is(err, ErrUserNotFound) {
			httpx.Fail(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "Account not found.")
			return
		}
		httpx.FailInternal(c, "auth.delete_account", err)
		return
	}
	c.Status(http.StatusNoContent)
}
