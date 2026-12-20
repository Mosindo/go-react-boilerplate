package middleware

import (
	"net/http"
	"strings"

	"example.com/api/internal/platform/authtoken"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// RequireUser rejects requests without a valid HS256 access token and stores
// the user and session ids in the gin context.
func RequireUser(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := authtoken.Parse(secret, bearerToken(c.GetHeader("Authorization")))
		if err != nil {
			httpx.Fail(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "Your session is no longer valid. Please sign in again.")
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
