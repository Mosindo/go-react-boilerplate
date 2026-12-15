package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestHealth(t *testing.T) {
	env := newTestEnv(t)
	c := env.anonymous()
	res := c.expect(c.do(http.MethodGet, "/health", nil), http.StatusOK)
	if res.str("status") != "ok" {
		t.Fatalf("unexpected health payload %s", res.raw)
	}
}

func TestAuthLifecycle(t *testing.T) {
	env := newTestEnv(t)
	anon := env.anonymous()

	// Validation.
	anon.expect(anon.do(http.MethodPost, "/auth/register", map[string]string{"email": "not-an-email", "password": "Password123"}), http.StatusBadRequest)
	res := anon.expect(anon.do(http.MethodPost, "/auth/register", map[string]string{"email": "weak@meetsme.test", "password": "onlyletters"}), http.StatusBadRequest)
	if res.str("code") != "weak_password" {
		t.Fatalf("expected weak_password, got %s", res.raw)
	}

	c := env.register("auth")
	if c.accessToken == "" || c.refreshToken == "" || c.userID == "" {
		t.Fatal("expected tokens and user id")
	}

	// Email is normalized and unique.
	dup := env.anonymous()
	dup.expect(dup.do(http.MethodPost, "/auth/register", map[string]string{"email": "  " + strings.ToUpper(c.email) + " ", "password": "Password123"}), http.StatusConflict)

	// Login.
	login := env.anonymous()
	login.expect(login.do(http.MethodPost, "/auth/login", map[string]string{"email": c.email, "password": "WrongPass1"}), http.StatusUnauthorized)
	login.applySession(login.expect(login.do(http.MethodPost, "/auth/login", map[string]string{"email": c.email, "password": c.password}), http.StatusOK))
	me := login.expect(login.do(http.MethodGet, "/me", nil), http.StatusOK)
	if me.str("email") != c.email {
		t.Fatalf("unexpected /me %s", me.raw)
	}

	// Protected routes need a token.
	env.anonymous().expect(env.anonymous().do(http.MethodGet, "/me", nil), http.StatusUnauthorized)

	// Refresh rotates the refresh token; the old one becomes invalid.
	oldRefresh := login.refreshToken
	refreshed := login.expect(login.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": oldRefresh}), http.StatusOK)
	if refreshed.str("refreshToken") == oldRefresh {
		t.Fatal("refresh token must rotate")
	}
	login.expect(login.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": oldRefresh}), http.StatusUnauthorized)
	login.applySession(refreshed)

	// Logout revokes the session immediately, including its access token.
	login.expect(login.do(http.MethodPost, "/auth/logout", map[string]string{"refreshToken": login.refreshToken}), http.StatusNoContent)
	login.expect(login.do(http.MethodGet, "/me", nil), http.StatusUnauthorized)

	// Forged token (wrong secret / alg) is rejected.
	forged := env.anonymous()
	forged.accessToken = "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1aWQiOiJ4Iiwic2lkIjoieSJ9."
	forged.expect(forged.do(http.MethodGet, "/me", nil), http.StatusUnauthorized)
}

func TestPasswordRecovery(t *testing.T) {
	env := newTestEnv(t)
	c := env.register("recover")
	anon := env.anonymous()

	// Unknown emails get the same answer (no account enumeration).
	anon.expect(anon.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": "nobody@meetsme.test"}), http.StatusAccepted)
	anon.expect(anon.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": c.email}), http.StatusAccepted)
	code := env.mail.lastCodeFor(c.email)
	if code == "" {
		t.Fatal("expected a recovery code to be emailed")
	}

	anon.expect(anon.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": c.email, "code": "AAAA-AAAA", "newPassword": "NewPassword9"}), http.StatusBadRequest)
	anon.expect(anon.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": c.email, "code": strings.ToLower(code), "newPassword": "NewPassword9"}), http.StatusNoContent)
	// Single use.
	anon.expect(anon.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": c.email, "code": code, "newPassword": "Another1234"}), http.StatusBadRequest)

	// Every previous session is revoked.
	c.expect(c.do(http.MethodGet, "/me", nil), http.StatusUnauthorized)
	anon.expect(anon.do(http.MethodPost, "/auth/login", map[string]string{"email": c.email, "password": c.password}), http.StatusUnauthorized)
	anon.expect(anon.do(http.MethodPost, "/auth/login", map[string]string{"email": c.email, "password": "NewPassword9"}), http.StatusOK)

	// Brute force protection: the code dies after 5 wrong attempts.
	anon = env.anonymous()
	anon.expect(anon.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": c.email}), http.StatusAccepted)
	code = env.mail.lastCodeFor(c.email)
	for i := 0; i < 5; i++ {
		other := env.anonymous()
		other.expect(other.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": c.email, "code": "ZZZZ-ZZZZ", "newPassword": "NewPassword9"}), http.StatusBadRequest)
	}
	other := env.anonymous()
	other.expect(other.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": c.email, "code": code, "newPassword": "NewPassword9"}), http.StatusBadRequest)
}

func TestProfileValidationAndPrivacy(t *testing.T) {
	env := newTestEnv(t)
	c := env.register("profile")

	c.expect(c.do(http.MethodGet, "/me/profile", nil), http.StatusNotFound)
	interests := c.expect(c.do(http.MethodGet, "/interests", nil), http.StatusOK)
	if len(interests.list("interests")) < 10 {
		t.Fatalf("expected interest catalog, got %s", interests.raw)
	}

	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	res := c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Jeune", "birthdate": minor, "gender": "woman"}), http.StatusBadRequest)
	if res.str("code") != "underage" {
		t.Fatalf("expected underage, got %s", res.raw)
	}
	c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "<b>x</b>", "birthdate": "1990-01-01", "gender": "woman"}), http.StatusBadRequest)
	c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Inès", "birthdate": "1990-01-01", "gender": "robot"}), http.StatusBadRequest)
	c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Inès", "birthdate": "1990-01-01", "gender": "woman", "interestIds": []int{1, 99999}}), http.StatusBadRequest)

	// Photos need a profile first.
	c.expect(c.upload("/me/photos", http.MethodPost, pngBytes(t, 300, 300)), http.StatusConflict)

	res = c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{
		"firstName": "  Inès ", "birthdate": "1990-01-01", "gender": "woman", "bio": "Hello", "interestIds": []int{1, 2},
	}), http.StatusOK)
	if res.str("profile", "firstName") != "Inès" || len(res.list("profile", "interests")) != 2 || res.get("profile", "isComplete") != false {
		t.Fatalf("unexpected profile %s", res.raw)
	}
	// Birthdate is locked once set.
	res = c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Inès", "birthdate": "1985-01-01", "gender": "woman"}), http.StatusBadRequest)
	if res.str("code") != "birthdate_locked" {
		t.Fatalf("expected birthdate_locked, got %s", res.raw)
	}

	c.expect(c.do(http.MethodPut, "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "ageMin": 40, "ageMax": 30, "maxDistanceKm": 10}), http.StatusBadRequest)
	c.expect(c.do(http.MethodPut, "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "ageMin": 25, "ageMax": 45, "maxDistanceKm": 40}), http.StatusOK)

	// Location is coarsened and never echoed back.
	res = c.expect(c.do(http.MethodPut, "/me/location", map[string]any{"latitude": 48.856613, "longitude": 2.352222}), http.StatusOK)
	if strings.Contains(string(res.raw), "48.85") || strings.Contains(string(res.raw), "latitude") {
		t.Fatalf("coordinates must not be returned: %s", res.raw)
	}
	var lat float64
	if err := env.pool.QueryRow(context.Background(), `SELECT latitude FROM profiles WHERE user_id = $1`, c.userID).Scan(&lat); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 {
		t.Fatalf("expected stored latitude rounded to 48.86, got %v", lat)
	}
	c.expect(c.do(http.MethodPut, "/me/location", map[string]any{"latitude": 123, "longitude": 2}), http.StatusBadRequest)

	res = c.expect(c.do(http.MethodPut, "/me/privacy", map[string]any{"isVisible": false, "showDistance": false}), http.StatusOK)
	if res.get("profile", "privacy", "isVisible") != false {
		t.Fatalf("privacy not saved: %s", res.raw)
	}
	res = c.expect(c.do(http.MethodDelete, "/me/location", nil), http.StatusOK)
	if res.get("profile", "hasLocation") != false {
		t.Fatalf("location not cleared: %s", res.raw)
	}
}

func TestPhotoManagement(t *testing.T) {
	env := newTestEnv(t)
	c := env.onboard(profileSpec{name: "Photo", gender: "woman", interestedIn: []string{"man"}, lat: 1, lng: 1})

	// Dangerous / invalid uploads are rejected based on content, not names.
	c.expect(c.upload("/me/photos", http.MethodPost, []byte("<?php system($_GET['c']); ?>")), http.StatusUnsupportedMediaType)
	c.expect(c.upload("/me/photos", http.MethodPost, pngBytes(t, 50, 50)), http.StatusBadRequest)

	for i := 0; i < 5; i++ {
		c.expect(c.upload("/me/photos", http.MethodPost, pngBytes(t, 300+i, 300)), http.StatusCreated)
	}
	res := c.expect(c.upload("/me/photos", http.MethodPost, pngBytes(t, 300, 300)), http.StatusConflict)
	if res.str("code") != "photo_limit" {
		t.Fatalf("expected photo_limit, got %s", res.raw)
	}

	list := c.expect(c.do(http.MethodGet, "/me/photos", nil), http.StatusOK).list("photos")
	if len(list) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(list))
	}
	ids := make([]string, len(list))
	for i, p := range list {
		ids[i] = p.(map[string]any)["id"].(string)
	}

	// Reorder: last photo becomes the main one.
	reordered := append([]string{ids[5]}, ids[:5]...)
	res = c.expect(c.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": reordered}), http.StatusOK)
	if res.list("photos")[0].(map[string]any)["id"] != ids[5] {
		t.Fatalf("reorder failed: %s", res.raw)
	}
	c.expect(c.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids[:3]}), http.StatusBadRequest)

	// Signed media URLs work, tampered ones do not.
	mediaURL := res.list("photos")[0].(map[string]any)["url"].(string)
	media := env.anonymous()
	img := media.send(mustRequest(t, http.MethodGet, env.server.URL+mediaURL))
	if img.status != http.StatusOK || len(img.raw) < 100 || string(img.raw[:2]) != "\xff\xd8" {
		t.Fatalf("expected a jpeg, got %d", img.status)
	}
	tampered := strings.Replace(mediaURL, "sig=", "sig=x", 1)
	if r := media.send(mustRequest(t, http.MethodGet, env.server.URL+tampered)); r.status != http.StatusForbidden {
		t.Fatalf("expected 403 for tampered URL, got %d", r.status)
	}

	// Replace keeps the position, delete compacts positions.
	res = c.expect(c.upload("/me/photos/"+ids[5], http.MethodPut, pngBytes(t, 400, 400)), http.StatusOK)
	if p := res.list("photos")[0].(map[string]any); p["id"] != ids[5] || p["width"].(float64) != 400 {
		t.Fatalf("replace failed: %s", res.raw)
	}
	res = c.expect(c.do(http.MethodDelete, "/me/photos/"+ids[5], nil), http.StatusOK)
	photos := res.list("photos")
	if len(photos) != 5 || photos[0].(map[string]any)["position"].(float64) != 0 {
		t.Fatalf("delete failed: %s", res.raw)
	}
	c.expect(c.do(http.MethodDelete, "/me/photos/"+ids[5], nil), http.StatusNotFound)

	// Another user cannot touch my photos.
	other := env.onboard(profileSpec{name: "Autre", gender: "man", interestedIn: []string{"woman"}, lat: 1, lng: 1})
	other.expect(other.do(http.MethodDelete, "/me/photos/"+ids[0], nil), http.StatusNotFound)

	files, _ := filepath.Glob(filepath.Join(env.uploadDir, "photos", "*.jpg"))
	if len(files) != 6 { // 5 for c + 1 for other
		t.Fatalf("expected 6 stored files, found %d", len(files))
	}
}

func mustRequest(t *testing.T, method, rawURL string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

type wsClient struct {
	conn   *websocket.Conn
	events chan map[string]any
}

func (c *client) connectRealtime(t *testing.T) *wsClient {
	t.Helper()
	res := c.expect(c.do(http.MethodPost, "/realtime/ticket", nil), http.StatusOK)
	u, _ := url.Parse(c.env.server.URL)
	u.Scheme = "ws"
	u.Path = "/realtime"
	u.RawQuery = url.Values{"ticket": {res.str("ticket")}}.Encode()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, u.String(), &websocket.DialOptions{HTTPHeader: http.Header{"X-Forwarded-For": {c.ip}}})
	if err != nil {
		t.Fatalf("dial realtime: %v", err)
	}
	ws := &wsClient{conn: conn, events: make(chan map[string]any, 32)}
	go func() {
		for {
			_, data, err := conn.Read(context.Background())
			if err != nil {
				close(ws.events)
				return
			}
			var ev map[string]any
			if json.Unmarshal(data, &ev) == nil {
				ws.events <- ev
			}
		}
	}()
	t.Cleanup(func() { conn.Close(websocket.StatusNormalClosure, "") })
	// Give the server a moment to register the connection.
	time.Sleep(50 * time.Millisecond)
	return ws
}

func (w *wsClient) waitFor(t *testing.T, eventType string) map[string]any {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev, ok := <-w.events:
			if !ok {
				t.Fatalf("realtime connection closed while waiting for %s", eventType)
			}
			if ev["type"] == eventType {
				data, _ := ev["data"].(map[string]any)
				return data
			}
		case <-timeout:
			t.Fatalf("timed out waiting for realtime event %s", eventType)
		}
	}
}

// TestCriticalJourney covers: register → profile → discovery → like → match
// → real-time conversation → read receipts → notifications.
func TestCriticalJourney(t *testing.T) {
	env := newTestEnv(t)
	// Unique region so other tests' users do not interfere.
	const lat, lng = 43.30, 5.37
	alice := env.onboard(profileSpec{name: "Alice", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng, interests: []int{1, 2, 3}})
	bob := env.onboard(profileSpec{name: "Bob", gender: "man", interestedIn: []string{"woman"}, lat: lat + 0.05, lng: lng, interests: []int{2, 3}})
	carl := env.onboard(profileSpec{name: "Carl", gender: "man", interestedIn: []string{"man"}, lat: lat, lng: lng})
	farAway := env.onboard(profileSpec{name: "Loin", gender: "man", interestedIn: []string{"woman"}, lat: lat + 5, lng: lng})

	// Incomplete profiles cannot browse.
	newbie := env.register("newbie")
	newbie.expect(newbie.do(http.MethodGet, "/discovery", nil), http.StatusConflict)

	deck := alice.expect(alice.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK)
	profiles := deck.list("profiles")
	if !containsUser(profiles, "userId", bob.userID) {
		t.Fatalf("Bob should be suggested to Alice: %s", deck.raw)
	}
	if containsUser(profiles, "userId", carl.userID) {
		t.Fatal("Carl (only interested in men) must not be suggested to Alice")
	}
	if containsUser(profiles, "userId", farAway.userID) {
		t.Fatal("profiles beyond the distance preference must not be suggested")
	}
	raw := string(deck.raw)
	for _, forbidden := range []string{"latitude", "longitude", "email", "birthdate", "@meetsme.test"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("discovery leaks %q: %s", forbidden, raw)
		}
	}
	for _, p := range profiles {
		card := p.(map[string]any)
		if card["userId"] == bob.userID {
			if d, ok := card["distanceKm"].(float64); !ok || d < 2 || d > 10 {
				t.Fatalf("expected approximate distance for Bob, got %v", card["distanceKm"])
			}
			if len(card["photos"].([]any)) != 1 || len(card["interests"].([]any)) != 2 {
				t.Fatalf("expected Bob's photos and interests: %v", card)
			}
		}
	}

	// Swiping someone who is not eligible is refused server-side.
	res := alice.expect(alice.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": carl.userID, "action": "like"}), http.StatusNotFound)
	if res.str("code") != "profile_unavailable" {
		t.Fatalf("unexpected %s", res.raw)
	}
	alice.expect(alice.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": alice.userID, "action": "like"}), http.StatusBadRequest)
	alice.expect(alice.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": bob.userID, "action": "superlike"}), http.StatusBadRequest)

	aliceWS := alice.connectRealtime(t)
	bobWS := bob.connectRealtime(t)

	res = alice.expect(alice.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": bob.userID, "action": "like"}), http.StatusCreated)
	if res.get("matched") != false {
		t.Fatalf("one-sided like must not match: %s", res.raw)
	}
	// No duplicate likes.
	alice.expect(alice.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": bob.userID, "action": "like"}), http.StatusConflict)
	// Processed profiles do not come back.
	deck = alice.expect(alice.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK)
	if containsUser(deck.list("profiles"), "userId", bob.userID) {
		t.Fatal("Bob must not be shown again after a like")
	}

	// Bob sees Alice (she liked him: ranked first) and likes back → match.
	deck = bob.expect(bob.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK)
	first := deck.list("profiles")[0].(map[string]any)
	if first["userId"] != alice.userID {
		t.Fatalf("Alice (who liked Bob) should be ranked first, got %v", first["userId"])
	}
	res = bob.expect(bob.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": alice.userID, "action": "like"}), http.StatusCreated)
	if res.get("matched") != true || res.str("match", "profile", "firstName") != "Alice" {
		t.Fatalf("expected a match: %s", res.raw)
	}
	matchID := res.str("match", "id")

	if ev := aliceWS.waitFor(t, "match.created"); ev["matchId"] != matchID || ev["firstName"] != "Bob" {
		t.Fatalf("unexpected match event %v", ev)
	}
	bobWS.waitFor(t, "match.created")

	var matchCount int
	if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE id = $1`, matchID).Scan(&matchCount); err != nil || matchCount != 1 {
		t.Fatalf("expected exactly one match row, got %d (%v)", matchCount, err)
	}

	matches := alice.expect(alice.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches")
	if len(matches) != 1 || matches[0].(map[string]any)["user"].(map[string]any)["firstName"] != "Bob" {
		t.Fatalf("unexpected matches for Alice: %v", matches)
	}

	// Chat: only members can read or write.
	carl.expect(carl.do(http.MethodGet, "/matches/"+matchID+"/messages", nil), http.StatusNotFound)
	carl.expect(carl.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "intrus"}), http.StatusNotFound)
	bob.expect(bob.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "   "}), http.StatusBadRequest)

	msg := bob.expect(bob.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "Salut Alice !"}), http.StatusCreated)
	if msg.str("message", "body") != "Salut Alice !" {
		t.Fatalf("unexpected message %s", msg.raw)
	}
	if ev := aliceWS.waitFor(t, "message.created"); ev["body"] != "Salut Alice !" || ev["senderId"] != bob.userID {
		t.Fatalf("unexpected realtime message %v", ev)
	}
	bob.expect(bob.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "Ça va ?"}), http.StatusCreated)

	matches = alice.expect(alice.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches")
	m := matches[0].(map[string]any)
	if m["unreadCount"].(float64) != 2 || m["lastMessage"].(map[string]any)["body"] != "Ça va ?" {
		t.Fatalf("unexpected conversation summary %v", m)
	}

	history := alice.expect(alice.do(http.MethodGet, "/matches/"+matchID+"/messages?limit=1", nil), http.StatusOK)
	if len(history.list("messages")) != 1 || history.get("hasMore") != true {
		t.Fatalf("expected paginated history: %s", history.raw)
	}
	cursor := history.list("messages")[0].(map[string]any)["id"].(string)
	older := alice.expect(alice.do(http.MethodGet, "/matches/"+matchID+"/messages?limit=10&before="+cursor, nil), http.StatusOK)
	if len(older.list("messages")) != 1 || older.list("messages")[0].(map[string]any)["body"] != "Salut Alice !" {
		t.Fatalf("unexpected older page: %s", older.raw)
	}

	// Read receipts.
	alice.expect(alice.do(http.MethodPost, "/matches/"+matchID+"/read", nil), http.StatusNoContent)
	if ev := bobWS.waitFor(t, "match.read"); ev["matchId"] != matchID {
		t.Fatalf("unexpected read event %v", ev)
	}
	matches = alice.expect(alice.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches")
	if matches[0].(map[string]any)["unreadCount"].(float64) != 0 {
		t.Fatal("expected unread count reset")
	}
	bobView := bob.expect(bob.do(http.MethodGet, "/matches/"+matchID+"/messages", nil), http.StatusOK)
	if bobView.get("otherLastReadAt") == nil {
		t.Fatal("Bob should see when Alice read the conversation")
	}

	// Notifications: one for the match, one for the first unread message only.
	notifs := alice.expect(alice.do(http.MethodGet, "/notifications", nil), http.StatusOK)
	types := map[string]int{}
	for _, n := range notifs.list("notifications") {
		types[n.(map[string]any)["type"].(string)]++
	}
	if types["match"] != 1 || types["message"] != 1 || notifs.get("unreadCount").(float64) != 2 {
		t.Fatalf("unexpected notifications %s", notifs.raw)
	}
	firstID := notifs.list("notifications")[0].(map[string]any)["id"].(string)
	alice.expect(alice.do(http.MethodPost, "/notifications/"+firstID+"/read", nil), http.StatusNoContent)
	bob.expect(bob.do(http.MethodPost, "/notifications/"+firstID+"/read", nil), http.StatusNotFound)
	alice.expect(alice.do(http.MethodPost, "/notifications/read-all", nil), http.StatusNoContent)
	if n := alice.expect(alice.do(http.MethodGet, "/notifications", nil), http.StatusOK); n.get("unreadCount").(float64) != 0 {
		t.Fatalf("expected all read: %s", n.raw)
	}

	// Full profile of a match is viewable; a non-eligible stranger's is not
	// once they hide themselves.
	alice.expect(alice.do(http.MethodGet, "/profiles/"+bob.userID, nil), http.StatusOK)
	carl.expect(carl.do(http.MethodPut, "/me/privacy", map[string]any{"isVisible": false, "showDistance": true}), http.StatusOK)
	alice.expect(alice.do(http.MethodGet, "/profiles/"+carl.userID, nil), http.StatusNotFound)

	// Local hide: conversation disappears for Alice only, and comes back
	// with new messages only.
	alice.expect(alice.do(http.MethodPost, "/matches/"+matchID+"/hide", nil), http.StatusNoContent)
	if l := alice.expect(alice.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches"); len(l) != 0 {
		t.Fatalf("expected hidden conversation, got %v", l)
	}
	if l := bob.expect(bob.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches"); len(l) != 1 {
		t.Fatal("hide must be local to Alice")
	}
	bob.expect(bob.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "Toujours là ?"}), http.StatusCreated)
	history = alice.expect(alice.do(http.MethodGet, "/matches/"+matchID+"/messages", nil), http.StatusOK)
	if len(history.list("messages")) != 1 {
		t.Fatalf("expected only post-hide messages: %s", history.raw)
	}

	// Unmatch removes the conversation for both, and they never reappear.
	alice.expect(alice.do(http.MethodDelete, "/matches/"+matchID, nil), http.StatusNoContent)
	bobWS.waitFor(t, "match.removed")
	bob.expect(bob.do(http.MethodGet, "/matches/"+matchID+"/messages", nil), http.StatusNotFound)
	if l := bob.expect(bob.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches"); len(l) != 0 {
		t.Fatal("expected no match after unmatch")
	}
	deck = bob.expect(bob.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK)
	if containsUser(deck.list("profiles"), "userId", alice.userID) {
		t.Fatal("unmatched profile must not come back")
	}
}

func TestBlockAndReport(t *testing.T) {
	env := newTestEnv(t)
	const lat, lng = -33.9, 18.4
	zoe := env.onboard(profileSpec{name: "Zoé", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	yann := env.onboard(profileSpec{name: "Yann", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})

	zoe.expect(zoe.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": yann.userID, "action": "like"}), http.StatusCreated)
	matchID := yann.expect(yann.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": zoe.userID, "action": "like"}), http.StatusCreated).str("match", "id")
	yann.expect(yann.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "Hello"}), http.StatusCreated)

	zoe.expect(zoe.do(http.MethodPost, "/blocks", map[string]string{"userId": zoe.userID}), http.StatusBadRequest)
	zoe.expect(zoe.do(http.MethodPost, "/blocks", map[string]string{"userId": yann.userID}), http.StatusNoContent)

	// The match and its conversation are gone for both.
	yann.expect(yann.do(http.MethodGet, "/matches/"+matchID+"/messages", nil), http.StatusNotFound)
	yann.expect(yann.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "??"}), http.StatusNotFound)
	if l := yann.expect(yann.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches"); len(l) != 0 {
		t.Fatal("blocked match must disappear")
	}
	// Neither can see the other's profile.
	yann.expect(yann.do(http.MethodGet, "/profiles/"+zoe.userID, nil), http.StatusNotFound)
	zoe.expect(zoe.do(http.MethodGet, "/profiles/"+yann.userID, nil), http.StatusNotFound)

	blocks := zoe.expect(zoe.do(http.MethodGet, "/blocks", nil), http.StatusOK).list("blocks")
	if len(blocks) != 1 || blocks[0].(map[string]any)["firstName"] != "Yann" {
		t.Fatalf("unexpected block list %v", blocks)
	}
	zoe.expect(zoe.do(http.MethodDelete, "/blocks/"+yann.userID, nil), http.StatusNoContent)
	zoe.expect(zoe.do(http.MethodDelete, "/blocks/"+yann.userID, nil), http.StatusNotFound)

	// Reports: validation, dedup, implicit block, auto-flag after 3 reporters.
	target := env.onboard(profileSpec{name: "Suspect", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	// Only reporters who actually interacted with the person count towards
	// auto-flagging, so throwaway accounts cannot hide someone.
	throwaway := env.register("throwaway")
	throwaway.expect(throwaway.do(http.MethodPost, "/reports", map[string]string{"userId": target.userID, "reason": "spam"}), http.StatusCreated)
	zoe.expect(zoe.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": target.userID, "action": "pass"}), http.StatusCreated)
	zoe.expect(zoe.do(http.MethodPost, "/reports", map[string]string{"userId": target.userID, "reason": "because"}), http.StatusBadRequest)
	zoe.expect(zoe.do(http.MethodPost, "/reports", map[string]string{"userId": target.userID, "reason": "fake_profile", "details": "photos volées"}), http.StatusCreated)
	zoe.expect(zoe.do(http.MethodPost, "/reports", map[string]string{"userId": target.userID, "reason": "spam"}), http.StatusConflict)
	target.expect(target.do(http.MethodGet, "/profiles/"+zoe.userID, nil), http.StatusNotFound)

	watcher := env.onboard(profileSpec{name: "Témoin", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	if !containsUser(watcher.expect(watcher.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK).list("profiles"), "userId", target.userID) {
		t.Fatal("target should be visible before being flagged")
	}
	for i := 0; i < 2; i++ {
		r := env.onboard(profileSpec{name: fmt.Sprintf("Rapporteuse%c", 'A'+i), gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
		r.expect(r.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": target.userID, "action": "pass"}), http.StatusCreated)
		if i == 0 {
			r.expect(r.do(http.MethodPost, "/reports", map[string]string{"userId": target.userID, "reason": "harassment"}), http.StatusCreated)
			// 1 throwaway + 2 credible reporters: still visible.
			if !containsUser(watcher.expect(watcher.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK).list("profiles"), "userId", target.userID) {
				t.Fatal("reports from accounts without interaction must not count")
			}
			continue
		}
		r.expect(r.do(http.MethodPost, "/reports", map[string]string{"userId": target.userID, "reason": "harassment"}), http.StatusCreated)
	}
	if containsUser(watcher.expect(watcher.do(http.MethodGet, "/discovery?limit=30", nil), http.StatusOK).list("profiles"), "userId", target.userID) {
		t.Fatal("a profile reported by 3 people must leave discovery")
	}
}

func TestAccountDeletion(t *testing.T) {
	env := newTestEnv(t)
	const lat, lng = 59.33, 18.06
	ana := env.onboard(profileSpec{name: "Ana", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	ben := env.onboard(profileSpec{name: "Ben", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	ana.expect(ana.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": ben.userID, "action": "like"}), http.StatusCreated)
	matchID := ben.expect(ben.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": ana.userID, "action": "like"}), http.StatusCreated).str("match", "id")
	ana.expect(ana.do(http.MethodPost, "/matches/"+matchID+"/messages", map[string]string{"body": "Coucou"}), http.StatusCreated)

	photoKeys := []string{}
	rows, err := env.pool.Query(context.Background(), `SELECT storage_key FROM photos WHERE user_id = $1`, ana.userID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		photoKeys = append(photoKeys, k)
	}
	rows.Close()

	benWS := ben.connectRealtime(t)
	ana.expect(ana.do(http.MethodDelete, "/me", map[string]string{"password": "WrongPass1"}), http.StatusUnauthorized)
	ana.expect(ana.do(http.MethodDelete, "/me", map[string]string{"password": ana.password}), http.StatusNoContent)
	benWS.waitFor(t, "match.removed")

	ana.expect(ana.do(http.MethodGet, "/me", nil), http.StatusUnauthorized)
	login := env.anonymous()
	login.expect(login.do(http.MethodPost, "/auth/login", map[string]string{"email": ana.email, "password": ana.password}), http.StatusUnauthorized)
	if l := ben.expect(ben.do(http.MethodGet, "/matches", nil), http.StatusOK).list("matches"); len(l) != 0 {
		t.Fatal("deleted user's match must disappear")
	}

	var leftovers int
	if err := env.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM profiles WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM photos WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM messages WHERE sender_id = $1)
		     + (SELECT COUNT(*) FROM sessions WHERE user_id = $1)
	`, ana.userID).Scan(&leftovers); err != nil {
		t.Fatal(err)
	}
	if leftovers != 0 {
		t.Fatalf("expected all personal data deleted, %d rows remain", leftovers)
	}
	for _, key := range photoKeys {
		if _, err := os.Stat(filepath.Join(env.uploadDir, filepath.FromSlash(key))); !os.IsNotExist(err) {
			t.Fatalf("photo file %s should be deleted", key)
		}
	}
}

// TestConcurrentMutualLikes: two people liking each other at the same time
// must produce exactly one match.
func TestConcurrentMutualLikes(t *testing.T) {
	env := newTestEnv(t)
	for i := 0; i < 8; i++ {
		lat := 70.0 + float64(i)
		a := env.onboard(profileSpec{name: "Paire", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: 20})
		b := env.onboard(profileSpec{name: "Paire", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: 20})
		var wg sync.WaitGroup
		results := make([]response, 2)
		for j, pair := range [][2]*client{{a, b}, {b, a}} {
			wg.Add(1)
			go func(j int, from, to *client) {
				defer wg.Done()
				results[j] = from.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": to.userID, "action": "like"})
			}(j, pair[0], pair[1])
		}
		wg.Wait()
		matched := 0
		for _, r := range results {
			if r.status != http.StatusCreated {
				t.Fatalf("unexpected status %d: %s", r.status, r.raw)
			}
			if r.get("matched") == true {
				matched++
			}
		}
		var count int
		if err := env.pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		`, a.userID, b.userID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 || matched != 1 {
			t.Fatalf("pair %d: expected exactly one match, got rows=%d matchedResponses=%d", i, count, matched)
		}
	}
}

func TestBodyLimitCannotBeBypassedWithMultipartHeader(t *testing.T) {
	env := newTestEnv(t)
	c := env.anonymous()
	big := strings.NewReader(`{"email":"a@b.co","password":"` + strings.Repeat("x", 3<<20) + `"}`)
	req, _ := http.NewRequest(http.MethodPost, env.server.URL+"/auth/login", big)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	if res := c.send(req); res.status != http.StatusBadRequest && res.status != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected the oversized body to be rejected, got %d: %s", res.status, res.raw)
	}
}

func TestInvalidChatCursor(t *testing.T) {
	env := newTestEnv(t)
	a := env.onboard(profileSpec{name: "Cura", gender: "woman", interestedIn: []string{"man"}, lat: -60, lng: -60})
	b := env.onboard(profileSpec{name: "Curb", gender: "man", interestedIn: []string{"woman"}, lat: -60, lng: -60})
	a.expect(a.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": b.userID, "action": "like"}), http.StatusCreated)
	matchID := b.expect(b.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": a.userID, "action": "like"}), http.StatusCreated).str("match", "id")
	res := a.expect(a.do(http.MethodGet, "/matches/"+matchID+"/messages?before=00000000-0000-0000-0000-000000000000", nil), http.StatusBadRequest)
	if res.str("code") != "invalid_cursor" {
		t.Fatalf("unexpected %s", res.raw)
	}
}

func TestRateLimitOnLogin(t *testing.T) {
	env := newTestEnv(t)
	c := env.anonymous()
	limited := false
	for i := 0; i < 15; i++ {
		res := c.do(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@meetsme.test", "password": "Password123"})
		if res.status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("expected brute-force attempts to be rate limited")
	}
}
