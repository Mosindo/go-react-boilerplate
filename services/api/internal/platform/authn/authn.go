// Package authn issues and verifies access tokens. Verification is shared by
// the HTTP middleware and the realtime WebSocket handshake.
package authn

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidToken = errors.New("invalid token")

const issuer = "lueur-api"

type Claims struct {
	UserID    string `json:"uid"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

// SessionChecker reports whether a session is still usable (not revoked,
// not expired, account still present).
type SessionChecker interface {
	IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error)
}

type Verifier struct {
	secret   []byte
	sessions SessionChecker
}

func NewVerifier(secret []byte, sessions SessionChecker) *Verifier {
	return &Verifier{secret: secret, sessions: sessions}
}

// Sign creates an HS256 access token bound to a session.
func Sign(secret []byte, userID, sessionID string, ttl time.Duration, now time.Time) (string, error) {
	claims := Claims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

// Parse validates signature, algorithm, expiration and required claims
// without touching the database.
func (v *Verifier) Parse(tokenString string) (Claims, error) {
	var claims Claims
	token, err := jwt.ParseWithClaims(
		strings.TrimSpace(tokenString),
		&claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method type")
			}
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return v.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(issuer),
		jwt.WithIssuedAt(),
	)
	if err != nil || !token.Valid {
		return Claims{}, ErrInvalidToken
	}
	if strings.TrimSpace(claims.UserID) == "" || strings.TrimSpace(claims.SessionID) == "" || claims.Subject != claims.UserID {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

// Verify parses the token and checks that its session is still active, so
// that logout, password reset and account deletion take effect immediately.
func (v *Verifier) Verify(ctx context.Context, tokenString string) (Claims, error) {
	claims, err := v.Parse(tokenString)
	if err != nil {
		return Claims{}, err
	}
	if v.sessions == nil {
		return claims, nil
	}
	active, err := v.sessions.IsSessionActive(ctx, claims.SessionID, claims.UserID)
	if err != nil {
		return Claims{}, err
	}
	if !active {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

type PGSessionChecker struct {
	pool *pgxpool.Pool
}

func NewPGSessionChecker(pool *pgxpool.Pool) *PGSessionChecker {
	return &PGSessionChecker{pool: pool}
}

func (c *PGSessionChecker) IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error) {
	var active bool
	err := c.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
		)
	`, sessionID, userID).Scan(&active)
	return active, err
}
