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

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, operation, http.StatusConflict, "profile_incomplete", err.Error(), err)
	case errors.Is(err, ErrSelfAction):
		httpx.BadRequest(c, operation, "self_action", err.Error(), err)
	case errors.Is(err, ErrTargetUnavailable):
		httpx.Fail(c, operation, http.StatusNotFound, "profile_unavailable", "this profile is not available", err)
	case errors.Is(err, ErrMatchNotFound):
		httpx.Fail(c, operation, http.StatusNotFound, "not_found", "match not found", err)
	default:
		httpx.Internal(c, operation, err)
	}
}

func (h *Handler) Discover(c *gin.Context) {
	limit, ok := httpx.Limit(c, 10, 30)
	if !ok {
		return
	}
	out, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), limit)
	if err != nil {
		h.fail(c, "matching.discover", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, out)
}

func (h *Handler) Decide(c *gin.Context) {
	var req DecideRequest
	if !httpx.BindJSON(c, "matching.decide", &req) {
		return
	}
	out, err := h.service.Decide(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID), req.Action)
	if err != nil {
		h.fail(c, "matching.decide", err)
		return
	}
	status := http.StatusCreated
	if out.AlreadyDecided {
		status = http.StatusOK
	}
	c.JSON(status, out)
}

func (h *Handler) LikesReceived(c *gin.Context) {
	limit, ok := httpx.Limit(c, 20, 50)
	if !ok {
		return
	}
	offset, ok := httpx.Offset(c)
	if !ok {
		return
	}
	cards, err := h.service.LikesReceived(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		h.fail(c, "matching.likes_received", err)
		return
	}
	c.JSON(http.StatusOK, LikesReceivedResponse{Profiles: cards})
}

func (h *Handler) Matches(c *gin.Context) {
	limit, ok := httpx.Limit(c, 20, 50)
	if !ok {
		return
	}
	offset, ok := httpx.Offset(c)
	if !ok {
		return
	}
	views, err := h.service.Matches(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		h.fail(c, "matching.matches", err)
		return
	}
	c.JSON(http.StatusOK, MatchesResponse{Matches: views})
}

func (h *Handler) Match(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	view, err := h.service.Match(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		h.fail(c, "matching.match", err)
		return
	}
	c.JSON(http.StatusOK, view)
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

func (h *Handler) ViewProfile(c *gin.Context) {
	userID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	out, err := h.service.ViewProfile(c.Request.Context(), httpx.UserID(c), userID)
	if err != nil {
		h.fail(c, "matching.view_profile", err)
		return
	}
	c.JSON(http.StatusOK, out)
}
