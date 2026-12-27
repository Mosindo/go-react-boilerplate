package discovery

import (
	"net/http"
	"strings"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Feed(c *gin.Context) {
	limit, err := httpx.Limit(c.Query("limit"), defaultFeedSize, maxFeedSize)
	if err != nil {
		httpx.Fail(c, "discovery.feed", err)
		return
	}
	exclude, err := parseExclude(c.Query("exclude"))
	if err != nil {
		httpx.Fail(c, "discovery.feed", err)
		return
	}
	cards, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), exclude, limit)
	if err != nil {
		httpx.Fail(c, "discovery.feed", err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, FeedResponse{Profiles: cards})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	resp, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), req.TargetUserID, req.Action)
	if err != nil {
		httpx.Fail(c, "discovery.swipe", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UndoSwipe(c *gin.Context) {
	targetID, err := httpx.UUIDParam(c, "userId")
	if err != nil {
		httpx.Fail(c, "discovery.undo", err)
		return
	}
	if err := h.service.UndoSwipe(c.Request.Context(), httpx.UserID(c), targetID); err != nil {
		httpx.Fail(c, "discovery.undo", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Likes(c *gin.Context) {
	limit, err := httpx.Limit(c.Query("limit"), defaultLikes, maxLikes)
	if err != nil {
		httpx.Fail(c, "discovery.likes", err)
		return
	}
	cursor, err := httpx.DecodeCursor(c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, "discovery.likes", err)
		return
	}
	resp, err := h.service.Likes(c.Request.Context(), httpx.UserID(c), cursor, limit)
	if err != nil {
		httpx.Fail(c, "discovery.likes", err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, err := httpx.UUIDParam(c, "matchId")
	if err != nil {
		httpx.Fail(c, "discovery.unmatch", err)
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.Fail(c, "discovery.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseExclude(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > maxExcluded {
		return nil, apperr.Validation("invalid_exclude", "too many excluded ids")
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if !httpx.IsUUID(p) {
			return nil, apperr.Validation("invalid_exclude", "exclude must be a comma separated list of ids")
		}
		out = append(out, p)
	}
	return out, nil
}
