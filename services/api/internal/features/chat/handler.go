package chat

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Messages(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	before := strings.ToLower(strings.TrimSpace(c.Query("before")))
	if before != "" && !httpx.IsUUID(before) {
		httpx.BadRequest(c, "invalid_cursor", "invalid cursor")
		return
	}
	resp, err := h.service.Messages(c.Request.Context(), conversationID, httpx.UserID(c), before, httpx.Limit(c, 30, 100))
	if err != nil {
		h.fail(c, "chat.messages", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	conversationID, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "message content required")
		return
	}
	msg, err := h.service.Send(c.Request.Context(), conversationID, httpx.UserID(c), req.Content)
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
	ev, err := h.service.MarkRead(c.Request.Context(), conversationID, httpx.UserID(c))
	if err != nil {
		h.fail(c, "chat.mark_read", err)
		return
	}
	c.JSON(http.StatusOK, ev)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrNoAccess):
		// 404 rather than 403: do not confirm the conversation exists.
		httpx.Fail(c, http.StatusNotFound, "conversation_not_found", err.Error(), nil)
	case errors.Is(err, ErrEmptyMessage), errors.Is(err, ErrMessageTooLong):
		httpx.BadRequest(c, "invalid_message", err.Error())
	case errors.Is(err, ErrInvalidCursor):
		httpx.BadRequest(c, "invalid_cursor", err.Error())
	default:
		httpx.Internal(c, op, err)
	}
}
