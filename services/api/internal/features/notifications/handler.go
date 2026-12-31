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
	limit, err := httpx.Limit(c.Query("limit"), defaultPageSize, maxPageSize)
	if err != nil {
		httpx.Fail(c, "notifications.list", err)
		return
	}
	cursor, err := httpx.DecodeCursor(c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, "notifications.list", err)
		return
	}
	resp, err := h.service.List(c.Request.Context(), httpx.UserID(c), cursor, limit)
	if err != nil {
		httpx.Fail(c, "notifications.list", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UnreadCount(c *gin.Context) {
	count, err := h.service.UnreadCount(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "notifications.unread_count", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread": count})
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, err := httpx.UUIDParam(c, "notificationId")
	if err != nil {
		httpx.Fail(c, "notifications.mark_read", err)
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Fail(c, "notifications.mark_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Fail(c, "notifications.mark_all_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) RegisterPushToken(c *gin.Context) {
	var req PushTokenRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.RegisterPushToken(c.Request.Context(), httpx.SessionID(c), req.Token); err != nil {
		httpx.Fail(c, "notifications.push_token", err)
		return
	}
	c.Status(http.StatusNoContent)
}
