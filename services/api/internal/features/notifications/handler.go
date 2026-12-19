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

var errorMap = []httpx.Mapped{
	{Err: ErrNotificationNotFound, Status: http.StatusNotFound, Code: "notification_not_found", Message: ErrNotificationNotFound.Error()},
}

func (h *Handler) List(c *gin.Context) {
	limit, ok := httpx.QueryInt(c, "limit", 20, 1, 50)
	if !ok {
		return
	}
	offset, ok := httpx.QueryInt(c, "offset", 0, 0, 10_000)
	if !ok {
		return
	}
	items, hasMore, err := h.service.List(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		httpx.Fail(c, "notifications.list", err)
		return
	}
	c.JSON(http.StatusOK, NotificationsResponse{Notifications: items, HasMore: hasMore})
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "notificationId")
	if !ok {
		return
	}
	n, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		httpx.Fail(c, "notifications.mark_read", err, errorMap...)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Fail(c, "notifications.mark_all_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Badges(c *gin.Context) {
	b, err := h.service.Badges(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "notifications.badges", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, b)
}
