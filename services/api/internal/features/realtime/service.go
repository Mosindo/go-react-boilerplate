// Package realtime exposes the WebSocket endpoint backed by platform/realtime.Hub.
package realtime

import (
	"errors"
	"net/http"
	"time"

	"example.com/api/internal/platform/apperr"
	rt "example.com/api/internal/platform/realtime"
)

var ErrInvalidTicket = apperr.Unauthorized("invalid_ticket", "Ticket temps réel invalide ou expiré.")

type Service struct {
	hub *rt.Hub
}

func NewService(hub *rt.Hub) *Service {
	return &Service{hub: hub}
}

func (s *Service) IssueTicket(userID string) (TicketResponse, error) {
	ticket, expiresAt, err := s.hub.IssueTicket(userID)
	if errors.Is(err, rt.ErrTooManyTickets) {
		return TicketResponse{}, apperr.New(http.StatusTooManyRequests, "rate_limited", "Trop de connexions en attente. Réessayez dans une minute.")
	}
	if err != nil {
		return TicketResponse{}, err
	}
	return TicketResponse{Ticket: ticket, ExpiresAt: expiresAt}, nil
}

func (s *Service) Redeem(ticket string) (string, error) {
	userID, ok := s.hub.RedeemTicket(ticket)
	if !ok {
		return "", ErrInvalidTicket
	}
	return userID, nil
}

func (s *Service) Register(userID string) *rt.Client { return s.hub.Register(userID) }
func (s *Service) Unregister(c *rt.Client)           { s.hub.Unregister(c) }

const (
	writeTimeout = 10 * time.Second
	pongTimeout  = 60 * time.Second
	pingInterval = 25 * time.Second
	maxReadBytes = 512
)
