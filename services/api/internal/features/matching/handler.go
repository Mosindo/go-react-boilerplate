package matching

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	urls    *media.URLs
}

func NewHandler(service *Service, urls *media.URLs) *Handler {
	return &Handler{service: service, urls: urls}
}

func (h *Handler) Discover(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), DefaultDeckSize, MaxDeckSize)
	cards, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), limit)
	if err != nil {
		h.fail(c, "matching.discover", err)
		return
	}
	out := make([]profiles.CardResponse, 0, len(cards))
	for _, card := range cards {
		out = append(out, profiles.ToCardResponse(c, h.urls, card))
	}
	resp := DiscoverResponse{Profiles: out}
	if len(out) == 0 {
		resp.Reason = "no_more_profiles"
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	target := strings.TrimSpace(req.TargetUserID)
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", ErrTargetNotFound.Error(), nil)
		return
	}
	result, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), target, req.Action)
	if err != nil {
		h.fail(c, "matching.swipe", err)
		return
	}
	resp := SwipeResponse{Matched: result.Matched}
	if result.Match != nil {
		resp.Match = &MatchResponse{ID: result.Match.ID, ConversationID: result.Match.ConversationID, CreatedAt: result.Match.CreatedAt}
		if result.Card != nil {
			card := profiles.ToCardResponse(c, h.urls, *result.Card)
			resp.Match.Profile = &card
		}
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Unmatch(c *gin.Context) {
	id := c.Param("matchId")
	if !httpx.IsUUID(id) {
		httpx.Fail(c, http.StatusNotFound, "match_not_found", ErrMatchNotFound.Error(), nil)
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), id); err != nil {
		h.fail(c, "matching.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, http.StatusConflict, "profile_incomplete", err.Error(), nil)
	case errors.Is(err, ErrTargetNotFound):
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", err.Error(), nil)
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Fail(c, http.StatusConflict, "already_swiped", err.Error(), nil)
	case errors.Is(err, ErrSelfSwipe), errors.Is(err, ErrInvalidAction):
		httpx.Fail(c, http.StatusBadRequest, "invalid_swipe", err.Error(), nil)
	case errors.Is(err, ErrMatchNotFound):
		httpx.Fail(c, http.StatusNotFound, "match_not_found", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}
