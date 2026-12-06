package moderation

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.UserID))
	if !httpx.IsUUID(target) {
		httpx.BadRequest(c, "invalid_id", "Identifiant invalide.")
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), target); err != nil {
		h.fail(c, "moderation.block", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	target, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), target); err != nil {
		h.fail(c, "moderation.unblock", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocked(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), 50, 100)
	offset := httpx.Offset(c.Query("offset"), 5000)
	blocked, err := h.service.ListBlocked(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		h.fail(c, "moderation.list_blocked", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"blocked": blocked})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.UserID))
	if !httpx.IsUUID(target) {
		httpx.BadRequest(c, "invalid_id", "Identifiant invalide.")
		return
	}
	report, err := h.service.Report(c.Request.Context(), httpx.UserID(c), target, req.Reason, req.Details)
	if err != nil {
		h.fail(c, "moderation.report", err)
		return
	}
	c.JSON(http.StatusCreated, report)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrSelf):
		httpx.BadRequest(c, "invalid_target", "Action impossible sur votre propre compte.")
	case errors.Is(err, ErrInvalidReason):
		httpx.BadRequest(c, "invalid_reason", "Motif de signalement invalide.")
	case errors.Is(err, ErrDetailsLength):
		httpx.BadRequest(c, "details_too_long", "Description trop longue (1000 caractères maximum).")
	case errors.Is(err, ErrUserNotFound):
		httpx.NotFound(c, "Membre introuvable.")
	default:
		httpx.Internal(c, op, err)
	}
}
