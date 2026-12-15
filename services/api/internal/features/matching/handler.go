package matching

import (
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var matchingErrors = httpx.ErrorMapping{
	ErrProfileIncomplete: {Status: http.StatusConflict, Code: "profile_incomplete", Message: "complete your profile (details, preferences and at least one photo) first"},
	ErrInvalidAction:     {Status: http.StatusBadRequest, Code: "invalid_action", Message: "action must be like or pass"},
	ErrSelfSwipe:         {Status: http.StatusBadRequest, Code: "self_swipe", Message: "you cannot swipe yourself"},
	ErrTargetUnavailable: {Status: http.StatusNotFound, Code: "profile_unavailable", Message: "this profile is no longer available"},
	ErrAlreadySwiped:     {Status: http.StatusConflict, Code: "already_swiped", Message: "you already answered this profile"},
	ErrMatchNotFound:     {Status: http.StatusNotFound, Code: "match_not_found", Message: "match not found"},
}

func (h *Handler) Discover(c *gin.Context) {
	cards, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, defaultDeckSize, maxDeckSize))
	if err != nil {
		httpx.HandleError(c, "matching.discover", err, matchingErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"profiles": cards})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "matching.swipe.bind", err)
		return
	}
	res, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		httpx.HandleError(c, "matching.swipe", err, matchingErrors)
		return
	}
	if res.Matched && res.Match != nil {
		logger.LogHandlerEvent(c, "matching.match.created", http.StatusCreated, map[string]string{"match_id": res.Match.ID})
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) ListMatches(c *gin.Context) {
	items, hasMore, err := h.service.ListMatches(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 30, 100), httpx.Offset(c))
	if err != nil {
		httpx.HandleError(c, "matching.list", err, matchingErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"matches": items, "hasMore": hasMore})
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.HandleError(c, "matching.unmatch", err, matchingErrors)
		return
	}
	c.Status(http.StatusNoContent)
}
