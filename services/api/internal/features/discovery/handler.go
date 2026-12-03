package discovery

import (
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var cases = []httpx.Case{
	{Err: ErrProfileIncomplete, Status: http.StatusConflict, Code: "profile_incomplete", Message: "complete your profile (details, preferences and one photo) first"},
	{Err: ErrTargetNotFound, Status: http.StatusNotFound, Code: "not_found", Message: "profile not found"},
	{Err: ErrAlreadySwiped, Status: http.StatusConflict, Code: "already_swiped", Message: "profile already processed"},
	{Err: ErrSelfSwipe, Status: http.StatusBadRequest, Code: "invalid_target", Message: "cannot swipe yourself"},
}

func (h *Handler) Discover(c *gin.Context) {
	limit, ok := httpx.ParseLimit(c, DefaultBatch, MaxBatch)
	if !ok {
		return
	}
	exclude := []string{}
	if raw := strings.TrimSpace(c.Query("exclude")); raw != "" {
		parts := strings.Split(raw, ",")
		if len(parts) > MaxExcludedIDs {
			httpx.Fail(c, http.StatusBadRequest, "invalid_exclude", "too many excluded ids")
			return
		}
		for _, p := range parts {
			id := strings.ToLower(strings.TrimSpace(p))
			if !httpx.IsUUID(id) {
				httpx.Fail(c, http.StatusBadRequest, "invalid_exclude", "exclude must be a list of ids")
				return
			}
			exclude = append(exclude, id)
		}
	}
	profiles, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), exclude, limit)
	if err != nil {
		httpx.FailWith(c, "discovery.discover", err, cases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, DiscoverResponse{Profiles: profiles})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	res, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.TargetID), req.Direction)
	if err != nil {
		httpx.FailWith(c, "discovery.swipe", err, cases...)
		return
	}
	status := http.StatusOK
	if res.Matched {
		status = http.StatusCreated
	}
	c.JSON(status, res)
}

func (h *Handler) ReceivedLikes(c *gin.Context) {
	limit, ok := httpx.ParseLimit(c, DefaultLikes, MaxLikes)
	if !ok {
		return
	}
	var before *time.Time
	if raw := strings.TrimSpace(c.Query("before")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.Fail(c, http.StatusBadRequest, "invalid_cursor", "invalid before cursor")
			return
		}
		before = &t
	}
	res, err := h.service.ReceivedLikes(c.Request.Context(), httpx.UserID(c), before, limit)
	if err != nil {
		httpx.FailWith(c, "discovery.likes", err, cases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, res)
}
