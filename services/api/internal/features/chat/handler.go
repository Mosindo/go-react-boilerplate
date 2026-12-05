package chat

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

func (h *Handler) List(c *gin.Context) {
	limit, ok := httpx.QueryLimit(c, DefaultConvLimit, MaxConvLimit)
	if !ok {
		return
	}
	before, ok := httpx.QueryOptionalUUID(c, "before")
	if !ok {
		return
	}
	resp, err := h.service.ListConversations(c.Request.Context(), httpx.UserID(c), before, limit)
	if err != nil {
		httpx.Fail(c, "chat.list", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := httpx.PathUUID(c, "conversationId")
	if !ok {
		return
	}
	conv, err := h.service.GetConversation(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		httpx.Fail(c, "chat.get", err)
		return
	}
	c.JSON(http.StatusOK, conv)
}

func (h *Handler) Messages(c *gin.Context) {
	id, ok := httpx.PathUUID(c, "conversationId")
	if !ok {
		return
	}
	limit, ok := httpx.QueryLimit(c, DefaultMessagesLimit, MaxMessagesLimit)
	if !ok {
		return
	}
	before, ok := httpx.QueryOptionalUUID(c, "before")
	if !ok {
		return
	}
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), id, before, limit)
	if err != nil {
		httpx.Fail(c, "chat.messages", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	id, ok := httpx.PathUUID(c, "conversationId")
	if !ok {
		return
	}
	var in SendMessageInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	msg, err := h.service.SendMessage(c.Request.Context(), httpx.UserID(c), id, in)
	if err != nil {
		httpx.Fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := httpx.PathUUID(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Fail(c, "chat.mark_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Clear(c *gin.Context) {
	id, ok := httpx.PathUUID(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.Clear(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Fail(c, "chat.clear", err)
		return
	}
	c.Status(http.StatusNoContent)
}
