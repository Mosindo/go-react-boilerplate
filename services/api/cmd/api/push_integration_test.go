package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeExpo stands in for the Expo push service.
type fakeExpo struct {
	srv  *httptest.Server
	mu   sync.Mutex
	sent []sentPush
	gone string // token reported as no longer registered
}

type sentPush struct {
	To    string            `json:"to"`
	Title string            `json:"title"`
	Body  string            `json:"body"`
	Data  map[string]string `json:"data"`
}

func newFakeExpo(t *testing.T) *fakeExpo {
	f := &fakeExpo{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var messages []sentPush
		if err := json.NewDecoder(r.Body).Decode(&messages); err != nil {
			t.Errorf("push payload: %v", err)
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		tickets := make([]string, len(messages))
		for i, m := range messages {
			tickets[i] = `{"status":"ok","id":"ticket"}`
			if m.To == f.gone {
				tickets[i] = `{"status":"error","details":{"error":"DeviceNotRegistered"}}`
			}
		}
		f.sent = append(f.sent, messages...)
		fmt.Fprintf(w, `{"data":[%s]}`, strings.Join(tickets, ","))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// take returns the pushes sent since the last call.
func (e *env) takePushes() []sentPush {
	e.waitForPushes()
	e.push.mu.Lock()
	defer e.push.mu.Unlock()
	sent := e.push.sent
	e.push.sent = nil
	return sent
}

func (e *env) registerPhone(u user, name string) string {
	e.t.Helper()
	token := "ExponentPushToken[" + name + "]"
	e.expect(e.do("PUT", "/me/push-token", u.Access, map[string]string{"token": token}), 204, "push token "+name)
	return token
}

func TestPhonePushes(t *testing.T) {
	e := setup(t)
	a, b := e.register("pusha"), e.register("pushb")
	e.onboard(a, "Adèle", "woman", []string{"man"}, nil)
	e.onboard(b, "Bruno", "man", []string{"woman"}, nil)

	e.expect(e.do("PUT", "/me/push-token", "", map[string]string{"token": "ExponentPushToken[x]"}), 401, "anonymous")
	e.expect(e.do("PUT", "/me/push-token", a.Access, map[string]string{"token": "https://evil.test"}), 400, "malformed token")
	phoneA, phoneB := e.registerPhone(a, "it-a"), e.registerPhone(b, "it-b")
	e.registerPhone(a, "it-a") // every launch registers again

	expect := func(step, to, kind string) sentPush {
		t.Helper()
		sent := e.takePushes()
		if len(sent) != 1 || sent[0].To != to || sent[0].Data["type"] != kind {
			t.Fatalf("%s: unexpected pushes %+v", step, sent)
		}
		// Pushes cross third parties and show on locked screens.
		if text := fmt.Sprint(sent[0]); strings.Contains(text, "Adèle") || strings.Contains(text, "Bruno") || strings.Contains(text, "secret") {
			t.Fatalf("%s: push reveals personal data: %s", step, text)
		}
		return sent[0]
	}
	expectNone := func(step string) {
		t.Helper()
		if sent := e.takePushes(); len(sent) != 0 {
			t.Fatalf("%s: unexpected pushes %+v", step, sent)
		}
	}

	e.swipe(a, b.ID, "like")
	expect("like", phoneB, "like.received")
	match := e.swipe(b, a.ID, "like").Match
	if got := expect("match", phoneA, "match.new"); got.Data["conversationId"] != match.ConversationID {
		t.Fatalf("match push does not open the conversation: %+v", got)
	}

	thread := "/conversations/" + match.ConversationID
	send := func(from user) {
		t.Helper()
		e.expect(e.do("POST", thread+"/messages", from.Access, map[string]string{"body": "un secret"}), 201, "message")
	}
	send(a)
	send(a)
	if got := expect("two messages in a row alert once", phoneB, "message.new"); got.Data["conversationId"] != match.ConversationID {
		t.Fatalf("message push does not open the conversation: %+v", got)
	}
	send(a)
	expectNone("previous message still unread")
	e.expect(e.do("POST", thread+"/read", b.Access, nil), 204, "read")
	send(a)
	e.expect(e.do("POST", thread+"/read", b.Access, nil), 204, "read")
	expectNone("message read at once on another device")
	send(a)
	expect("message after a read", phoneB, "message.new")

	// A device Expo no longer knows is forgotten.
	e.push.gone = phoneA
	send(b)
	expect("unknown device", phoneA, "message.new")
	e.expect(e.do("POST", thread+"/read", a.Access, nil), 204, "read")
	send(b)
	expectNone("forgotten device")

	// The phone changes hands: it follows the last account signed in.
	e.expect(e.do("POST", thread+"/read", b.Access, nil), 204, "read")
	c := e.register("pushc")
	e.registerPhone(c, "it-b")
	send(a)
	expectNone("phone now used by another account")

	// Signing out silences the phone.
	e.expect(e.do("POST", thread+"/read", b.Access, nil), 204, "read")
	e.registerPhone(b, "it-b")
	e.expect(e.do("POST", "/auth/logout", "", map[string]string{"refreshToken": b.Refresh}), 204, "logout")
	send(a)
	expectNone("signed out")
}
