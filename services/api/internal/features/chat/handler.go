package chat

import (
	"context"
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

// SenderNames resolves the caller's first name for message notifications.
type SenderNames interface {
	FirstName(ctx context.Context, userID string) (string, error)
}

type Handler struct {
	service *Service
	urls    *media.URLs
	names   SenderNames
}

func NewHandler(service *Service, urls *media.URLs, names SenderNames) *Handler {
	return &Handler{service: service, urls: urls, names: names}
}

func (h *Handler) List(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), 30, 100)
	convs, err := h.service.List(c.Request.Context(), httpx.UserID(c), limit, httpx.Offset(c.Query("offset")))
	if err != nil {
		httpx.Internal(c, "chat.list", err)
		return
	}
	out := make([]ConversationResponse, 0, len(convs))
	for _, conv := range convs {
		item := ConversationResponse{
			ID:          conv.ID,
			MatchID:     conv.MatchID,
			MatchedAt:   conv.MatchedAt,
			Peer:        PeerResponse{UserID: conv.Peer.UserID, FirstName: conv.Peer.FirstName},
			UnreadCount: conv.UnreadCount,
		}
		if conv.Peer.PhotoID != "" {
			u := h.urls.Photo(c, conv.Peer.PhotoID)
			item.Peer.PhotoURL = &u
		}
		if conv.LastMessage != nil {
			m := toResponse(*conv.LastMessage)
			item.LastMessage = &m
		}
		out = append(out, item)
	}
	c.JSON(http.StatusOK, ConversationsResponse{Conversations: out})
}

func (h *Handler) Messages(c *gin.Context) {
	id, ok := conversationID(c)
	if !ok {
		return
	}
	before := c.Query("before")
	if before != "" && !httpx.IsUUID(before) {
		httpx.Fail(c, http.StatusBadRequest, "invalid_cursor", "invalid cursor", nil)
		return
	}
	page, err := h.service.Messages(c.Request.Context(), httpx.UserID(c), id, before,
		httpx.Limit(c.Query("limit"), DefaultMessagesLimit, MaxMessagesLimit))
	if err != nil {
		h.fail(c, "chat.messages", err)
		return
	}
	out := make([]MessageResponse, 0, len(page.Messages))
	for _, m := range page.Messages {
		out = append(out, toResponse(m))
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, MessagesResponse{Messages: out, HasMore: page.HasMore, PeerLastReadAt: page.PeerLastReadAt})
}

func (h *Handler) Send(c *gin.Context) {
	id, ok := conversationID(c)
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "empty_message", ErrEmptyMessage.Error(), err)
		return
	}
	userID := httpx.UserID(c)
	name, _ := h.names.FirstName(c.Request.Context(), userID)
	msg, err := h.service.Send(c.Request.Context(), userID, id, req.Content, name)
	if err != nil {
		h.fail(c, "chat.send", err)
		return
	}
	c.JSON(http.StatusCreated, toResponse(msg))
}

func (h *Handler) MarkRead(c *gin.Context) {
	id, ok := conversationID(c)
	if !ok {
		return
	}
	at, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), id)
	if err != nil {
		h.fail(c, "chat.read", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"lastReadAt": at})
}

func (h *Handler) Clear(c *gin.Context) {
	id, ok := conversationID(c)
	if !ok {
		return
	}
	if err := h.service.Clear(c.Request.Context(), httpx.UserID(c), id); err != nil {
		h.fail(c, "chat.clear", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrConversationNotFound):
		httpx.Fail(c, http.StatusNotFound, "conversation_not_found", err.Error(), nil)
	case errors.Is(err, ErrEmptyMessage):
		httpx.Fail(c, http.StatusBadRequest, "empty_message", err.Error(), nil)
	case errors.Is(err, ErrMessageTooLong):
		httpx.Fail(c, http.StatusBadRequest, "message_too_long", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}

func conversationID(c *gin.Context) (string, bool) {
	id := c.Param("conversationId")
	if !httpx.IsUUID(id) {
		httpx.Fail(c, http.StatusNotFound, "conversation_not_found", ErrConversationNotFound.Error(), nil)
		return "", false
	}
	return id, true
}
