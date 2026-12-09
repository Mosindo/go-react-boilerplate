package middleware

import (
	"context"
	"net/http"
	"strings"

	"example.com/api/internal/platform/authtoken"
	"github.com/gin-gonic/gin"
)

// SessionValidator reports whether the session behind an access token is
// still active (not revoked by logout, password reset or account deletion).
type SessionValidator func(ctx context.Context, userID, sessionID string) (bool, error)

// RequireUser authenticates the request with a Bearer access token, checks
// that its session is still active and stores the user and session ids in
// the Gin context.
func RequireUser(secret []byte, sessionActive SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c.GetHeader("Authorization"))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentification requise", "code": "missing_token"})
			return
		}
		claims, err := authtoken.Verify(secret, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session invalide ou expirée", "code": "invalid_token"})
			return
		}
		active, err := sessionActive(c.Request.Context(), claims.UserID, claims.SessionID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "service momentanément indisponible", "code": "unavailable"})
			return
		}
		if !active {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session invalide ou expirée", "code": "invalid_token"})
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("sessionID", claims.SessionID)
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
