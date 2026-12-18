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

func (h *Handler) GetMine(c *gin.Context) {
	profile, err := h.service.GetMine(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.get_mine", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpsertMine(c *gin.Context) {
	var in UpsertProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "profiles.upsert.bind", "invalid request", err)
		return
	}
	profile, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), in)
	if err != nil {
		h.fail(c, "profiles.upsert", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var in PreferencesInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "profiles.preferences.bind", "invalid request", err)
		return
	}
	profile, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), in)
	if err != nil {
		h.fail(c, "profiles.preferences", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var in PrivacyInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "profiles.privacy.bind", "invalid request", err)
		return
	}
	profile, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), in)
	if err != nil {
		h.fail(c, "profiles.privacy", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) SetLocation(c *gin.Context) {
	var in LocationInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "profiles.location.bind", "invalid request", err)
		return
	}
	profile, err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), in)
	if err != nil {
		h.fail(c, "profiles.location", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	profile, err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.location.clear", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) ListInterests(c *gin.Context) {
	items, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		h.fail(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: items})
}

func (h *Handler) GetCard(c *gin.Context) {
	targetID, ok := httpx.PathUUID(c, "userId", "profiles.card.validate")
	if !ok {
		return
	}
	card, err := h.service.GetCard(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		h.fail(c, "profiles.card", err)
		return
	}
	c.JSON(http.StatusOK, card)
}

var validationErrors = []error{
	ErrInvalidFirstName, ErrInvalidBirthdate, ErrTooYoung, ErrInvalidAge, ErrInvalidGender,
	ErrBioTooLong, ErrJobTooLong, ErrCityTooLong, ErrTooManyInterests, ErrUnknownInterest,
	ErrInvalidInterestedIn, ErrInvalidAgeRange, ErrInvalidDistance, ErrInvalidLocation,
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	for _, known := range validationErrors {
		if errors.Is(err, known) {
			httpx.Fail(c, http.StatusBadRequest, operation, known.Error(), nil)
			return
		}
	}
	switch {
	case errors.Is(err, ErrProfileNotFound):
		httpx.Fail(c, http.StatusNotFound, operation, "profile not found", nil)
	case errors.Is(err, ErrProfileHidden):
		httpx.Fail(c, http.StatusNotFound, operation, "profile not available", nil)
	default:
		httpx.Fail(c, http.StatusInternalServerError, operation, "could not process profile request", err)
	}
}
