package middleware

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/platform/authn"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// RequireUser authenticates the request with a Bearer access token and an active session.
func RequireUser(authenticator *authn.Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, httpx.ErrorBody{Error: "missing token", Code: "unauthorized"})
			return
		}

		identity, err := authenticator.Verify(c.Request.Context(), tokenString)
		if err != nil {
			if errors.Is(err, authn.ErrInvalidToken) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, httpx.ErrorBody{Error: "invalid token", Code: "unauthorized"})
				return
			}
			httpx.Fail(c, "auth.verify", err)
			return
		}

		c.Set(httpx.ContextUserID, identity.UserID)
		c.Set(httpx.ContextSessionID, identity.SessionID)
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
