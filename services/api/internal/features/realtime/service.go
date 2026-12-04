package realtime

import (
	"context"

	"example.com/api/internal/platform/middleware"
	platformrt "example.com/api/internal/platform/realtime"
)

const maxConnectionsPerUser = 5

// Service authenticates sockets and manages hub membership.
type Service struct {
	hub       *platformrt.Hub
	jwtSecret []byte
	sessions  middleware.SessionValidator
}

func NewService(hub *platformrt.Hub, jwtSecret []byte, sessions middleware.SessionValidator) *Service {
	return &Service{hub: hub, jwtSecret: jwtSecret, sessions: sessions}
}

func (s *Service) Authenticate(ctx context.Context, token string) (middleware.Identity, error) {
	return middleware.Authenticate(ctx, s.jwtSecret, s.sessions, token)
}

// StillValid re-checks the session of a long-lived connection.
func (s *Service) StillValid(ctx context.Context, identity middleware.Identity) bool {
	return s.sessions.ValidateSession(ctx, identity.UserID, identity.SessionID) == nil
}

func (s *Service) Join(userID string) (*platformrt.Client, bool) {
	if s.hub.ConnectionCount(userID) >= maxConnectionsPerUser {
		return nil, false
	}
	client := platformrt.NewClient(userID, 64)
	s.hub.Register(client)
	return client, true
}

func (s *Service) Leave(client *platformrt.Client) {
	s.hub.Unregister(client)
}
