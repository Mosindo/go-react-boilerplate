package discovery

import (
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

var errorMap = []httpx.Mapped{
	{Err: ErrProfileIncomplete, Status: http.StatusConflict, Code: "profile_incomplete", Message: ErrProfileIncomplete.Error()},
	{Err: ErrSelfSwipe, Status: http.StatusBadRequest, Code: "self_swipe", Message: ErrSelfSwipe.Error()},
	{Err: ErrInvalidDirection, Status: http.StatusBadRequest, Code: "invalid_direction", Message: ErrInvalidDirection.Error()},
	{Err: ErrAlreadySwiped, Status: http.StatusConflict, Code: "already_swiped", Message: ErrAlreadySwiped.Error()},
	{Err: ErrTargetUnavailable, Status: http.StatusNotFound, Code: "profile_not_found", Message: ErrTargetUnavailable.Error()},
}

func (h *Handler) Feed(c *gin.Context) {
	limit, ok := httpx.QueryInt(c, "limit", 10, 1, 30)
	if !ok {
		return
	}
	cards, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), limit)
	if err != nil {
		httpx.Fail(c, "discovery.feed", err, errorMap...)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, FeedResponse{Profiles: cards})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if !httpx.IsUUID(req.TargetUserID) {
		httpx.BadRequest(c, "invalid_id", "invalid targetUserId")
		return
	}
	res, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), req.TargetUserID, req.Direction)
	if err != nil {
		httpx.Fail(c, "discovery.swipe", err, errorMap...)
		return
	}
	c.JSON(http.StatusOK, res)
}
