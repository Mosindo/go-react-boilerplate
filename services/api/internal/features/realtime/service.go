package realtime

import (
	"context"
	"net/http"
	"strings"

	platformrealtime "example.com/api/internal/platform/realtime"
)

// SessionChecker confirms a session is still active (not logged out/revoked).
type SessionChecker interface {
	IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error)
}

type Service struct {
	sessions       SessionChecker
	hub            *platformrealtime.Hub
	tickets        *platformrealtime.TicketStore
	allowedOrigins map[string]struct{}
}

func NewService(sessions SessionChecker, hub *platformrealtime.Hub, tickets *platformrealtime.TicketStore, allowedOrigins []string) *Service {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[strings.TrimSpace(o)] = struct{}{}
	}
	return &Service{sessions: sessions, hub: hub, tickets: tickets, allowedOrigins: allowed}
}

func (s *Service) IssueTicket(userID, sessionID string) (string, error) {
	return s.tickets.Issue(userID, sessionID)
}

func (s *Service) Redeem(ticket string) (string, string, bool) {
	return s.tickets.Redeem(ticket)
}

// StillActive is checked on every ping so a revoked session cannot keep a
// socket open (defence in depth on top of explicit disconnects).
func (s *Service) StillActive(ctx context.Context, client *platformrealtime.Client) bool {
	active, err := s.sessions.IsSessionActive(ctx, client.SessionID, client.UserID)
	return err == nil && active
}

// CheckOrigin: native apps send no Origin header. Browsers must come from an
// allowed origin when ALLOWED_ORIGINS is configured.
func (s *Service) CheckOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || len(s.allowedOrigins) == 0 {
		return true
	}
	_, ok := s.allowedOrigins[origin]
	return ok
}

func (s *Service) Register(userID, sessionID string) *platformrealtime.Client {
	return s.hub.Register(userID, sessionID)
}

func (s *Service) Unregister(client *platformrealtime.Client) {
	s.hub.Unregister(client)
}
