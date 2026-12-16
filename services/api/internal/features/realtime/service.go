// Package realtime exposes the WebSocket endpoint. Browsers cannot set an
// Authorization header on WebSocket handshakes, so clients first exchange
// their access token for a 60-second, audience-scoped ticket.
package realtime

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	ticketAudience = "realtime"
	ticketTTL      = 60 * time.Second
)

var ErrInvalidTicket = errors.New("invalid ticket")

type Service struct {
	secret []byte
}

func NewService(secret []byte) *Service {
	return &Service{secret: secret}
}

func (s *Service) IssueTicket(userID, sessionID string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"sid": sessionID,
		"aud": ticketAudience,
		"iat": now.Unix(),
		"exp": now.Add(ticketTTL).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

// VerifyTicket returns the user and session ids carried by a valid ticket.
func (s *Service) VerifyTicket(ticket string) (string, string, error) {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(ticket, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidTicket
		}
		return s.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(ticketAudience),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return "", "", ErrInvalidTicket
	}
	sub, _ := claims.GetSubject()
	sid, _ := claims["sid"].(string)
	if sub == "" || sid == "" {
		return "", "", ErrInvalidTicket
	}
	return sub, sid, nil
}
