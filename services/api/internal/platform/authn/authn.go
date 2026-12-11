// Package authn issues and verifies access tokens (JWT HS256) and checks that the
// backing session is still active. It is shared by the HTTP middleware and the realtime gateway.
package authn

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const AccessTokenTTL = 15 * time.Minute

var ErrInvalidToken = errors.New("invalid token")

// Identity is the authenticated principal extracted from a valid access token.
type Identity struct {
	UserID    string
	SessionID string
}

type Claims struct {
	UserID    string `json:"uid"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

// SessionChecker reports whether a session is still active (not revoked, not expired).
type SessionChecker interface {
	IsSessionActive(ctx context.Context, userID, sessionID string) (bool, error)
}

type Authenticator struct {
	secret   []byte
	sessions SessionChecker
	now      func() time.Time
}

func NewAuthenticator(secret []byte, sessions SessionChecker) *Authenticator {
	return &Authenticator{secret: secret, sessions: sessions, now: time.Now}
}

// Sign issues a short-lived HS256 access token bound to a session.
func (a *Authenticator) Sign(userID, sessionID string) (string, error) {
	now := a.now()
	claims := Claims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secret)
}

// Parse validates signature, algorithm, expiration and required claims. It does not hit the database.
func (a *Authenticator) Parse(tokenString string) (Identity, error) {
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return Identity{}, ErrInvalidToken
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return a.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(a.now),
	)
	if err != nil || !token.Valid {
		return Identity{}, ErrInvalidToken
	}
	if strings.TrimSpace(claims.UserID) == "" || strings.TrimSpace(claims.SessionID) == "" || claims.Subject != claims.UserID {
		return Identity{}, ErrInvalidToken
	}
	return Identity{UserID: claims.UserID, SessionID: claims.SessionID}, nil
}

// Verify parses the token and ensures the session has not been revoked (logout, password
// reset, account deletion), so revocation takes effect immediately.
func (a *Authenticator) Verify(ctx context.Context, tokenString string) (Identity, error) {
	identity, err := a.Parse(tokenString)
	if err != nil {
		return Identity{}, err
	}
	if a.sessions == nil {
		return identity, nil
	}
	active, err := a.sessions.IsSessionActive(ctx, identity.UserID, identity.SessionID)
	if err != nil {
		return Identity{}, err
	}
	if !active {
		return Identity{}, ErrInvalidToken
	}
	return identity, nil
}

// SessionActive reports whether a previously authenticated session is still valid.
func (a *Authenticator) SessionActive(ctx context.Context, userID, sessionID string) (bool, error) {
	if a.sessions == nil {
		return true, nil
	}
	return a.sessions.IsSessionActive(ctx, userID, sessionID)
}

// PGSessionChecker checks sessions with a single primary-key lookup.
type PGSessionChecker struct {
	pool *pgxpool.Pool
}

func NewPGSessionChecker(pool *pgxpool.Pool) *PGSessionChecker {
	return &PGSessionChecker{pool: pool}
}

func (c *PGSessionChecker) IsSessionActive(ctx context.Context, userID, sessionID string) (bool, error) {
	var one int
	err := c.pool.QueryRow(ctx, `
		SELECT 1
		FROM sessions
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()
	`, sessionID, userID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
