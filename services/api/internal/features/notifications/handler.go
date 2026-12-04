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
	items, hasMore, err := h.service.List(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, defaultLimit, maxLimit), httpx.Offset(c))
	if err != nil {
		httpx.Internal(c, err)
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
	switch {
	case err == nil:
		c.JSON(http.StatusOK, n)
	case errors.Is(err, ErrNotificationNotFound):
		httpx.Fail(c, http.StatusNotFound, "notification_not_found", "Notification introuvable.", err)
	default:
		httpx.Internal(c, err)
	}
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Badges(c *gin.Context) {
	b, err := h.service.Badges(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, b)
}
