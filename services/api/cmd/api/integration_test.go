package main

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// isolatedSpot returns coordinates in a random remote area so that each test
// only "sees" its own users through the distance filter.
func isolatedSpot() (float64, float64) {
	return -60 + rand.Float64()*20, -170 + rand.Float64()*60
}

func TestHealth(t *testing.T) {
	env := newTestEnv(t)
	resp := env.expect(env.do(http.MethodGet, "/health", nil, ""), http.StatusOK)
	if !strings.Contains(string(resp.Body), `"ok"`) {
		t.Fatalf("unexpected body %s", resp.Body)
	}
}

func TestAuthLifecycle(t *testing.T) {
	env := newTestEnv(t)
	email := env.newEmail("auth")

	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "short"}, ""), http.StatusBadRequest)
	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "onlyletters"}, ""), http.StatusBadRequest)

	var s session
	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": "password123"}, ""), http.StatusCreated).decode(t, &s)
	if s.User.Email != email {
		t.Fatalf("email must be normalized, got %q", s.User.Email)
	}
	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "password123"}, ""), http.StatusConflict)

	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": email, "password": "wrongpass1"}, ""), http.StatusUnauthorized)
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@it.test", "password": "wrongpass1"}, ""), http.StatusUnauthorized)
	var login session
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": email, "password": "password123"}, ""), http.StatusOK).decode(t, &login)

	var me struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	env.expect(env.do(http.MethodGet, "/me", nil, login.AccessToken), http.StatusOK).decode(t, &me)
	if me.ID != s.User.ID {
		t.Fatal("me must return the logged in user")
	}

	// Refresh rotates the token: the old refresh token cannot be replayed.
	var refreshed session
	env.expect(env.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, ""), http.StatusOK).decode(t, &refreshed)
	env.expect(env.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, ""), http.StatusUnauthorized)

	// Logout revokes the session: its access token stops working immediately.
	env.expect(env.do(http.MethodPost, "/auth/logout", map[string]string{"refreshToken": refreshed.RefreshToken}, ""), http.StatusNoContent)
	env.expect(env.do(http.MethodGet, "/me", nil, refreshed.AccessToken), http.StatusUnauthorized)
	// Other sessions are unaffected.
	env.expect(env.do(http.MethodGet, "/me", nil, s.AccessToken), http.StatusOK)
}

func TestProtectedRoutesRequireAuth(t *testing.T) {
	env := newTestEnv(t)
	routes := [][2]string{
		{http.MethodGet, "/me"}, {http.MethodGet, "/me/profile"}, {http.MethodGet, "/discovery/candidates"},
		{http.MethodPost, "/discovery/swipes"}, {http.MethodGet, "/matches"}, {http.MethodGet, "/notifications"},
		{http.MethodPost, "/blocks"}, {http.MethodPost, "/reports"}, {http.MethodPost, "/me/photos"},
		{http.MethodDelete, "/me"}, {http.MethodPost, "/realtime/ticket"}, {http.MethodGet, "/interests"},
	}
	for _, r := range routes {
		if resp := env.do(r[0], r[1], nil, ""); resp.Status != http.StatusUnauthorized {
			t.Errorf("%s %s: expected 401, got %d", r[0], r[1], resp.Status)
		}
		if resp := env.do(r[0], r[1], nil, "not-a-jwt"); resp.Status != http.StatusUnauthorized {
			t.Errorf("%s %s with garbage token: expected 401, got %d", r[0], r[1], resp.Status)
		}
	}
}

func TestPasswordReset(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("reset")

	// Unknown e-mails get the same answer (no account enumeration).
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": "unknown@it.test"}, ""), http.StatusAccepted)
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": s.User.Email}, ""), http.StatusAccepted)
	code := env.mailer.codeFor(t, s.User.Email)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	env.expect(env.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": s.User.Email, "code": wrong, "newPassword": "newpassword1"}, ""), http.StatusBadRequest)
	env.expect(env.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": s.User.Email, "code": code, "newPassword": "newpassword1"}, ""), http.StatusNoContent)
	// Code is single use, old sessions are revoked, the new password works.
	env.expect(env.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": s.User.Email, "code": code, "newPassword": "another1pass"}, ""), http.StatusBadRequest)
	env.expect(env.do(http.MethodGet, "/me", nil, s.AccessToken), http.StatusUnauthorized)
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": s.User.Email, "password": "password123"}, ""), http.StatusUnauthorized)
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": s.User.Email, "password": "newpassword1"}, ""), http.StatusOK)
}

func TestPasswordResetLocksAfterTooManyAttempts(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("lock")
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": s.User.Email}, ""), http.StatusAccepted)
	code := env.mailer.codeFor(t, s.User.Email)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		env.expect(env.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": s.User.Email, "code": wrong, "newPassword": "newpassword1"}, ""), http.StatusBadRequest)
	}
	env.expect(env.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": s.User.Email, "code": code, "newPassword": "newpassword1"}, ""), http.StatusBadRequest)

	// Asking again right away does not send a new code (per-account cooldown).
	delete(env.mailer.sent, s.User.Email)
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": s.User.Email}, ""), http.StatusAccepted)
	if _, sent := env.mailer.sent[s.User.Email]; sent {
		t.Fatal("a second code must not be sent within the cooldown")
	}
}

func TestProfileOnboardingAndPrivacy(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("profile")

	var p struct {
		IsComplete bool     `json:"isComplete"`
		Missing    []string `json:"missing"`
		Photos     []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"photos"`
		Age *int `json:"age"`
	}
	env.expect(env.do(http.MethodGet, "/me/profile", nil, s.AccessToken), http.StatusOK).decode(t, &p)
	if p.IsComplete || len(p.Missing) != 4 {
		t.Fatalf("new profile must be incomplete: %+v", p)
	}

	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	resp := env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Jo", "birthdate": minor, "gender": "man"}, s.AccessToken), http.StatusBadRequest)
	if !strings.Contains(string(resp.Body), "underage") {
		t.Fatalf("expected underage code, got %s", resp.Body)
	}
	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Jo", "birthdate": "1990-05-04", "gender": "robot"}, s.AccessToken), http.StatusBadRequest)
	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Jo", "birthdate": "1990-05-04", "gender": "man", "heightCm": 182, "relationshipGoal": "long_term"}, s.AccessToken), http.StatusOK)

	var catalog struct {
		Interests []struct {
			ID int `json:"id"`
		} `json:"interests"`
	}
	env.expect(env.do(http.MethodGet, "/interests", nil, s.AccessToken), http.StatusOK).decode(t, &catalog)
	if len(catalog.Interests) < 10 {
		t.Fatal("interest catalog should be seeded")
	}
	env.expect(env.do(http.MethodPut, "/me/interests", map[string]any{"interestIds": []int{catalog.Interests[0].ID, 32000}}, s.AccessToken), http.StatusBadRequest)
	env.expect(env.do(http.MethodPut, "/me/interests", map[string]any{"interestIds": []int{catalog.Interests[0].ID, catalog.Interests[1].ID}}, s.AccessToken), http.StatusOK)

	// Photos: validation, upload, ordering, replacement, deletion, limit.
	env.expect(env.upload(http.MethodPost, "/me/photos", s.AccessToken, []byte("GIF89a not really")), http.StatusUnsupportedMediaType)
	env.expect(env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(t, 120, 120)), http.StatusBadRequest)
	for i := 0; i < 6; i++ {
		env.expect(env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(t, 300+i, 400)), http.StatusCreated)
	}
	env.expect(env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(t, 300, 400)), http.StatusConflict)
	env.expect(env.do(http.MethodGet, "/me/profile", nil, s.AccessToken), http.StatusOK).decode(t, &p)
	if !p.IsComplete || len(p.Photos) != 6 || p.Age == nil {
		t.Fatalf("profile must be complete with 6 photos: %+v", p)
	}

	ids := []string{}
	for i := len(p.Photos) - 1; i >= 0; i-- {
		ids = append(ids, p.Photos[i].ID)
	}
	var photos struct {
		Photos []struct {
			ID string `json:"id"`
		} `json:"photos"`
	}
	env.expect(env.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids}, s.AccessToken), http.StatusOK).decode(t, &photos)
	if photos.Photos[0].ID != ids[0] {
		t.Fatal("reorder must change the primary photo")
	}
	env.expect(env.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids[:2]}, s.AccessToken), http.StatusBadRequest)

	env.expect(env.upload(http.MethodPut, "/me/photos/"+ids[0], s.AccessToken, testPNG(t, 500, 500)), http.StatusOK).decode(t, &photos)
	if photos.Photos[0].ID == ids[0] || len(photos.Photos) != 6 {
		t.Fatal("replace must keep the slot and issue a new id")
	}
	env.expect(env.do(http.MethodDelete, "/me/photos/"+photos.Photos[0].ID, nil, s.AccessToken), http.StatusOK).decode(t, &photos)
	if len(photos.Photos) != 5 {
		t.Fatal("delete must remove the photo")
	}
	files, _ := filepath.Glob(filepath.Join(env.uploadDir, "photos", s.User.ID, "*.jpg"))
	if len(files) != 5 {
		t.Fatalf("storage must hold exactly the 5 remaining photos, found %d", len(files))
	}

	// Another user cannot delete my photo.
	other := env.register("other")
	env.expect(env.do(http.MethodDelete, "/me/photos/"+photos.Photos[0].ID, nil, other.AccessToken), http.StatusNotFound)

	env.expect(env.do(http.MethodPut, "/me/location", map[string]float64{"latitude": 95, "longitude": 0}, s.AccessToken), http.StatusBadRequest)
	env.expect(env.do(http.MethodPut, "/me/location", map[string]float64{"latitude": 48.856613, "longitude": 2.352222}, s.AccessToken), http.StatusNoContent)
	var lat, lng float64
	if err := env.pool.QueryRow(context.Background(), `SELECT approx_lat, approx_lng FROM profiles WHERE user_id = $1`, s.User.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("location must be stored coarsened, got %v,%v", lat, lng)
	}
	env.expect(env.do(http.MethodPut, "/me/privacy", map[string]bool{"isVisible": false, "showDistance": false}, s.AccessToken), http.StatusNoContent)
}

func TestMediaURLsAreSignedAndExpire(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()
	s := env.onboard("media", profileInput{name: "Mia", birthdate: "1994-01-01", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	var p struct {
		Photos []struct {
			URL string `json:"url"`
		} `json:"photos"`
	}
	env.expect(env.do(http.MethodGet, "/me/profile", nil, s.AccessToken), http.StatusOK).decode(t, &p)
	url := p.Photos[0].URL
	resp := env.expect(env.do(http.MethodGet, url, nil, ""), http.StatusOK)
	if resp.Header.Get("Content-Type") != "image/jpeg" || len(resp.Body) < 100 {
		t.Fatal("photo must be served as JPEG")
	}
	if !strings.HasPrefix(resp.Header.Get("Cache-Control"), "private") {
		t.Fatal("photos must not be cached by shared caches")
	}
	env.expect(env.do(http.MethodGet, url+"x", nil, ""), http.StatusForbidden)
	env.expect(env.do(http.MethodGet, pathOnly(url), nil, ""), http.StatusForbidden)
	env.expect(env.do(http.MethodGet, pathOnly(url)+"?exp=1&sig=abc", nil, ""), http.StatusForbidden)
}

func TestDiscoveryMatchChatFlow(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()

	incomplete := env.register("incomplete")
	env.expect(env.do(http.MethodGet, "/discovery/candidates", nil, incomplete.AccessToken), http.StatusConflict)

	alice := env.onboard("alice", profileInput{name: "Alice", birthdate: "1995-04-12", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng, interests: []int{1, 2, 3}})
	bob := env.onboard("bob", profileInput{name: "Bob", birthdate: "1993-08-30", gender: "man", interestedIn: []string{"woman"}, lat: lat + 0.05, lng: lng, interests: []int{2, 3, 4}})
	carol := env.onboard("carol", profileInput{name: "Carol", birthdate: "1990-01-20", gender: "woman", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	far := env.onboard("far", profileInput{name: "Faraway", birthdate: "1992-02-02", gender: "man", interestedIn: []string{"woman"}, lat: lat + 10, lng: lng})

	aliceWS := env.hub.Subscribe(alice.User.ID)
	bobWS := env.hub.Subscribe(bob.User.ID)
	defer env.hub.Unsubscribe(alice.User.ID, aliceWS)
	defer env.hub.Unsubscribe(bob.User.ID, bobWS)

	// Mutual preferences and distance are enforced.
	aliceSees := candidateIDs(t, env, alice.AccessToken)
	if !contains(aliceSees, bob.User.ID) || contains(aliceSees, carol.User.ID) || contains(aliceSees, far.User.ID) || contains(aliceSees, alice.User.ID) {
		t.Fatalf("unexpected candidates for alice: %v", aliceSees)
	}
	if contains(candidateIDs(t, env, carol.AccessToken), bob.User.ID) {
		t.Fatal("carol is only interested in women")
	}

	// The public card exposes an approximate distance but never coordinates/e-mail/birthdate.
	resp := env.expect(env.do(http.MethodGet, "/profiles/"+bob.User.ID, nil, alice.AccessToken), http.StatusOK)
	var card map[string]any
	resp.decode(t, &card)
	for _, forbidden := range []string{"email", "birthdate", "approxLat", "latitude", "lat"} {
		if _, ok := card[forbidden]; ok {
			t.Fatalf("card must not expose %q", forbidden)
		}
	}
	if d, ok := card["distanceKm"].(float64); !ok || d < 5 || d > 6 {
		t.Fatalf("expected ~6km approximate distance, got %v", card["distanceKm"])
	}
	if shared, _ := card["sharedInterestIds"].([]any); len(shared) != 2 {
		t.Fatalf("expected 2 shared interests, got %v", card["sharedInterestIds"])
	}

	// Validation of swipes.
	env.expect(swipe(env, alice.AccessToken, alice.User.ID, "like"), http.StatusBadRequest)
	env.expect(swipe(env, alice.AccessToken, bob.User.ID, "superlike"), http.StatusBadRequest)
	env.expect(swipe(env, alice.AccessToken, "00000000-0000-0000-0000-000000000000", "like"), http.StatusNotFound)

	// Alice likes Bob: no match yet, no duplicate like, Bob leaves her deck.
	var sw struct {
		Matched bool `json:"matched"`
		Match   *struct {
			ID   string `json:"id"`
			User struct {
				FirstName string `json:"firstName"`
			} `json:"user"`
		} `json:"match"`
	}
	env.expect(swipe(env, alice.AccessToken, bob.User.ID, "like"), http.StatusOK).decode(t, &sw)
	if sw.Matched {
		t.Fatal("one-sided like must not match")
	}
	env.expect(swipe(env, alice.AccessToken, bob.User.ID, "like"), http.StatusConflict)
	env.expect(swipe(env, alice.AccessToken, bob.User.ID, "pass"), http.StatusConflict)
	if contains(candidateIDs(t, env, alice.AccessToken), bob.User.ID) {
		t.Fatal("already swiped profiles must not reappear")
	}

	// Bob likes Alice back: it's a match, both get realtime events + notifications.
	if ids := candidateIDs(t, env, bob.AccessToken); len(ids) == 0 || ids[0] != alice.User.ID {
		t.Fatalf("someone who liked you should rank first, got %v", ids)
	}
	env.expect(swipe(env, bob.AccessToken, alice.User.ID, "like"), http.StatusCreated).decode(t, &sw)
	if !sw.Matched || sw.Match == nil || sw.Match.User.FirstName != "Alice" {
		t.Fatalf("expected a match with Alice, got %+v", sw)
	}
	matchID := sw.Match.ID
	var matchCount int
	_ = env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE id = $1`, matchID).Scan(&matchCount)
	if matchCount != 1 {
		t.Fatal("exactly one match row expected")
	}
	if ev := drain(aliceWS); !contains(ev, "match.new") || !contains(ev, "notification.new") {
		t.Fatalf("alice must be told about the match in realtime, got %v", ev)
	}
	if ev := drain(bobWS); !contains(ev, "match.new") {
		t.Fatalf("bob must be told about the match in realtime, got %v", ev)
	}
	var notif struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
	}
	env.expect(env.do(http.MethodGet, "/notifications", nil, alice.AccessToken), http.StatusOK).decode(t, &notif)
	if len(notif.Notifications) != 1 || notif.Notifications[0].Type != "match" {
		t.Fatalf("expected one match notification, got %+v", notif)
	}

	// Chat.
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "   "}, alice.AccessToken), http.StatusBadRequest)
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": strings.Repeat("a", 2001)}, alice.AccessToken), http.StatusBadRequest)
	var msg struct {
		ID        string    `json:"id"`
		Body      string    `json:"body"`
		CreatedAt time.Time `json:"createdAt"`
	}
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "  Hi Bob! 👋 "}, alice.AccessToken), http.StatusCreated).decode(t, &msg)
	if msg.Body != "Hi Bob! 👋" {
		t.Fatalf("message must be trimmed, got %q", msg.Body)
	}
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "Are you free on Saturday?"}, alice.AccessToken), http.StatusCreated)
	if ev := drain(bobWS); !contains(ev, "message.new") || !contains(ev, "notification.new") {
		t.Fatalf("bob must receive the message in realtime, got %v", ev)
	}

	var matches struct {
		Matches []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			LastMessage *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
			User struct {
				FirstName string  `json:"firstName"`
				PhotoURL  *string `json:"photoUrl"`
			} `json:"user"`
		} `json:"matches"`
	}
	env.expect(env.do(http.MethodGet, "/matches", nil, bob.AccessToken), http.StatusOK).decode(t, &matches)
	if len(matches.Matches) != 1 || matches.Matches[0].UnreadCount != 2 || matches.Matches[0].LastMessage.Body != "Are you free on Saturday?" || matches.Matches[0].User.PhotoURL == nil {
		t.Fatalf("unexpected match list for bob: %+v", matches)
	}
	var unread struct {
		Count int `json:"count"`
	}
	env.expect(env.do(http.MethodGet, "/notifications/unread-count", nil, bob.AccessToken), http.StatusOK).decode(t, &unread)
	if unread.Count != 2 { // match + one grouped message notification
		t.Fatalf("expected 2 unread notifications (grouped messages), got %d", unread.Count)
	}

	// Pagination of messages.
	var page struct {
		Messages        []struct{ ID, Body string } `json:"messages"`
		NextCursor      *string                     `json:"nextCursor"`
		OtherLastReadAt *time.Time                  `json:"otherLastReadAt"`
	}
	env.expect(env.do(http.MethodGet, "/matches/"+matchID+"/messages?limit=1", nil, bob.AccessToken), http.StatusOK).decode(t, &page)
	if len(page.Messages) != 1 || page.NextCursor == nil || page.Messages[0].Body != "Are you free on Saturday?" {
		t.Fatalf("unexpected first page %+v", page)
	}
	env.expect(env.do(http.MethodGet, "/matches/"+matchID+"/messages?limit=1&before="+*page.NextCursor, nil, bob.AccessToken), http.StatusOK).decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].ID != msg.ID {
		t.Fatalf("unexpected second page %+v", page)
	}

	// Read receipts.
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/read", nil, bob.AccessToken), http.StatusOK)
	if ev := drain(aliceWS); !contains(ev, "message.read") {
		t.Fatalf("alice must see the read receipt, got %v", ev)
	}
	env.expect(env.do(http.MethodGet, "/matches/"+matchID+"/messages", nil, alice.AccessToken), http.StatusOK).decode(t, &page)
	if page.OtherLastReadAt == nil || page.OtherLastReadAt.Before(msg.CreatedAt) {
		t.Fatal("alice's messages must be marked as read")
	}
	env.expect(env.do(http.MethodGet, "/matches", nil, bob.AccessToken), http.StatusOK).decode(t, &matches)
	if matches.Matches[0].UnreadCount != 0 {
		t.Fatal("unread count must drop to 0 after reading")
	}
	env.expect(env.do(http.MethodGet, "/notifications/unread-count", nil, bob.AccessToken), http.StatusOK).decode(t, &unread)
	if unread.Count != 1 {
		t.Fatalf("reading the chat must clear its message notification, got %d unread", unread.Count)
	}

	// A third user can never read or write the conversation.
	env.expect(env.do(http.MethodGet, "/matches/"+matchID+"/messages", nil, carol.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "intrusion"}, carol.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/read", nil, carol.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodDelete, "/matches/"+matchID, nil, carol.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodGet, "/matches/"+matchID, nil, carol.AccessToken), http.StatusNotFound)

	// Passing then resetting passes.
	env.expect(swipe(env, far.AccessToken, alice.User.ID, "pass"), http.StatusOK)

	// Unmatch ends the conversation for both.
	env.expect(env.do(http.MethodDelete, "/matches/"+matchID, nil, bob.AccessToken), http.StatusNoContent)
	if ev := drain(aliceWS); !contains(ev, "match.ended") {
		t.Fatalf("alice must be told the match ended, got %v", ev)
	}
	env.expect(env.do(http.MethodGet, "/matches/"+matchID+"/messages", nil, alice.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "hello?"}, alice.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodGet, "/matches", nil, alice.AccessToken), http.StatusOK).decode(t, &matches)
	if len(matches.Matches) != 0 {
		t.Fatal("ended matches must disappear from the list")
	}
}

func TestResetPassesBringsProfilesBack(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()
	a := env.onboard("pa", profileInput{name: "Ana", birthdate: "1996-01-01", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	b := env.onboard("pb", profileInput{name: "Ben", birthdate: "1996-01-01", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	env.expect(swipe(env, a.AccessToken, b.User.ID, "pass"), http.StatusOK)
	if contains(candidateIDs(t, env, a.AccessToken), b.User.ID) {
		t.Fatal("passed profile must be hidden")
	}
	env.expect(env.do(http.MethodDelete, "/discovery/passes", nil, a.AccessToken), http.StatusOK)
	if !contains(candidateIDs(t, env, a.AccessToken), b.User.ID) {
		t.Fatal("reset must bring passed profiles back")
	}
}

func TestSimultaneousMutualLikesCreateExactlyOneMatch(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()
	for round := 0; round < 3; round++ {
		a := env.onboard("ra", profileInput{name: "Rae", birthdate: "1991-01-01", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
		b := env.onboard("rb", profileInput{name: "Rob", birthdate: "1991-01-01", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
		var wg sync.WaitGroup
		statuses := make([]int, 2)
		wg.Add(2)
		go func() { defer wg.Done(); statuses[0] = swipe(env, a.AccessToken, b.User.ID, "like").Status }()
		go func() { defer wg.Done(); statuses[1] = swipe(env, b.AccessToken, a.User.ID, "like").Status }()
		wg.Wait()
		var count int
		if err := env.pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM matches WHERE user_low_id = LEAST($1::uuid, $2::uuid) AND user_high_id = GREATEST($1::uuid, $2::uuid)
		`, a.User.ID, b.User.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("round %d: expected exactly one match, got %d (statuses %v)", round, count, statuses)
		}
		created := 0
		for _, s := range statuses {
			if s == http.StatusCreated {
				created++
			}
		}
		if created != 1 {
			t.Fatalf("round %d: exactly one swipe should report the match, statuses %v", round, statuses)
		}
	}
}

func TestBlockAndReport(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()
	a := env.onboard("ba", profileInput{name: "Zoe", birthdate: "1994-01-01", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	b := env.onboard("bb", profileInput{name: "Max", birthdate: "1994-01-01", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	c := env.onboard("bc", profileInput{name: "Leo", birthdate: "1994-01-01", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})

	env.expect(swipe(env, a.AccessToken, b.User.ID, "like"), http.StatusOK)
	var sw struct {
		Match struct {
			ID string `json:"id"`
		} `json:"match"`
	}
	env.expect(swipe(env, b.AccessToken, a.User.ID, "like"), http.StatusCreated).decode(t, &sw)
	env.expect(env.do(http.MethodPost, "/matches/"+sw.Match.ID+"/messages", map[string]string{"body": "hey"}, b.AccessToken), http.StatusCreated)

	env.expect(env.do(http.MethodPost, "/blocks", map[string]string{"userId": a.User.ID}, a.AccessToken), http.StatusBadRequest)
	env.expect(env.do(http.MethodPost, "/blocks", map[string]string{"userId": b.User.ID}, a.AccessToken), http.StatusNoContent)
	env.expect(env.do(http.MethodPost, "/blocks", map[string]string{"userId": b.User.ID}, a.AccessToken), http.StatusNoContent) // idempotent

	// The match is over, and neither side can see the other any more.
	env.expect(env.do(http.MethodPost, "/matches/"+sw.Match.ID+"/messages", map[string]string{"body": "still there?"}, b.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodGet, "/matches/"+sw.Match.ID+"/messages", nil, b.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodGet, "/profiles/"+a.User.ID, nil, b.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodGet, "/profiles/"+b.User.ID, nil, a.AccessToken), http.StatusNotFound)
	env.expect(env.do(http.MethodDelete, "/discovery/passes", nil, b.AccessToken), http.StatusOK)
	if contains(candidateIDs(t, env, b.AccessToken), a.User.ID) {
		t.Fatal("blocked users must not appear in discovery")
	}

	var blocks struct {
		Blocks []struct {
			User struct {
				UserID    string  `json:"userId"`
				FirstName string  `json:"firstName"`
				PhotoURL  *string `json:"photoUrl"`
			} `json:"user"`
		} `json:"blocks"`
	}
	env.expect(env.do(http.MethodGet, "/blocks", nil, a.AccessToken), http.StatusOK).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].User.FirstName != "Max" || blocks.Blocks[0].User.PhotoURL != nil {
		t.Fatalf("unexpected block list %+v", blocks)
	}
	env.expect(env.do(http.MethodDelete, "/blocks/"+b.User.ID, nil, a.AccessToken), http.StatusNoContent)
	env.expect(env.do(http.MethodGet, "/matches/"+sw.Match.ID+"/messages", nil, b.AccessToken), http.StatusNotFound) // unblocking does not revive the match

	// Reports are validated, stored once, and block the reported user.
	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": c.User.ID, "reason": "because"}, a.AccessToken), http.StatusBadRequest)
	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": c.User.ID, "reason": "fake_profile", "details": "stolen photos"}, a.AccessToken), http.StatusCreated)
	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": c.User.ID, "reason": "spam"}, a.AccessToken), http.StatusCreated)
	var reports int
	_ = env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2`, a.User.ID, c.User.ID).Scan(&reports)
	if reports != 1 {
		t.Fatalf("expected a single open report, got %d", reports)
	}
	env.expect(env.do(http.MethodGet, "/profiles/"+c.User.ID, nil, a.AccessToken), http.StatusNotFound)
	env.expect(swipe(env, c.AccessToken, a.User.ID, "like"), http.StatusNotFound)
}

func TestDeleteAccountRemovesEverything(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()
	a := env.onboard("da", profileInput{name: "Eve", birthdate: "1990-01-01", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	b := env.onboard("db", profileInput{name: "Sam", birthdate: "1990-01-01", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	env.expect(swipe(env, a.AccessToken, b.User.ID, "like"), http.StatusOK)
	env.expect(swipe(env, b.AccessToken, a.User.ID, "like"), http.StatusCreated)

	conn := env.hub.Subscribe(a.User.ID)
	defer env.hub.Unsubscribe(a.User.ID, conn)

	env.expect(env.do(http.MethodDelete, "/me", map[string]string{"password": "wrongpass1"}, a.AccessToken), http.StatusForbidden)
	env.expect(env.do(http.MethodDelete, "/me", map[string]string{"password": "password123"}, a.AccessToken), http.StatusNoContent)

	env.expect(env.do(http.MethodGet, "/me", nil, a.AccessToken), http.StatusUnauthorized)
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": a.User.Email, "password": "password123"}, ""), http.StatusUnauthorized)
	select {
	case <-conn.Done():
	default:
		t.Fatal("live connections must be closed on deletion")
	}
	for _, table := range []string{"profiles", "photos", "swipes", "match_members", "notifications", "sessions", "preferences"} {
		var n int
		if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM `+table+` WHERE user_id = $1`, a.User.ID).Scan(&n); err != nil {
			// swipes has no user_id column
			if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1`, a.User.ID).Scan(&n); err != nil {
				t.Fatal(err)
			}
		}
		if n != 0 {
			t.Fatalf("%s still holds %d rows for the deleted user", table, n)
		}
	}
	files, _ := filepath.Glob(filepath.Join(env.uploadDir, "photos", a.User.ID, "*"))
	if len(files) != 0 {
		t.Fatalf("photo files must be deleted, %d left", len(files))
	}
	var matches struct {
		Matches []any `json:"matches"`
	}
	env.expect(env.do(http.MethodGet, "/matches", nil, b.AccessToken), http.StatusOK).decode(t, &matches)
	if len(matches.Matches) != 0 {
		t.Fatal("matches with a deleted user must disappear")
	}
}

func TestChangePasswordRevokesOtherSessions(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("chpw")
	var second session
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": s.User.Email, "password": "password123"}, ""), http.StatusOK).decode(t, &second)
	env.expect(env.do(http.MethodPost, "/me/password", map[string]string{"currentPassword": "nope12345", "newPassword": "newpassword9"}, s.AccessToken), http.StatusForbidden)
	env.expect(env.do(http.MethodPost, "/me/password", map[string]string{"currentPassword": "password123", "newPassword": "newpassword9"}, s.AccessToken), http.StatusNoContent)
	env.expect(env.do(http.MethodGet, "/me", nil, s.AccessToken), http.StatusOK)
	env.expect(env.do(http.MethodGet, "/me", nil, second.AccessToken), http.StatusUnauthorized)
}

func TestCredentialEndpointsAreRateLimited(t *testing.T) {
	env := newTestEnvWithLimits(t, 1)
	limited := false
	for i := 0; i < 15; i++ {
		resp := env.do(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@it.test", "password": "password123"}, "")
		if resp.Status == http.StatusTooManyRequests {
			if resp.Header.Get("Retry-After") == "" {
				t.Fatal("429 must carry Retry-After")
			}
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("expected login attempts to be throttled")
	}
}

func TestRealtimeWebSocketDeliversMessages(t *testing.T) {
	env := newTestEnv(t)
	lat, lng := isolatedSpot()
	a := env.onboard("wa", profileInput{name: "Ivy", birthdate: "1990-01-01", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	b := env.onboard("wb", profileInput{name: "Tom", birthdate: "1990-01-01", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	env.expect(swipe(env, a.AccessToken, b.User.ID, "like"), http.StatusOK)
	var sw struct {
		Match struct {
			ID string `json:"id"`
		} `json:"match"`
	}
	env.expect(swipe(env, b.AccessToken, a.User.ID, "like"), http.StatusCreated).decode(t, &sw)

	server := httptest.NewServer(env.router)
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/realtime?ticket="

	if _, _, err := websocket.DefaultDialer.Dial(wsURL+"forged", nil); err == nil {
		t.Fatal("a forged ticket must be refused")
	}

	var ticket struct {
		Ticket string `json:"ticket"`
	}
	env.expect(env.do(http.MethodPost, "/realtime/ticket", nil, b.AccessToken), http.StatusOK).decode(t, &ticket)
	ws, _, err := websocket.DefaultDialer.Dial(wsURL+ticket.Ticket, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if _, _, err := websocket.DefaultDialer.Dial(wsURL+ticket.Ticket, nil); err == nil {
		t.Fatal("tickets must be single use")
	}

	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	var ready struct{ Type string }
	if err := ws.ReadJSON(&ready); err != nil || ready.Type != "ready" {
		t.Fatalf("expected ready event, got %+v %v", ready, err)
	}

	env.expect(env.do(http.MethodPost, "/matches/"+sw.Match.ID+"/messages", map[string]string{"body": "realtime hello"}, a.AccessToken), http.StatusCreated)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var ev struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := ws.ReadJSON(&ev); err != nil {
			t.Fatal(err)
		}
		if ev.Type == "message.new" {
			if !strings.Contains(string(ev.Data), "realtime hello") {
				t.Fatalf("unexpected payload %s", ev.Data)
			}
			return
		}
	}
	t.Fatal("message.new not received over the websocket")
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
