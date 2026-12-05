package discovery

import (
	"net/http"
	"strings"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

var errInvalidExclude = platformerrors.Invalid("invalid_exclude", "exclude must be a comma separated list of at most 30 ids")

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Candidates(c *gin.Context) {
	limit, ok := httpx.QueryLimit(c, DefaultBatch, MaxBatch)
	if !ok {
		return
	}
	exclude, err := parseExclude(c.Query("exclude"))
	if err != nil {
		httpx.Fail(c, "discovery.candidates", err)
		return
	}
	cards, err := h.service.Candidates(c.Request.Context(), httpx.UserID(c), exclude, limit)
	if err != nil {
		httpx.Fail(c, "discovery.candidates", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, CandidatesResponse{Candidates: cards})
}

func parseExclude(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > MaxExcludedIDs {
		return nil, errInvalidExclude
	}
	ids := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if !httpx.IsUUID(p) {
			return nil, errInvalidExclude
		}
		ids = append(ids, strings.ToLower(p))
	}
	return ids, nil
}
