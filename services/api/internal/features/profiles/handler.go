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
	resp, err := h.service.GetMine(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "profiles.get_mine", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Upsert(c *gin.Context) {
	var req UpsertProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "first name, birthdate and gender are required")
		return
	}
	resp, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.validationError(c, "profiles.upsert", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SetLocation(c *gin.Context) {
	var req LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "latitude and longitude are required")
		return
	}
	if err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude); err != nil {
		h.validationError(c, "profiles.set_location", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	if err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c)); err != nil {
		h.validationError(c, "profiles.clear_location", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) SavePreferences(c *gin.Context) {
	var req PreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid_request", "invalid preferences")
		return
	}
	prefs, err := h.service.SavePreferences(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.validationError(c, "profiles.save_preferences", err)
		return
	}
	c.JSON(http.StatusOK, prefs)
}

func (h *Handler) Interests(c *gin.Context) {
	items, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.Internal(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": items})
}

func (h *Handler) View(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.View(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		if errors.Is(err, ErrNotVisible) {
			httpx.Fail(c, http.StatusNotFound, "profile_not_found", "profile not available", nil)
			return
		}
		httpx.Internal(c, "profiles.view", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, card)
}

func (h *Handler) validationError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrUnderage):
		httpx.BadRequest(c, "underage", err.Error())
	case errors.Is(err, ErrInvalidFirstName), errors.Is(err, ErrInvalidBirthdate), errors.Is(err, ErrInvalidGender),
		errors.Is(err, ErrInvalidGoal), errors.Is(err, ErrTextTooLong), errors.Is(err, ErrTooManyInterests),
		errors.Is(err, ErrInvalidLocation), errors.Is(err, ErrInvalidPreferences), errors.Is(err, ErrUnknownInterest):
		httpx.BadRequest(c, "validation_error", err.Error())
	case errors.Is(err, ErrProfileNotFound):
		httpx.Fail(c, http.StatusConflict, "profile_required", "create your profile first", nil)
	default:
		httpx.Internal(c, op, err)
	}
}
