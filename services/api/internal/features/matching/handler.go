package matching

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

func (h *Handler) Discover(c *gin.Context) {
	limit := httpx.Limit(c, defaultDiscoveryLimit, maxDiscoveryLimit)
	cards, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), limit)
	if err != nil {
		h.fail(c, "matching.discover", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, DiscoveryResponse{Profiles: cards})
}

func (h *Handler) GetProfile(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.GetProfile(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		h.fail(c, "matching.profile", err)
		return
	}
	c.JSON(http.StatusOK, card)
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "targetUserId and action (like|pass) are required", err)
		return
	}
	resp, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), req.TargetUserID, req.Action)
	if err != nil {
		h.fail(c, "matching.swipe", err)
		return
	}
	status := http.StatusCreated
	c.JSON(status, resp)
}

func (h *Handler) ListMatches(c *gin.Context) {
	limit := httpx.Limit(c, defaultMatchesLimit, maxMatchesLimit)
	resp, err := h.service.ListMatches(c.Request.Context(), httpx.UserID(c), c.Query("cursor"), limit)
	if err != nil {
		h.fail(c, "matching.list", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		h.fail(c, "matching.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, http.StatusConflict, "profile_incomplete", err.Error(), nil)
	case errors.Is(err, ErrProfileUnavailable), errors.Is(err, ErrViewerNotFound):
		httpx.Fail(c, http.StatusNotFound, "profile_unavailable", "this profile is not available", nil)
	case errors.Is(err, ErrSelfSwipe):
		httpx.BadRequest(c, err.Error(), nil)
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Fail(c, http.StatusConflict, "already_swiped", "you already answered this profile", nil)
	case errors.Is(err, ErrMatchNotFound):
		httpx.Fail(c, http.StatusNotFound, "not_found", "match not found", nil)
	case errors.Is(err, httpx.ErrInvalidCursor):
		httpx.BadRequest(c, "invalid cursor", nil)
	default:
		httpx.Internal(c, op, err)
	}
}
