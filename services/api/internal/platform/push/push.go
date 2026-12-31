// Package push delivers notifications to phones through the Expo push service,
// which relays them to APNs (iOS) and FCM (Android).
package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const (
	expoEndpoint     = "https://exp.host/--/api/v2/push/send"
	maxBatch         = 100 // Expo limit per request
	maxResponseBytes = 1 << 20
	// timeToLive is how long an unreachable phone may still receive a push.
	timeToLive = 24 * time.Hour
)

var tokenPattern = regexp.MustCompile(`^Expo(nent)?PushToken\[[A-Za-z0-9_-]{1,200}\]$`)

// ValidToken reports whether token looks like an Expo push token.
func ValidToken(token string) bool {
	return tokenPattern.MatchString(token)
}

// Message is what a phone displays. It transits through third parties and
// shows on locked screens: it must never carry names or message contents.
type Message struct {
	Title string
	Body  string
	Data  map[string]string
}

// Sender delivers a message to devices. It returns the tokens that no longer
// exist and must be forgotten.
type Sender interface {
	Send(ctx context.Context, tokens []string, msg Message) (gone []string, err error)
}

// Expo sends through the Expo push service.
type Expo struct {
	endpoint    string
	accessToken string
	client      *http.Client
}

// NewExpo creates a sender. accessToken is only needed when "enhanced push
// security" is enabled on the Expo account; an empty endpoint means Expo's.
func NewExpo(endpoint, accessToken string) *Expo {
	if endpoint == "" {
		endpoint = expoEndpoint
	}
	return &Expo{endpoint: endpoint, accessToken: accessToken, client: &http.Client{Timeout: 10 * time.Second}}
}

type expoMessage struct {
	To        string            `json:"to"`
	Title     string            `json:"title"`
	Body      string            `json:"body"`
	Data      map[string]string `json:"data,omitempty"`
	Sound     string            `json:"sound"`
	Priority  string            `json:"priority"`
	ChannelID string            `json:"channelId"`
	TTL       int               `json:"ttl"`
}

type expoResponse struct {
	// One ticket per message, in the same order.
	Data []struct {
		Status  string `json:"status"`
		Details struct {
			Error string `json:"error"`
		} `json:"details"`
	} `json:"data"`
}

func (e *Expo) Send(ctx context.Context, tokens []string, msg Message) ([]string, error) {
	var gone []string
	for len(tokens) > 0 {
		batch := tokens[:min(maxBatch, len(tokens))]
		tokens = tokens[len(batch):]
		batchGone, err := e.sendBatch(ctx, batch, msg)
		gone = append(gone, batchGone...)
		if err != nil {
			return gone, err
		}
	}
	return gone, nil
}

func (e *Expo) sendBatch(ctx context.Context, tokens []string, msg Message) ([]string, error) {
	messages := make([]expoMessage, len(tokens))
	for i, token := range tokens {
		messages[i] = expoMessage{
			To: token, Title: msg.Title, Body: msg.Body, Data: msg.Data,
			Sound: "default", Priority: "high", ChannelID: "default", TTL: int(timeToLive.Seconds()),
		}
	}
	payload, err := json.Marshal(messages)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if e.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+e.accessToken)
	}
	res, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("push service answered %d", res.StatusCode)
	}
	var out expoResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, maxResponseBytes)).Decode(&out); err != nil {
		return nil, fmt.Errorf("push service answer: %w", err)
	}
	if len(out.Data) != len(tokens) {
		return nil, fmt.Errorf("push service returned %d tickets for %d messages", len(out.Data), len(tokens))
	}

	var gone []string
	var failure error
	for i, ticket := range out.Data {
		switch {
		case ticket.Status == "ok":
		case ticket.Details.Error == "DeviceNotRegistered":
			gone = append(gone, tokens[i])
		default:
			failure = fmt.Errorf("push refused: %q", ticket.Details.Error)
		}
	}
	return gone, failure
}
