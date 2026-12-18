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

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "safety.block.bind", "invalid request", err)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.UserID))
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusBadRequest, "safety.block.validate", "invalid userId", nil)
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), target); err != nil {
		h.fail(c, "safety.block", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	target, ok := httpx.PathUUID(c, "userId", "safety.unblock.validate")
	if !ok {
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), target); err != nil {
		h.fail(c, "safety.unblock", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocks(c *gin.Context) {
	items, err := h.service.ListBlocks(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "safety.blocks", err)
		return
	}
	c.JSON(http.StatusOK, BlocksResponse{Blocks: items})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "safety.report.bind", "invalid request", err)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.UserID))
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusBadRequest, "safety.report.validate", "invalid userId", nil)
		return
	}
	resp, err := h.service.Report(c.Request.Context(), httpx.UserID(c), req, target)
	if err != nil {
		h.fail(c, "safety.report", err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrSelfAction), errors.Is(err, ErrInvalidReason), errors.Is(err, ErrDetailsTooLong):
		httpx.Fail(c, http.StatusBadRequest, operation, err.Error(), nil)
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusNotFound, operation, "user not found", nil)
	default:
		httpx.Fail(c, http.StatusInternalServerError, operation, "could not process request", err)
	}
}
