package push

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestValidToken(t *testing.T) {
	for token, want := range map[string]bool{
		"ExponentPushToken[abc_DEF-123]":                      true,
		"ExpoPushToken[abc]":                                  true,
		"ExponentPushToken[]":                                 false,
		"ExponentPushToken[a]\n":                              false,
		"https://example.com":                                 false,
		"ExponentPushToken[" + strings.Repeat("a", 201) + "]": false,
	} {
		if got := ValidToken(token); got != want {
			t.Errorf("ValidToken(%q) = %v", token, got)
		}
	}
}

func TestExpoSendsInBatchesAndReportsGoneDevices(t *testing.T) {
	var sizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("missing access token")
		}
		var messages []expoMessage
		if err := json.NewDecoder(r.Body).Decode(&messages); err != nil {
			t.Error(err)
		}
		sizes = append(sizes, len(messages))
		tickets := make([]string, len(messages))
		for i, m := range messages {
			tickets[i] = `{"status":"ok","id":"x"}`
			if m.To == "t105" {
				tickets[i] = `{"status":"error","message":"gone","details":{"error":"DeviceNotRegistered"}}`
			}
		}
		fmt.Fprintf(w, `{"data":[%s]}`, strings.Join(tickets, ","))
	}))
	defer srv.Close()

	tokens := make([]string, 120)
	for i := range tokens {
		tokens[i] = fmt.Sprintf("t%d", i)
	}
	gone, err := NewExpo(srv.URL, "secret").Send(context.Background(), tokens, Message{Title: "T", Body: "B"})
	if err != nil || !slices.Equal(gone, []string{"t105"}) || !slices.Equal(sizes, []int{100, 20}) {
		t.Fatalf("gone=%v sizes=%v err=%v", gone, sizes, err)
	}
}

func TestExpoReportsFailures(t *testing.T) {
	for name, answer := range map[string]struct {
		status int
		body   string
	}{
		"server error":   {500, `{}`},
		"not json":       {200, `<html>`},
		"missing ticket": {200, `{"data":[]}`},
		"refused":        {200, `{"data":[{"status":"error","details":{"error":"InvalidCredentials"}}]}`},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(answer.status)
			fmt.Fprint(w, answer.body)
		}))
		gone, err := NewExpo(srv.URL, "").Send(context.Background(), []string{"t"}, Message{})
		srv.Close()
		if err == nil || len(gone) != 0 {
			t.Errorf("%s: gone=%v err=%v", name, gone, err)
		}
	}
}
