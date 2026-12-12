package discovery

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

func (h *Handler) Feed(c *gin.Context) {
	list, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, DefaultPageSize, MaxPageSize))
	if err != nil {
		writeError(c, "discovery.feed", err)
		return
	}
	c.JSON(http.StatusOK, ProfilesResponse{Profiles: list})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "targetUserId and action (like or pass) are required")
		return
	}
	resp, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.TargetUserID), req.Action)
	if err != nil {
		writeError(c, "discovery.swipe", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func writeError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Error(c, http.StatusConflict, "profile_incomplete", "add your profile details and a photo to start discovering")
	case errors.Is(err, ErrTargetNotFound):
		httpx.Error(c, http.StatusNotFound, "profile_not_found", "this profile is no longer available")
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Error(c, http.StatusConflict, "already_swiped", "you already answered this profile")
	default:
		httpx.Internal(c, op, err)
	}
}
