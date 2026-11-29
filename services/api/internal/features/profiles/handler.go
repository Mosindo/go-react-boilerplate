package profiles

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

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	var vErr *ValidationError
	switch {
	case errors.As(err, &vErr):
		httpx.BadRequest(c, operation, "invalid_"+vErr.Field, vErr.Message, err)
	case errors.Is(err, ErrProfileNotFound):
		httpx.Fail(c, operation, http.StatusConflict, "profile_required", "create your profile first", err)
	default:
		httpx.Internal(c, operation, err)
	}
}

func (h *Handler) Interests(c *gin.Context) {
	items, err := h.service.Interests(c.Request.Context())
	if err != nil {
		h.fail(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: items})
}

func (h *Handler) Mine(c *gin.Context) {
	out, err := h.service.Mine(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.mine", err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) UpsertProfile(c *gin.Context) {
	var req UpsertProfileRequest
	if !httpx.BindJSON(c, "profiles.upsert", &req) {
		return
	}
	out, err := h.service.UpsertProfile(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.upsert", err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) UpsertPreferences(c *gin.Context) {
	var req PreferencesRequest
	if !httpx.BindJSON(c, "profiles.preferences", &req) {
		return
	}
	out, err := h.service.UpsertPreferences(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.preferences", err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) SetLocation(c *gin.Context) {
	var req LocationRequest
	if !httpx.BindJSON(c, "profiles.location", &req) {
		return
	}
	out, err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude)
	if err != nil {
		h.fail(c, "profiles.location", err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	out, err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.location_clear", err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) SetPrivacy(c *gin.Context) {
	var req PrivacyRequest
	if !httpx.BindJSON(c, "profiles.privacy", &req) {
		return
	}
	out, err := h.service.SetPrivacy(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.privacy", err)
		return
	}
	c.JSON(http.StatusOK, out)
}
