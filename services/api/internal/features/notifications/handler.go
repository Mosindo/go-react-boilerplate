package notifications

import (
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ParseCursor reads an optional RFC3339 "before" cursor.
func ParseCursor(c *gin.Context) (*time.Time, error) {
	raw := strings.TrimSpace(c.Query("before"))
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, apperr.Invalid("invalid_cursor", "invalid pagination cursor")
	}
	return &t, nil
}

func (h *Handler) List(c *gin.Context) {
	before, err := ParseCursor(c)
	if err != nil {
		httpx.Fail(c, "notifications.list.cursor", err)
		return
	}
	res, err := h.service.List(c.Request.Context(), httpx.UserID(c), before, httpx.Limit(c, 20, 50))
	if err != nil {
		httpx.Fail(c, "notifications.list", err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) UnreadCount(c *gin.Context) {
	n, err := h.service.UnreadCount(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "notifications.unread", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unreadCount": n})
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "notificationId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Fail(c, "notifications.read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Fail(c, "notifications.read_all", err)
		return
	}
	c.Status(http.StatusNoContent)
}
