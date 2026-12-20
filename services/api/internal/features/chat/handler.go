package chat

import (
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	media   media.Resolver
}

func NewHandler(service *Service, resolver media.Resolver) *Handler {
	return &Handler{service: service, media: resolver}
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	if httpx.HandleValidation(c, err) {
		return
	}
	if errors.Is(err, ErrNotFound) {
		httpx.Fail(c, http.StatusNotFound, httpx.CodeNotFound, "Conversation not found.")
		return
	}
	httpx.FailInternal(c, op, err)
}

func (h *Handler) List(c *gin.Context) {
	cursor, ok := httpx.ParseCursor(c)
	if !ok {
		return
	}
	page, err := h.service.ListConversations(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 20, 50), cursor, h.media.For(c))
	if err != nil {
		h.fail(c, "chat.list", err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) Messages(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	cursor, ok := httpx.ParseCursor(c)
	if !ok {
		return
	}
	page, err := h.service.ListMessages(c.Request.Context(), id, httpx.UserID(c), httpx.Limit(c, 30, 100), cursor)
	if err != nil {
		h.fail(c, "chat.messages", err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) Send(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	msg, err := h.service.Send(c.Request.Context(), id, httpx.UserID(c), req.Body)
	if err != nil {
		h.fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) Read(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), id, httpx.UserID(c)); err != nil {
		h.fail(c, "chat.read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Hide(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "conversationId")
	if !ok {
		return
	}
	if err := h.service.Hide(c.Request.Context(), id, httpx.UserID(c)); err != nil {
		h.fail(c, "chat.hide", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unmatch(c *gin.Context) {
	id, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), id, httpx.UserID(c)); err != nil {
		h.fail(c, "chat.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}
