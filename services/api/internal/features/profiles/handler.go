package profiles

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	urls    *media.URLs
}

func NewHandler(service *Service, urls *media.URLs) *Handler {
	return &Handler{service: service, urls: urls}
}

func (h *Handler) GetMine(c *gin.Context) {
	profile, err := h.service.Get(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.get", err)
		return
	}
	c.JSON(http.StatusOK, ToMyProfileResponse(c, h.urls, profile))
}

func (h *Handler) UpsertMine(c *gin.Context) {
	var req UpsertProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	profile, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), ProfileInput(req))
	if err != nil {
		h.fail(c, "profiles.upsert", err)
		return
	}
	c.JSON(http.StatusOK, ToMyProfileResponse(c, h.urls, profile))
}

func (h *Handler) GetPreferences(c *gin.Context) {
	prefs, err := h.service.GetPreferences(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "preferences.get", err)
		return
	}
	c.JSON(http.StatusOK, toPreferencesResponse(prefs))
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req PreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	prefs, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "preferences.update", err)
		return
	}
	c.JSON(http.StatusOK, toPreferencesResponse(prefs))
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var req PrivacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	profile, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "privacy.update", err)
		return
	}
	c.JSON(http.StatusOK, ToMyProfileResponse(c, h.urls, profile))
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body", err)
		return
	}
	if err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), req); err != nil {
		h.fail(c, "location.update", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	if err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c)); err != nil {
		h.fail(c, "location.clear", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListInterests(c *gin.Context) {
	interests, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		h.fail(c, "interests.list", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: interests})
}

func (h *Handler) GetCard(c *gin.Context) {
	targetID := strings.TrimSpace(c.Param("userId"))
	if !httpx.IsUUID(targetID) {
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", "profile not found", nil)
		return
	}
	card, err := h.service.GetCard(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		h.fail(c, "profiles.card", err)
		return
	}
	c.JSON(http.StatusOK, ToCardResponse(c, h.urls, card))
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrProfileNotFound):
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", "profile not found", nil)
	case errors.Is(err, ErrInvalidFirstName):
		httpx.Fail(c, http.StatusBadRequest, "invalid_first_name", err.Error(), nil)
	case errors.Is(err, ErrInvalidBirthdate):
		httpx.Fail(c, http.StatusBadRequest, "invalid_birthdate", err.Error(), nil)
	case errors.Is(err, ErrTooYoung):
		httpx.Fail(c, http.StatusBadRequest, "too_young", err.Error(), nil)
	case errors.Is(err, ErrInvalidGender):
		httpx.Fail(c, http.StatusBadRequest, "invalid_gender", err.Error(), nil)
	case errors.Is(err, ErrInvalidGoal):
		httpx.Fail(c, http.StatusBadRequest, "invalid_goal", err.Error(), nil)
	case errors.Is(err, ErrBioTooLong), errors.Is(err, ErrJobTooLong), errors.Is(err, ErrCityTooLong):
		httpx.Fail(c, http.StatusBadRequest, "field_too_long", err.Error(), nil)
	case errors.Is(err, ErrTooManyInterests):
		httpx.Fail(c, http.StatusBadRequest, "too_many_interests", err.Error(), nil)
	case errors.Is(err, ErrUnknownInterest):
		httpx.Fail(c, http.StatusBadRequest, "unknown_interest", err.Error(), nil)
	case errors.Is(err, ErrInvalidPreferences):
		httpx.Fail(c, http.StatusBadRequest, "invalid_preferences", err.Error(), nil)
	case errors.Is(err, ErrInvalidLocation):
		httpx.Fail(c, http.StatusBadRequest, "invalid_location", err.Error(), nil)
	case errors.Is(err, ErrNothingToUpdate):
		httpx.Fail(c, http.StatusBadRequest, "nothing_to_update", err.Error(), nil)
	default:
		httpx.Internal(c, op, err)
	}
}

// ---- Response mapping (shared with other features) ----

func photoResponses(c *gin.Context, urls *media.URLs, ids []string) []PhotoResponse {
	out := make([]PhotoResponse, 0, len(ids))
	for i, id := range ids {
		out = append(out, PhotoResponse{ID: id, URL: urls.Photo(c, id), Position: i})
	}
	return out
}

func ToMyProfileResponse(c *gin.Context, urls *media.URLs, p Profile) MyProfileResponse {
	interests := p.Interests
	if interests == nil {
		interests = []Interest{}
	}
	return MyProfileResponse{
		UserID:           p.UserID,
		FirstName:        p.FirstName,
		Birthdate:        p.Birthdate.Format("2006-01-02"),
		Age:              AgeAt(p.Birthdate, time.Now()),
		Gender:           p.Gender,
		Bio:              p.Bio,
		JobTitle:         p.JobTitle,
		City:             p.City,
		RelationshipGoal: p.RelationshipGoal,
		HasLocation:      p.HasLocation,
		IsVisible:        p.IsVisible,
		HideDistance:     p.HideDistance,
		IsComplete:       len(p.PhotoIDs) > 0,
		Photos:           photoResponses(c, urls, p.PhotoIDs),
		Interests:        interests,
	}
}

func ToCardResponse(c *gin.Context, urls *media.URLs, card Card) CardResponse {
	var distance *int
	if card.DistanceKm != nil {
		d := ApproximateDistance(*card.DistanceKm)
		distance = &d
	}
	interests := card.Interests
	if interests == nil {
		interests = []Interest{}
	}
	return CardResponse{
		UserID:           card.UserID,
		FirstName:        card.FirstName,
		Age:              AgeAt(card.Birthdate, time.Now()),
		Gender:           card.Gender,
		Bio:              card.Bio,
		JobTitle:         card.JobTitle,
		City:             card.City,
		RelationshipGoal: card.RelationshipGoal,
		DistanceKm:       distance,
		Photos:           photoResponses(c, urls, card.PhotoIDs),
		Interests:        interests,
	}
}

func toPreferencesResponse(p Preferences) PreferencesResponse {
	return PreferencesResponse(p)
}
