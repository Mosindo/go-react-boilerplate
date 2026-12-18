package chat

import (
	"errors"
	"net/http"
	"strconv"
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

func (h *Handler) Conversations(c *gin.Context) {
	limit := httpx.ParseLimit(c.Query("limit"), DefaultConversationLimit, MaxConversationLimit)
	offset, _ := strconv.Atoi(c.Query("offset"))
	resp, err := h.service.ListConversations(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		h.fail(c, "chat.list", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Messages(c *gin.Context) {
	otherID, ok := httpx.PathUUID(c, "userId", "chat.messages.validate")
	if !ok {
		return
	}
	var before *time.Time
	if raw := strings.TrimSpace(c.Query("before")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.Fail(c, http.StatusBadRequest, "chat.messages.before", "invalid before cursor", nil)
			return
		}
		before = &parsed
	}
	limit := httpx.ParseLimit(c.Query("limit"), DefaultMessagesLimit, MaxMessagesLimit)
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), otherID, before, limit)
	if err != nil {
		h.fail(c, "chat.messages", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	otherID, ok := httpx.PathUUID(c, "userId", "chat.send.validate")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "chat.send.bind", "invalid request", err)
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), otherID, req.Content)
	if err != nil {
		h.fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) MarkRead(c *gin.Context) {
	otherID, ok := httpx.PathUUID(c, "userId", "chat.read.validate")
	if !ok {
		return
	}
	readAt, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), otherID)
	if err != nil {
		h.fail(c, "chat.read", err)
		return
	}
	c.JSON(http.StatusOK, ReadResponse{ReadAt: readAt})
}

func (h *Handler) Clear(c *gin.Context) {
	otherID, ok := httpx.PathUUID(c, "userId", "chat.clear.validate")
	if !ok {
		return
	}
	if err := h.service.Clear(c.Request.Context(), httpx.UserID(c), otherID); err != nil {
		h.fail(c, "chat.clear", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrEmptyMessage), errors.Is(err, ErrMessageTooLong), errors.Is(err, ErrSelfConversation):
		httpx.Fail(c, http.StatusBadRequest, operation, err.Error(), nil)
	case errors.Is(err, ErrNotAllowed):
		httpx.Fail(c, http.StatusForbidden, operation, err.Error(), nil)
	default:
		httpx.Fail(c, http.StatusInternalServerError, operation, "could not process conversation request", err)
	}
}
