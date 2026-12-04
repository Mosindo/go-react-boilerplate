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

func (h *Handler) ListConversations(c *gin.Context) {
	cursor, ok := httpx.CursorQuery(c)
	if !ok {
		return
	}
	resp, err := h.service.ListConversations(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, defaultConversationsLimit, maxConversationsLimit), cursor)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetConversation(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	conversation, err := h.service.GetConversation(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, conversation)
}

func (h *Handler) ListMessages(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	cursor, ok := httpx.CursorQuery(c)
	if !ok {
		return
	}
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), id, httpx.Limit(c, defaultMessagesLimit, maxMessagesLimit), cursor)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SendMessage(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	message, err := h.service.SendMessage(c.Request.Context(), httpx.UserID(c), id, req.Body)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, SendMessageResponse{Message: message, ClientID: req.ClientID})
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	receipt, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, receipt)
}

func (h *Handler) Clear(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.Clear(c.Request.Context(), httpx.UserID(c), id); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrConversationNotFound):
		// Same answer whether the conversation does not exist or belongs to
		// someone else: never leak existence.
		httpx.Fail(c, http.StatusNotFound, "conversation_not_found", "Conversation introuvable.", err)
	case errors.Is(err, ErrEmptyMessage):
		httpx.BadRequest(c, "empty_message", "Le message est vide.")
	case errors.Is(err, ErrMessageTooLong):
		httpx.BadRequest(c, "message_too_long", "Le message est limité à 2000 caractères.")
	default:
		httpx.Internal(c, err)
	}
}
