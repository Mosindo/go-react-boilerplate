package matching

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

func (h *Handler) Deck(c *gin.Context) {
	limit := httpx.Limit(c.Query("limit"), defaultDeckSize, maxDeckSize)
	cards, err := h.service.Deck(c.Request.Context(), httpx.UserID(c), limit)
	if err != nil {
		h.fail(c, "matching.deck", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, DeckResponse{Profiles: cards})
}

func (h *Handler) Like(c *gin.Context) {
	h.swipe(c, true)
}

func (h *Handler) Pass(c *gin.Context) {
	h.swipe(c, false)
}

func (h *Handler) swipe(c *gin.Context, like bool) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	var (
		res SwipeResponse
		err error
	)
	if like {
		res, err = h.service.Like(c.Request.Context(), httpx.UserID(c), targetID)
	} else {
		res, err = h.service.Pass(c.Request.Context(), httpx.UserID(c), targetID)
	}
	if err != nil {
		h.fail(c, "matching.swipe", err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		h.fail(c, "matching.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, http.StatusConflict, "profile_incomplete", "Complétez votre profil (au moins une photo) pour découvrir d'autres membres.", nil)
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Fail(c, http.StatusConflict, "already_swiped", "Vous avez déjà répondu à ce profil.", nil)
	case errors.Is(err, ErrTargetUnavailable):
		httpx.NotFound(c, "Profil indisponible.")
	case errors.Is(err, ErrMatchNotFound):
		httpx.NotFound(c, "Match introuvable.")
	default:
		httpx.Internal(c, op, err)
	}
}
