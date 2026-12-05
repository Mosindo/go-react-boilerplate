package realtime

import (
	"net/http"
	"strings"

	platformrealtime "example.com/api/internal/platform/realtime"
)

type Service struct {
	hub            *platformrealtime.Hub
	tickets        *platformrealtime.TicketStore
	allowedOrigins map[string]struct{}
}

func NewService(hub *platformrealtime.Hub, tickets *platformrealtime.TicketStore, allowedOrigins []string) *Service {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[strings.TrimSpace(o)] = struct{}{}
	}
	return &Service{hub: hub, tickets: tickets, allowedOrigins: allowed}
}

func (s *Service) IssueTicket(userID string) (string, error) {
	return s.tickets.Issue(userID)
}

func (s *Service) Redeem(ticket string) (string, bool) {
	return s.tickets.Redeem(ticket)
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

func (s *Service) Register(userID string) *platformrealtime.Client {
	return s.hub.Register(userID)
}

func (s *Service) Unregister(client *platformrealtime.Client) {
	s.hub.Unregister(client)
}
