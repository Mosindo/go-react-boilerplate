package matching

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

func (h *Handler) Discover(c *gin.Context) {
	cards, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 10, 30))
	if err != nil {
		h.fail(c, "matching.discover", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, DiscoveryResponse{Profiles: cards})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "targetUserId and action (like|pass) are required")
		return
	}
	resp, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.TargetUserID), req.Action)
	if err != nil {
		h.fail(c, "matching.swipe", err)
		return
	}
	status := http.StatusOK
	if resp.Matched {
		status = http.StatusCreated
	}
	c.JSON(status, resp)
}

func (h *Handler) ResetPasses(c *gin.Context) {
	n, err := h.service.ResetPasses(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "matching.reset_passes", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"reset": n})
}

func (h *Handler) ListMatches(c *gin.Context) {
	matches, err := h.service.ListMatches(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 30, 100), httpx.Offset(c, 10_000))
	if err != nil {
		httpx.Internal(c, "matching.list", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, MatchesResponse{Matches: matches})
}

func (h *Handler) GetMatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	m, err := h.service.GetMatch(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		h.fail(c, "matching.get", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, m)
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
	case errors.Is(err, ErrSelfSwipe):
		httpx.BadRequest(c, "self_swipe", err.Error())
	case errors.Is(err, ErrTargetUnavailable):
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", err.Error(), nil)
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Fail(c, http.StatusConflict, "already_swiped", err.Error(), nil)
	case errors.Is(err, ErrMatchNotFound):
		httpx.Fail(c, http.StatusNotFound, "match_not_found", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}
