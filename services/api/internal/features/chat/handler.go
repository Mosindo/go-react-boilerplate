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
	limit, err := httpx.Limit(c.Query("limit"), defaultConversations, maxConversations)
	if err != nil {
		httpx.Fail(c, "chat.list", err)
		return
	}
	cursor, err := httpx.DecodeCursor(c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, "chat.list", err)
		return
	}
	resp, err := h.service.ListConversations(c.Request.Context(), httpx.UserID(c), cursor, limit)
	if err != nil {
		httpx.Fail(c, "chat.list", err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := conversationID(c, "chat.get")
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
	id, ok := conversationID(c, "chat.messages")
	if !ok {
		return
	}
	limit, err := httpx.Limit(c.Query("limit"), defaultMessages, maxMessages)
	if err != nil {
		httpx.Fail(c, "chat.messages", err)
		return
	}
	cursor, err := httpx.DecodeCursor(c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, "chat.messages", err)
		return
	}
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), id, cursor, limit)
	if err != nil {
		httpx.Fail(c, "chat.messages", err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	id, ok := conversationID(c, "chat.send")
	if !ok {
		return
	}
	var req SendMessageRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), id, req.Body, req.ClientID)
	if err != nil {
		httpx.Fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := conversationID(c, "chat.read")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Fail(c, "chat.read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Hide(c *gin.Context) {
	id, ok := conversationID(c, "chat.hide")
	if !ok {
		return
	}
	if err := h.service.Hide(c.Request.Context(), httpx.UserID(c), id); err != nil {
		httpx.Fail(c, "chat.hide", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func conversationID(c *gin.Context, op string) (string, bool) {
	id, err := httpx.UUIDParam(c, "conversationId")
	if err != nil {
		httpx.Fail(c, op, err)
		return "", false
	}
	return id, true
}
