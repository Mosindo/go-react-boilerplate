package safety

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

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrSelfTarget):
		httpx.BadRequest(c, operation, "self_target", err.Error(), err)
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, operation, http.StatusNotFound, "not_found", "user not found", err)
	case errors.Is(err, ErrNotBlocked):
		httpx.Fail(c, operation, http.StatusNotFound, "not_blocked", err.Error(), err)
	default:
		httpx.Internal(c, operation, err)
	}
}

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if !httpx.BindJSON(c, "safety.block", &req) {
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID)); err != nil {
		h.fail(c, "safety.block", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	userID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), userID); err != nil {
		h.fail(c, "safety.unblock", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Blocks(c *gin.Context) {
	limit, ok := httpx.Limit(c, 50, 100)
	if !ok {
		return
	}
	offset, ok := httpx.Offset(c)
	if !ok {
		return
	}
	items, err := h.service.Blocks(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		h.fail(c, "safety.blocks", err)
		return
	}
	c.JSON(http.StatusOK, BlocksResponse{Blocks: items})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if !httpx.BindJSON(c, "safety.report", &req) {
		return
	}
	out, err := h.service.Report(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID), req.Reason, req.Details)
	if err != nil {
		h.fail(c, "safety.report", err)
		return
	}
	c.JSON(http.StatusCreated, out)
}
