package middleware

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/platform/authn"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// RequireUser authenticates the request with a Bearer access token whose
// session must still be active.
func RequireUser(verifier *authn.Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			httpx.Fail(c, http.StatusUnauthorized, "missing_token", "missing token")
			return
		}

		claims, err := verifier.Verify(c.Request.Context(), tokenString)
		if err != nil {
			if !errors.Is(err, authn.ErrInvalidToken) {
				logger.LogHandlerError(c, "auth.verify", http.StatusUnauthorized, err)
			}
			httpx.Fail(c, http.StatusUnauthorized, "invalid_token", "invalid token")
			return
		}

		c.Set(httpx.ContextUserID, claims.UserID)
		c.Set(httpx.ContextSessionID, claims.SessionID)
		c.Next()
	}
}

func bearerToken(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
