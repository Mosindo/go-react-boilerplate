package notifications

import (
	"context"
	"log"
	"sync"
	"time"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/push"
)

const (
	pushTimeout     = 20 * time.Second
	maxActivePushes = 16
)

var ErrInvalidPushToken = apperr.Validation("invalid_push_token", "token must be an Expo push token")

// pusher sends pushes in the background: a slow push service must never delay
// a swipe or a message. Its zero value (no sender) does nothing.
type pusher struct {
	sender  push.Sender
	slots   chan struct{}
	pending sync.WaitGroup
}

// RegisterPushToken remembers the device behind a session.
func (s *Service) RegisterPushToken(ctx context.Context, sessionID, token string) error {
	if !push.ValidToken(token) {
		return ErrInvalidPushToken
	}
	if s.push.sender == nil {
		return nil // keep no data we have no use for
	}
	return s.repo.SavePushToken(ctx, sessionID, token)
}

// Push alerts the phones of a user after delay. relevant (optional) is checked
// at that moment and cancels the push when it returns false.
func (s *Service) Push(userID string, msg push.Message, delay time.Duration, relevant func(context.Context) (bool, error)) {
	if s.push.sender == nil {
		return
	}
	s.push.pending.Add(1)
	go func() {
		defer s.push.pending.Done()
		time.Sleep(delay)
		ctx, cancel := context.WithTimeout(context.Background(), pushTimeout)
		defer cancel()
		select {
		case s.push.slots <- struct{}{}:
			defer func() { <-s.push.slots }()
		case <-ctx.Done():
			log.Print(`{"event":"push_dropped","reason":"too many pending pushes"}`)
			return
		}
		if err := s.deliver(ctx, userID, msg, relevant); err != nil {
			log.Printf(`{"event":"push_failed","error":%q}`, err.Error())
		}
	}()
}

func (s *Service) deliver(ctx context.Context, userID string, msg push.Message, relevant func(context.Context) (bool, error)) error {
	if relevant != nil {
		if ok, err := relevant(ctx); err != nil || !ok {
			return err
		}
	}
	tokens, err := s.repo.PushTokens(ctx, userID)
	if err != nil || len(tokens) == 0 {
		return err
	}
	gone, sendErr := s.push.sender.Send(ctx, tokens, msg)
	if len(gone) > 0 {
		if err := s.repo.DeletePushTokens(ctx, gone); err != nil {
			return err
		}
	}
	return sendErr
}

// WaitForPushes blocks until pending pushes are sent or have timed out. Call
// it once the HTTP server no longer accepts requests.
func (s *Service) WaitForPushes() {
	s.push.pending.Wait()
}
