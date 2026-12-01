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
		httpx.BadRequest(c, "invalid_request", "userId is required")
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID)); err != nil {
		h.fail(c, "safety.block", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), targetID); err != nil {
		h.fail(c, "safety.unblock", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocks(c *gin.Context) {
	blocks, err := h.service.ListBlocks(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 50, 100), httpx.Offset(c, 10_000))
	if err != nil {
		httpx.Internal(c, "safety.list_blocks", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, BlocksResponse{Blocks: blocks})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "userId and reason are required")
		return
	}
	if err := h.service.Report(c.Request.Context(), httpx.UserID(c), req); err != nil {
		h.fail(c, "safety.report", err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "report received, this member has been blocked"})
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrSelf), errors.Is(err, ErrInvalidReason), errors.Is(err, ErrDetailsLength):
		httpx.BadRequest(c, "validation_error", err.Error())
	case errors.Is(err, ErrUserNotFound), errors.Is(err, ErrNotBlocked):
		httpx.Fail(c, http.StatusNotFound, "not_found", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}
