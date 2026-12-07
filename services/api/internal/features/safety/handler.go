package safety

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	urls    *media.URLs
}

func NewHandler(service *Service, urls *media.URLs) *Handler {
	return &Handler{service: service, urls: urls}
}

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	target := strings.TrimSpace(req.UserID)
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusNotFound, "user_not_found", ErrUserNotFound.Error(), nil)
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), target); err != nil {
		h.fail(c, "safety.block", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	target := c.Param("userId")
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusNotFound, "not_blocked", ErrNotBlocked.Error(), nil)
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), target); err != nil {
		h.fail(c, "safety.unblock", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocks(c *gin.Context) {
	items, err := h.service.ListBlocks(c.Request.Context(), httpx.UserID(c), httpx.Limit(c.Query("limit"), 50, 100), httpx.Offset(c.Query("offset")))
	if err != nil {
		httpx.Internal(c, "safety.list_blocks", err)
		return
	}
	out := make([]BlockedUserResponse, 0, len(items))
	for _, b := range items {
		item := BlockedUserResponse{UserID: b.UserID, FirstName: b.FirstName, BlockedAt: b.BlockedAt}
		if b.PhotoID != "" {
			u := h.urls.Photo(c, b.PhotoID)
			item.PhotoURL = &u
		}
		out = append(out, item)
	}
	c.JSON(http.StatusOK, BlocksResponse{Blocks: out})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	target := strings.TrimSpace(req.UserID)
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusNotFound, "user_not_found", ErrUserNotFound.Error(), nil)
		return
	}
	id, err := h.service.Report(c.Request.Context(), httpx.UserID(c), target, req.Reason, req.Details)
	if err != nil {
		h.fail(c, "safety.report", err)
		return
	}
	c.JSON(http.StatusCreated, ReportResponse{ID: id, Blocked: true})
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		httpx.Fail(c, http.StatusNotFound, "user_not_found", err.Error(), nil)
	case errors.Is(err, ErrNotBlocked):
		httpx.Fail(c, http.StatusNotFound, "not_blocked", err.Error(), nil)
	case errors.Is(err, ErrSelfAction):
		httpx.Fail(c, http.StatusBadRequest, "self_action", err.Error(), nil)
	case errors.Is(err, ErrInvalidReason):
		httpx.Fail(c, http.StatusBadRequest, "invalid_reason", err.Error(), nil)
	case errors.Is(err, ErrDetailsLong):
		httpx.Fail(c, http.StatusBadRequest, "field_too_long", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}
