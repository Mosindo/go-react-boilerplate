package realtime

import (
	"example.com/api/internal/platform/realtime"
)

type Service struct {
	hub     *realtime.Hub
	tickets *realtime.Tickets
}

func NewService(hub *realtime.Hub, tickets *realtime.Tickets) *Service {
	return &Service{hub: hub, tickets: tickets}
}

func (s *Service) IssueTicket(userID string) (TicketResponse, error) {
	t, err := s.tickets.Issue(userID)
	if err != nil {
		return TicketResponse{}, err
	}
	return TicketResponse{Ticket: t, ExpiresIn: int(s.tickets.TTL().Seconds())}, nil
}

func (s *Service) Redeem(ticket string) (string, bool) {
	return s.tickets.Redeem(ticket)
}

func (s *Service) Hub() *realtime.Hub {
	return s.hub
}
