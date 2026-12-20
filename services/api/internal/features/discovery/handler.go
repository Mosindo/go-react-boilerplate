package discovery

import (
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	media   media.Resolver
}

func NewHandler(service *Service, resolver media.Resolver) *Handler {
	return &Handler{service: service, media: resolver}
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case httpx.HandleValidation(c, err):
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, http.StatusForbidden, httpx.CodeForbidden, "Complete your profile with at least one photo first.")
	case errors.Is(err, ErrTargetUnavailable):
		httpx.Fail(c, http.StatusNotFound, httpx.CodeNotFound, "This profile is no longer available.")
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Fail(c, http.StatusConflict, httpx.CodeConflict, "You already answered this profile.")
	case errors.Is(err, ErrSelfSwipe):
		httpx.FailValidation(c, map[string]string{"targetUserId": "cannot be yourself"})
	default:
		httpx.FailInternal(c, op, err)
	}
}

func (h *Handler) Feed(c *gin.Context) {
	list, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 10, 30), h.media.For(c))
	if err != nil {
		h.fail(c, "discovery.feed", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"profiles": list})
}

func (h *Handler) Profile(c *gin.Context) {
	target, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	p, err := h.service.Profile(c.Request.Context(), httpx.UserID(c), target, h.media.For(c))
	if err != nil {
		h.fail(c, "discovery.profile", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) LikesReceived(c *gin.Context) {
	cursor, ok := httpx.ParseCursor(c)
	if !ok {
		return
	}
	page, err := h.service.LikesReceived(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 20, 50), cursor, h.media.For(c))
	if err != nil {
		h.fail(c, "discovery.likes_received", err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	res, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), req, h.media.For(c))
	if err != nil {
		h.fail(c, "discovery.swipe", err)
		return
	}
	c.JSON(http.StatusOK, res)
}
