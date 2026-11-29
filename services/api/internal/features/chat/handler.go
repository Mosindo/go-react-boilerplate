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

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrConversationNotFound):
		httpx.Fail(c, operation, http.StatusNotFound, "not_found", "conversation not found", err)
	case errors.Is(err, ErrEmptyMessage), errors.Is(err, ErrMessageTooLong):
		httpx.BadRequest(c, operation, "invalid_message", err.Error(), err)
	default:
		httpx.Internal(c, operation, err)
	}
}

func (h *Handler) Messages(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	limit, ok := httpx.Limit(c, DefaultMessagesPage, MaxMessagesPage)
	if !ok {
		return
	}
	before, ok := httpx.TimeCursor(c, "before")
	if !ok {
		return
	}
	out, err := h.service.Messages(c.Request.Context(), httpx.UserID(c), conversationID, before, limit)
	if err != nil {
		h.fail(c, "chat.messages", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, out)
}

func (h *Handler) Send(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if !httpx.BindJSON(c, "chat.send", &req) {
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), conversationID, req.Content)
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
	ev, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), conversationID)
	if err != nil {
		h.fail(c, "chat.read", err)
		return
	}
	c.JSON(http.StatusOK, ev)
}
