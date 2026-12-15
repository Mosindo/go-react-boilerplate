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

var notificationErrors = httpx.ErrorMapping{
	ErrNotificationNotFound: {Status: http.StatusNotFound, Code: "notification_not_found", Message: "notification not found"},
}

func (h *Handler) List(c *gin.Context) {
	res, err := h.service.List(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 20, 50), httpx.Offset(c))
	if err != nil {
		httpx.HandleError(c, "notifications.list", err, notificationErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, res)
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "notificationId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.HandleError(c, "notifications.read", err, notificationErrors)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.HandleError(c, "notifications.read_all", err, notificationErrors)
		return
	}
	c.Status(http.StatusNoContent)
}
