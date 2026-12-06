package profiles

import (
	"errors"
	"net/http"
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

func (h *Handler) GetMine(c *gin.Context) {
	p, err := h.service.Mine(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "profiles.get_mine", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, MyProfileResponse{Profile: ToResponse(p, time.Now()), IsComplete: IsComplete(p)})
}

func (h *Handler) Upsert(c *gin.Context) {
	var req UpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	p, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		if code, message, ok := validationMessage(err); ok {
			httpx.BadRequest(c, code, message)
			return
		}
		httpx.Internal(c, "profiles.upsert", err)
		return
	}
	c.JSON(http.StatusOK, MyProfileResponse{Profile: ToResponse(p, time.Now()), IsComplete: IsComplete(p)})
}

func (h *Handler) SetLocation(c *gin.Context) {
	var req LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrInvalidLocation):
		httpx.BadRequest(c, "invalid_location", "Position invalide.")
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusConflict, "profile_required", "Créez d'abord votre profil.", nil)
	default:
		httpx.Internal(c, "profiles.set_location", err)
	}
}

func (h *Handler) ClearLocation(c *gin.Context) {
	err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	if err != nil && !errors.Is(err, ErrNotFound) {
		httpx.Internal(c, "profiles.clear_location", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) SetVisibility(c *gin.Context) {
	var req VisibilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, err)
		return
	}
	err := h.service.SetVisibility(c.Request.Context(), httpx.UserID(c), *req.IsVisible)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusConflict, "profile_required", "Créez d'abord votre profil.", nil)
	default:
		httpx.Internal(c, "profiles.set_visibility", err)
	}
}

func (h *Handler) Interests(c *gin.Context) {
	interests, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.Internal(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": interests})
}

func (h *Handler) View(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.View(c.Request.Context(), httpx.UserID(c), targetID)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, card)
	case errors.Is(err, ErrForbidden), errors.Is(err, ErrNotFound):
		httpx.NotFound(c, "Profil introuvable.")
	default:
		httpx.Internal(c, "profiles.view", err)
	}
}

func validationMessage(err error) (string, string, bool) {
	switch {
	case errors.Is(err, ErrInvalidFirstName):
		return "invalid_first_name", "Prénom invalide (lettres uniquement, 40 caractères max).", true
	case errors.Is(err, ErrUnderage):
		return "underage", "Vous devez avoir au moins 18 ans.", true
	case errors.Is(err, ErrInvalidBirthDate):
		return "invalid_birth_date", "Date de naissance invalide.", true
	case errors.Is(err, ErrInvalidGender):
		return "invalid_gender", "Genre invalide.", true
	case errors.Is(err, ErrInvalidLookingFor):
		return "invalid_looking_for", "Type de relation invalide.", true
	case errors.Is(err, ErrInvalidPreference):
		return "invalid_preferences", "Préférences de rencontre invalides.", true
	case errors.Is(err, ErrTextTooLong):
		return "text_too_long", "Un des textes est trop long.", true
	case errors.Is(err, ErrInvalidInterests):
		return "invalid_interests", "Centres d'intérêt invalides (10 maximum).", true
	}
	return "", "", false
}
