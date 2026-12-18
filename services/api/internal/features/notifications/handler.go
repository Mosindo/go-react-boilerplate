package notifications

import (
	"errors"
	"net/http"
	"strings"
	"time"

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
	var before *time.Time
	if raw := strings.TrimSpace(c.Query("cursor")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.Fail(c, http.StatusBadRequest, "notifications.list.cursor", "invalid cursor", nil)
			return
		}
		before = &parsed
	}
	limit := httpx.ParseLimit(c.Query("limit"), defaultLimit, maxLimit)
	resp, err := h.service.List(c.Request.Context(), httpx.UserID(c), before, limit)
	if err != nil {
		httpx.Fail(c, http.StatusInternalServerError, "notifications.list", "could not fetch notifications", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UnreadCount(c *gin.Context) {
	count, err := h.service.UnreadCount(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, http.StatusInternalServerError, "notifications.unread", "could not count notifications", err)
		return
	}
	c.JSON(http.StatusOK, UnreadCountResponse{UnreadCount: count})
}

func (h *Handler) MarkRead(c *gin.Context) {
	notificationID, ok := httpx.PathUUID(c, "notificationId", "notifications.read.validate")
	if !ok {
		return
	}
	n, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), notificationID)
	if err != nil {
		if errors.Is(err, ErrNotificationNotFound) {
			httpx.Fail(c, http.StatusNotFound, "notifications.read", "notification not found", nil)
			return
		}
		httpx.Fail(c, http.StatusInternalServerError, "notifications.read", "could not update notification", err)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Fail(c, http.StatusInternalServerError, "notifications.read_all", "could not update notifications", err)
		return
	}
	c.Status(http.StatusNoContent)
}
