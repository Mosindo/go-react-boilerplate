package middleware

import (
	"context"
	"net/http"
	"strings"

	"example.com/api/internal/platform/authtoken"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// SessionChecker confirms that the session referenced by an access token is
// still active, so logout, password reset and account deletion take effect
// immediately instead of waiting for the access token to expire.
type SessionChecker interface {
	IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error)
}

func RequireUser(secret []byte, sessions SessionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "missing token")
			return
		}

		claims, err := authtoken.Parse(secret, tokenString, authtoken.PurposeAccess)
		if err != nil {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "invalid token")
			return
		}

		active, err := sessions.IsSessionActive(c.Request.Context(), claims.SessionID, claims.UserID)
		if err != nil {
			httpx.Error(c, http.StatusServiceUnavailable, "unavailable", "could not verify session")
			return
		}
		if !active {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "session expired")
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
