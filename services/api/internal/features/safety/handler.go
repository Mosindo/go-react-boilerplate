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
		httpx.BadRequest(c, "userId required")
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID)); err != nil {
		writeError(c, "safety.block", err)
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
		writeError(c, "safety.unblock", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocks(c *gin.Context) {
	list, err := h.service.ListBlocks(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "safety.list_blocks", err)
		return
	}
	c.JSON(http.StatusOK, BlocksResponse{Blocks: list})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "userId and reason required")
		return
	}
	id, err := h.service.Report(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID), req.Reason, req.Details)
	if err != nil {
		writeError(c, "safety.report", err)
		return
	}
	c.JSON(http.StatusCreated, ReportResponse{ID: id})
}

func writeError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		httpx.NotFound(c, "user not found")
	case errors.Is(err, ErrBlockNotFound):
		httpx.NotFound(c, "this user is not blocked")
	case errors.Is(err, ErrSelf), errors.Is(err, ErrInvalidReason), errors.Is(err, ErrDetailsLength):
		httpx.BadRequest(c, err.Error())
	default:
		httpx.Internal(c, op, err)
	}
}
