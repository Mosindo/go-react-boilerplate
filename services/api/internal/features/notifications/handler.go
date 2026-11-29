package notifications

import (
	"errors"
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
	limit, ok := httpx.Limit(c, 20, 100)
	if !ok {
		return
	}
	offset, ok := httpx.Offset(c)
	if !ok {
		return
	}
	items, unread, err := h.service.List(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		httpx.Internal(c, "notifications.list", err)
		return
	}
	payload := make([]NotificationResponse, 0, len(items))
	for _, n := range items {
		payload = append(payload, toResponse(n))
	}
	c.JSON(http.StatusOK, NotificationsResponse{Notifications: payload, UnreadCount: unread})
}

func (h *Handler) MarkRead(c *gin.Context) {
	notificationID, ok := httpx.UUIDParam(c, "notificationId")
	if !ok {
		return
	}
	n, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), notificationID)
	if err != nil {
		if errors.Is(err, ErrNotificationNotFound) {
			httpx.Fail(c, "notifications.mark_read", http.StatusNotFound, "not_found", "notification not found", err)
			return
		}
		httpx.Internal(c, "notifications.mark_read", err)
		return
	}
	c.JSON(http.StatusOK, toResponse(n))
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Internal(c, "notifications.mark_all_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}
