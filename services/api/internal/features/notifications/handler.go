package notifications

import (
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

func (h *Handler) List(c *gin.Context) {
	limit, ok := httpx.ParseLimit(c, DefaultLimit, MaxLimit)
	if !ok {
		return
	}
	before, ok := httpx.OptionalUUIDQuery(c, "before")
	if !ok {
		return
	}
	var cursor *string
	if before != "" {
		cursor = &before
	}
	res, err := h.service.List(c.Request.Context(), httpx.UserID(c), cursor, limit)
	if err != nil {
		httpx.FailInternal(c, "notifications.list", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, res)
}

func (h *Handler) UnreadCount(c *gin.Context) {
	count, err := h.service.UnreadCount(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.FailInternal(c, "notifications.unread_count", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, UnreadCountResponse{Count: count})
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "notificationId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.FailWith(c, "notifications.mark_read", err,
			httpx.Case{Err: ErrNotFound, Status: http.StatusNotFound, Code: "not_found", Message: "notification not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.FailInternal(c, "notifications.mark_all_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}
