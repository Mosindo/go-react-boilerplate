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

func (h *Handler) List(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), 20, 50)
	offset := httpx.Offset(c.Query("offset"), 5000)
	res, err := h.service.List(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		httpx.Internal(c, "chat.list", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	conv, err := h.service.Get(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		h.fail(c, "chat.get", err)
		return
	}
	c.JSON(http.StatusOK, conv)
}

func (h *Handler) Messages(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	before := strings.ToLower(strings.TrimSpace(c.Query("before")))
	if before != "" && !httpx.IsUUID(before) {
		httpx.BadRequest(c, "invalid_cursor", "Curseur invalide.")
		return
	}
	limit := httpx.Limit(c.Query("limit"), defaultMessagesLimit, maxMessagesLimit)
	res, err := h.service.Messages(c.Request.Context(), httpx.UserID(c), id, before, limit)
	if err != nil {
		h.fail(c, "chat.messages", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Send(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	message, err := h.service.Send(c.Request.Context(), httpx.UserID(c), id, req.Body)
	if err != nil {
		h.fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, message)
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	event, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		h.fail(c, "chat.mark_read", err)
		return
	}
	c.JSON(http.StatusOK, event)
}

func (h *Handler) Hide(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.Hide(c.Request.Context(), httpx.UserID(c), id); err != nil {
		h.fail(c, "chat.hide", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrNotParticipant):
		httpx.NotFound(c, "Conversation introuvable.")
	case errors.Is(err, ErrEmptyMessage):
		httpx.BadRequest(c, "empty_message", "Le message est vide.")
	case errors.Is(err, ErrMessageTooLong):
		httpx.BadRequest(c, "message_too_long", "Message trop long (2000 caractères maximum).")
	default:
		httpx.Internal(c, op, err)
	}
}
