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

func (h *Handler) ListInterests(c *gin.Context) {
	list, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		httpx.Internal(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: list})
}

func (h *Handler) GetMine(c *gin.Context) {
	profile, err := h.service.GetMine(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			httpx.Error(c, http.StatusNotFound, "profile_not_found", "complete your profile to continue")
			return
		}
		httpx.Internal(c, "profiles.get_mine", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) Upsert(c *gin.Context) {
	var req UpsertProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "first name, birthdate and gender are required")
		return
	}
	profile, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.upsert", profile, err)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req PreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, ErrInvalidPreferences.Error())
		return
	}
	profile, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.preferences", profile, err)
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var req PrivacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "isVisible and showDistance are required")
		return
	}
	profile, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.privacy", profile, err)
}

func (h *Handler) SetLocation(c *gin.Context) {
	var req LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "latitude and longitude are required")
		return
	}
	profile, err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude)
	h.respond(c, "profiles.location", profile, err)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	profile, err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "profiles.clear_location", profile, err)
}

func (h *Handler) GetPublic(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	profile, err := h.service.GetPublic(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			httpx.NotFound(c, "profile not found")
			return
		}
		httpx.Internal(c, "profiles.get_public", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) respond(c *gin.Context, op string, profile MyProfile, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, profile)
	case errors.Is(err, ErrProfileNotFound):
		httpx.Error(c, http.StatusConflict, "profile_not_found", "create your profile first")
	case IsValidationError(err):
		httpx.BadRequest(c, err.Error())
	default:
		httpx.Internal(c, op, err)
	}
}
