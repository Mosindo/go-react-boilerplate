package chat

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

func (h *Handler) ListMessages(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	limit := httpx.Limit(c, defaultMessagesLimit, maxMessagesLimit)
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), conversationID, c.Query("cursor"), limit)
	if err != nil {
		h.fail(c, "chat.list", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "message body is required", err)
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), conversationID, req.Body, req.ClientID)
	if err != nil {
		h.fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) MarkRead(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	readAt, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), conversationID)
	if err != nil {
		h.fail(c, "chat.read", err)
		return
	}
	c.JSON(http.StatusOK, ReadResponse{LastReadAt: readAt})
}

func (h *Handler) Hide(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.Hide(c.Request.Context(), httpx.UserID(c), conversationID); err != nil {
		h.fail(c, "chat.hide", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrConversationNotFound):
		httpx.Fail(c, http.StatusNotFound, "not_found", "conversation not found", nil)
	case errors.Is(err, ErrInvalidMessage):
		httpx.Fail(c, http.StatusUnprocessableEntity, "invalid_message", err.Error(), nil)
	case errors.Is(err, httpx.ErrInvalidCursor):
		httpx.BadRequest(c, "invalid cursor", nil)
	default:
		httpx.Internal(c, op, err)
	}
}
