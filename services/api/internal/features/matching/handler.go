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

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "targetUserId and action (like|pass) are required")
		return
	}
	result, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), req.TargetUserID, req.Action)
	if err != nil {
		h.fail(c, "matching.swipe", err)
		return
	}
	status := http.StatusCreated
	if result.AlreadySwiped {
		status = http.StatusOK
	}
	c.JSON(status, result)
}

func (h *Handler) ResetPasses(c *gin.Context) {
	count, err := h.service.ResetPasses(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "matching.reset_passes", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"reset": count})
}

func (h *Handler) List(c *gin.Context) {
	matches, err := h.service.ListMatches(c.Request.Context(), httpx.UserID(c), httpx.Limit(c.Query("limit"), 30, 50), httpx.Offset(c.Query("offset")))
	if err != nil {
		httpx.Internal(c, "matching.list", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"matches": matches})
}

func (h *Handler) Get(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	match, err := h.service.GetMatch(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		h.fail(c, "matching.get", err)
		return
	}
	c.JSON(http.StatusOK, match)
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

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrCannotSwipeSelf):
		httpx.BadRequest(c, err.Error())
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, http.StatusConflict, "profile_incomplete", err.Error(), nil)
	case IsNotFound(err):
		httpx.Fail(c, http.StatusNotFound, "not_found", "not found", nil)
	default:
		httpx.Internal(c, operation, err)
	}
}
