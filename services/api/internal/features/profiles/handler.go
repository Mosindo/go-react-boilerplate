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

func (h *Handler) GetOwn(c *gin.Context) {
	profile, err := h.service.GetOwn(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.get_own", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) Upsert(c *gin.Context) {
	var req UpsertProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid profile payload")
		return
	}
	profile, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.upsert", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req PreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid preferences payload")
		return
	}
	profile, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.preferences", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var req PrivacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid privacy payload")
		return
	}
	profile, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.privacy", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid location payload")
		return
	}
	profile, err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.location", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) ListInterests(c *gin.Context) {
	interests, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		httpx.Internal(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": interests})
}

func (h *Handler) GetCard(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.GetCard(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		h.fail(c, "profiles.get_card", err)
		return
	}
	c.JSON(http.StatusOK, card)
}

var validationErrors = []error{
	ErrInvalidFirstName, ErrInvalidBirthdate, ErrUnderage, ErrBirthdateLocked, ErrInvalidGender, ErrInvalidGoal,
	ErrBioTooLong, ErrOccupationTooLong, ErrCityTooLong, ErrInvalidInterests, ErrInvalidInterestedIn,
	ErrInvalidAgeRange, ErrInvalidDistance, ErrInvalidLocation,
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	if errors.Is(err, ErrProfileNotFound) {
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", "profile not found", nil)
		return
	}
	for _, v := range validationErrors {
		if errors.Is(err, v) {
			code := "validation_error"
			if errors.Is(err, ErrUnderage) {
				code = "underage"
			}
			httpx.Fail(c, http.StatusBadRequest, code, err.Error(), nil)
			return
		}
	}
	httpx.Internal(c, operation, err)
}
