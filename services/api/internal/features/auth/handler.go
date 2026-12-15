package auth

import (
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

var authErrors = httpx.ErrorMapping{
	ErrEmailExists:         {Status: http.StatusConflict, Code: "email_taken", Message: "an account already exists for this email"},
	ErrInvalidCredentials:  {Status: http.StatusUnauthorized, Code: "invalid_credentials", Message: "invalid email or password"},
	ErrInvalidRefreshToken: {Status: http.StatusUnauthorized, Code: "unauthorized", Message: "session expired"},
	ErrUserNotFound:        {Status: http.StatusUnauthorized, Code: "unauthorized", Message: "session expired"},
	ErrWeakPassword:        {Status: http.StatusBadRequest, Code: "weak_password", Message: "password must be at least 8 characters and contain a letter and a digit"},
	ErrInvalidEmail:        {Status: http.StatusBadRequest, Code: "invalid_email", Message: "invalid email address"},
	ErrInvalidResetCode:    {Status: http.StatusBadRequest, Code: "invalid_code", Message: "invalid or expired code"},
}

func (h *Handler) respondSession(c *gin.Context, status int, tokens Tokens, user User) {
	httpx.NoStore(c)
	c.JSON(status, AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		User:         toMeResponse(user),
	})
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.register.bind", err)
		return
	}
	tokens, user, err := h.service.Register(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		httpx.HandleError(c, "auth.register", err, authErrors)
		return
	}
	h.respondSession(c, http.StatusCreated, tokens, user)
	logger.LogHandlerEvent(c, "auth.register.success", http.StatusCreated, map[string]string{"created_user_id": user.ID})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.login.bind", err)
		return
	}
	tokens, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		httpx.HandleError(c, "auth.login", err, authErrors)
		return
	}
	h.respondSession(c, http.StatusOK, tokens, user)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.refresh.bind", err)
		return
	}
	tokens, user, err := h.service.Refresh(c.Request.Context(), req.RefreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		httpx.HandleError(c, "auth.refresh", err, authErrors)
		return
	}
	h.respondSession(c, http.StatusOK, tokens, user)
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.logout.bind", err)
		return
	}
	if err := h.service.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		httpx.HandleError(c, "auth.logout", err, authErrors)
		return
	}
	httpx.NoStore(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.forgot.bind", err)
		return
	}
	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		httpx.HandleError(c, "auth.forgot", err, authErrors)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "if an account exists, a code has been sent"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.reset.bind", err)
		return
	}
	if err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.NewPassword); err != nil {
		httpx.HandleError(c, "auth.reset", err, authErrors)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.HandleError(c, "auth.me", err, authErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, toMeResponse(user))
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	var req DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "auth.delete.bind", err)
		return
	}
	userID := httpx.UserID(c)
	if err := h.service.DeleteAccount(c.Request.Context(), userID, req.Password); err != nil {
		httpx.HandleError(c, "auth.delete", err, authErrors)
		return
	}
	logger.LogHandlerEvent(c, "auth.delete.success", http.StatusNoContent, map[string]string{"deleted_user_id": userID})
	c.Status(http.StatusNoContent)
}
