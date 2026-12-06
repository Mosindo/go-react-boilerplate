package app

import (
	"context"
	"encoding/json"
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

func TestHealth(t *testing.T) {
	e := setup(t)
	e.expect(e.do("GET", "/health", nil, ""), http.StatusOK)
}

func TestAuthLifecycle(t *testing.T) {
	e := setup(t)
	m := e.register("auth")

	// Email normalization and duplicate detection.
	e.expect(e.do("POST", "/auth/register", map[string]string{"email": "  " + strings.ToUpper(m.Email) + " ", "password": "Password123"}, ""), http.StatusConflict)
	e.expect(e.do("POST", "/auth/register", map[string]string{"email": "weak@test.invalid", "password": "password"}, ""), http.StatusBadRequest)
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": m.Email, "password": "WrongPass1"}, ""), http.StatusUnauthorized)
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": "nobody@test.invalid", "password": "WrongPass1"}, ""), http.StatusUnauthorized)

	var login session
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": strings.ToUpper(m.Email), "password": m.Password}, ""), http.StatusOK).decode(t, &login)
	e.expect(e.do("GET", "/me", nil, login.AccessToken), http.StatusOK)

	// Refresh rotates and the old refresh token cannot be replayed.
	var refreshed session
	e.expect(e.do("POST", "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, ""), http.StatusOK).decode(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	e.expect(e.do("POST", "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, ""), http.StatusUnauthorized)

	// Logout revokes the session: the still-unexpired access token stops working.
	e.expect(e.do("POST", "/auth/logout", map[string]string{"refreshToken": refreshed.RefreshToken}, ""), http.StatusNoContent)
	e.expect(e.do("GET", "/me", nil, refreshed.AccessToken), http.StatusUnauthorized)
	e.expect(e.do("GET", "/me", nil, m.AccessToken), http.StatusOK)
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	e := setup(t)
	for _, route := range [][2]string{
		{"GET", "/me"}, {"GET", "/profile"}, {"GET", "/discovery"}, {"GET", "/conversations"},
		{"GET", "/notifications"}, {"GET", "/photos"}, {"GET", "/blocks"}, {"POST", "/reports"},
	} {
		e.expect(e.do(route[0], route[1], nil, ""), http.StatusUnauthorized)
		e.expect(e.do(route[0], route[1], nil, "garbage.token.value"), http.StatusUnauthorized)
	}
}

func TestPasswordReset(t *testing.T) {
	e := setup(t)
	m := e.register("reset")

	// Unknown e-mails get the same answer (no account enumeration).
	e.expect(e.do("POST", "/auth/password/forgot", map[string]string{"email": "ghost@test.invalid"}, ""), http.StatusAccepted)
	e.expect(e.do("POST", "/auth/password/forgot", map[string]string{"email": m.Email}, ""), http.StatusAccepted)
	code := e.mailer.code(t, m.Email)

	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": m.Email, "code": "WRONG123", "newPassword": "NewPassword9"}, ""), http.StatusBadRequest)
	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": m.Email, "code": strings.ToLower(code), "newPassword": "NewPassword9"}, ""), http.StatusNoContent)
	// Codes are single use and every session is revoked.
	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": m.Email, "code": code, "newPassword": "OtherPass9"}, ""), http.StatusBadRequest)
	e.expect(e.do("GET", "/me", nil, m.AccessToken), http.StatusUnauthorized)
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": m.Email, "password": "NewPassword9"}, ""), http.StatusOK)
}

func TestResetCodeLocksAfterTooManyAttempts(t *testing.T) {
	e := setup(t)
	m := e.register("bruteforce")
	e.expect(e.do("POST", "/auth/password/forgot", map[string]string{"email": m.Email}, ""), http.StatusAccepted)
	code := e.mailer.code(t, m.Email)
	for i := 0; i < 5; i++ {
		e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": m.Email, "code": "BAD" + code[3:] + "X", "newPassword": "NewPassword9"}, ""), http.StatusBadRequest)
	}
	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": m.Email, "code": code, "newPassword": "NewPassword9"}, ""), http.StatusBadRequest)
}

func TestProfileOnboardingAndValidation(t *testing.T) {
	e := setup(t)
	m := e.register("profile")

	var mine struct {
		Profile    *map[string]any `json:"profile"`
		IsComplete bool            `json:"isComplete"`
	}
	e.expect(e.do("GET", "/profile", nil, m.AccessToken), http.StatusOK).decode(t, &mine)
	if mine.Profile != nil || mine.IsComplete {
		t.Fatal("new account must not have a profile")
	}

	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	e.expect(e.do("PUT", "/profile", map[string]any{"firstName": "Zoé", "birthDate": minor, "gender": "woman", "interestedIn": []string{"man"}}, m.AccessToken), http.StatusBadRequest)
	e.expect(e.do("PUT", "/profile", map[string]any{"firstName": "Zoé", "birthDate": "1990-01-01", "gender": "woman", "interestedIn": []string{"man"}, "interests": []string{"not-an-interest"}}, m.AccessToken), http.StatusBadRequest)
	// Photos and location require a profile first.
	e.expect(e.upload("POST", "/photos", pngBytes(t, 300, 300), m.AccessToken), http.StatusConflict)

	var interests struct {
		Interests []struct{ Slug string } `json:"interests"`
	}
	e.expect(e.do("GET", "/interests", nil, m.AccessToken), http.StatusOK).decode(t, &interests)
	if len(interests.Interests) < 20 {
		t.Fatalf("expected seeded interests, got %d", len(interests.Interests))
	}

	e.expect(e.do("PUT", "/profile", map[string]any{
		"firstName": " Zoé ", "birthDate": "1990-01-01", "gender": "woman", "interestedIn": []string{"man", "woman"},
		"ageMin": 25, "ageMax": 40, "maxDistanceKm": 15, "lookingFor": "serious",
		"interests": []string{"hiking", "coffee"}, "bio": "Hello",
	}, m.AccessToken), http.StatusOK).decode(t, &mine)
	if mine.IsComplete {
		t.Fatal("profile without photo must not be complete")
	}

	e.expect(e.do("PUT", "/profile/location", map[string]float64{"latitude": 48.856613, "longitude": 2.352222}, m.AccessToken), http.StatusNoContent)
	var lat, lon float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, m.User.ID).Scan(&lat, &lon); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lon != 2.35 {
		t.Fatalf("exact coordinates must not be stored, got %v,%v", lat, lon)
	}
	e.expect(e.do("PUT", "/profile/location", map[string]float64{"latitude": 123, "longitude": 2}, m.AccessToken), http.StatusBadRequest)

	e.expect(e.upload("POST", "/photos", pngBytes(t, 300, 300), m.AccessToken), http.StatusCreated)
	e.expect(e.do("GET", "/profile", nil, m.AccessToken), http.StatusOK).decode(t, &mine)
	if !mine.IsComplete {
		t.Fatal("profile with a photo must be complete")
	}
}

func TestPhotoManagement(t *testing.T) {
	e := setup(t)
	m := e.onboard("photos", profileSpec{name: "Paul", gender: "man", interestedIn: []string{"woman"}, lat: 45.76, lon: 4.83})

	// Dangerous or invalid uploads are rejected.
	e.expect(e.upload("POST", "/photos", []byte("<script>alert(1)</script>"), m.AccessToken), http.StatusUnsupportedMediaType)
	e.expect(e.upload("POST", "/photos", pngBytes(t, 50, 50), m.AccessToken), http.StatusBadRequest)

	for i := 0; i < 5; i++ {
		e.expect(e.upload("POST", "/photos", pngBytes(t, 300, 300), m.AccessToken), http.StatusCreated)
	}
	e.expect(e.upload("POST", "/photos", pngBytes(t, 300, 300), m.AccessToken), http.StatusConflict)

	var list struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	e.expect(e.do("GET", "/photos", nil, m.AccessToken), http.StatusOK).decode(t, &list)
	if len(list.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(list.Photos))
	}

	// Reorder: last photo becomes the main one.
	ids := []string{list.Photos[5].ID}
	for _, p := range list.Photos[:5] {
		ids = append(ids, p.ID)
	}
	e.expect(e.do("PUT", "/photos/order", map[string]any{"photoIds": ids}, m.AccessToken), http.StatusOK).decode(t, &list)
	if list.Photos[0].ID != ids[0] {
		t.Fatal("reorder did not apply")
	}
	e.expect(e.do("PUT", "/photos/order", map[string]any{"photoIds": ids[:3]}, m.AccessToken), http.StatusBadRequest)

	// Signed media URL works, tampering does not.
	res := e.do("GET", list.Photos[0].URL, nil, "")
	e.expect(res, http.StatusOK)
	if !strings.HasPrefix(string(res.Body[:3]), "\xff\xd8\xff") {
		t.Fatal("served image must be a re-encoded JPEG")
	}
	e.expect(e.do("GET", list.Photos[0].URL+"x", nil, ""), http.StatusNotFound)
	e.expect(e.do("GET", trimQuery(list.Photos[0].URL), nil, ""), http.StatusNotFound)

	// Replace keeps the position, delete compacts positions and removes the file.
	e.expect(e.upload("PUT", "/photos/"+list.Photos[0].ID, pngBytes(t, 640, 480), m.AccessToken), http.StatusOK)
	e.expect(e.do("DELETE", "/photos/"+list.Photos[0].ID, nil, m.AccessToken), http.StatusNoContent)
	e.expect(e.do("GET", "/photos", nil, m.AccessToken), http.StatusOK).decode(t, &list)
	if len(list.Photos) != 5 || list.Photos[0].Position != 0 || list.Photos[4].Position != 4 {
		t.Fatalf("positions not compacted: %+v", list.Photos)
	}

	// Other members cannot touch my photos.
	other := e.onboard("intruder", profileSpec{name: "Ivan", gender: "man", interestedIn: []string{"woman"}, lat: 45.76, lon: 4.83})
	e.expect(e.do("DELETE", "/photos/"+list.Photos[0].ID, nil, other.AccessToken), http.StatusNotFound)

	var files int
	_ = filepath.Walk(e.uploads, func(_ string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			files++
		}
		return nil
	})
	if files != 6 { // 5 for m + 1 for other
		t.Fatalf("expected 6 files on disk, got %d", files)
	}
}

func TestDiscoveryRespectsPreferencesAndHistory(t *testing.T) {
	e := setup(t)
	alice := e.onboard("alice", profileSpec{name: "Alice", gender: "woman", interestedIn: []string{"man"}, lat: 48.8566, lon: 2.3522, interests: []string{"hiking", "coffee"}})
	bob := e.onboard("bob", profileSpec{name: "Bob", gender: "man", interestedIn: []string{"woman"}, lat: 48.87, lon: 2.36, interests: []string{"hiking"}})
	carl := e.onboard("carl", profileSpec{name: "Carl", gender: "man", interestedIn: []string{"man"}, lat: 48.86, lon: 2.35})       // not interested in women
	diane := e.onboard("diane", profileSpec{name: "Diane", gender: "woman", interestedIn: []string{"man"}, lat: 48.86, lon: 2.35})  // wrong gender for Alice
	eric := e.onboard("eric", profileSpec{name: "Eric", gender: "man", interestedIn: []string{"woman"}, lat: 43.2965, lon: 5.3698}) // Marseille, too far
	fred := e.onboard("fred", profileSpec{name: "Fred", gender: "man", interestedIn: []string{"woman"}, lat: 48.85, lon: 2.34, birthDate: "1950-01-01"})
	e.expect(e.do("PUT", "/profile", map[string]any{"firstName": "Fred", "birthDate": "1950-01-01", "gender": "man", "interestedIn": []string{"woman"}, "ageMin": 60, "ageMax": 99}, fred.AccessToken), http.StatusOK)

	deck := e.deck(alice.AccessToken)
	if !containsCard(deck, bob.User.ID) {
		t.Fatal("compatible member must be proposed")
	}
	for _, excluded := range []member{carl, diane, eric, fred, alice} {
		if containsCard(deck, excluded.User.ID) {
			t.Fatalf("member %s must not be proposed", excluded.Email)
		}
	}
	for _, c := range deck {
		if c.UserID == bob.User.ID {
			if c.DistanceKm == nil || *c.DistanceKm < 1 || *c.DistanceKm > 5 {
				t.Fatalf("unexpected approximate distance %v", c.DistanceKm)
			}
			if len(c.Photos) != 1 || len(c.Interests) != 1 || c.Age < 18 {
				t.Fatalf("incomplete card: %+v", c)
			}
		}
	}

	// Paused profiles disappear from discovery.
	e.expect(e.do("PUT", "/profile/visibility", map[string]bool{"isVisible": false}, bob.AccessToken), http.StatusNoContent)
	if containsCard(e.deck(alice.AccessToken), bob.User.ID) {
		t.Fatal("paused profile must be hidden")
	}
	e.expect(e.do("PUT", "/profile/visibility", map[string]bool{"isVisible": true}, bob.AccessToken), http.StatusNoContent)

	// Passing removes the profile for good, and repeated swipes are rejected.
	e.expect(e.do("POST", "/discovery/"+bob.User.ID+"/pass", nil, alice.AccessToken), http.StatusOK)
	if containsCard(e.deck(alice.AccessToken), bob.User.ID) {
		t.Fatal("processed profile must not reappear")
	}
	e.expect(e.do("POST", "/discovery/"+bob.User.ID+"/like", nil, alice.AccessToken), http.StatusConflict)
	e.expect(e.do("POST", "/discovery/"+alice.User.ID+"/like", nil, alice.AccessToken), http.StatusNotFound)

	// A member without a complete profile cannot browse.
	fresh := e.register("fresh")
	e.expect(e.do("GET", "/discovery", nil, fresh.AccessToken), http.StatusConflict)
}

func TestMatchingAndNotifications(t *testing.T) {
	e := setup(t)
	a, b, conversationID := e.pair()
	if conversationID == "" {
		t.Fatal("a match must open a conversation")
	}
	e.expect(e.do("POST", "/discovery/"+b.User.ID+"/like", nil, a.AccessToken), http.StatusConflict)

	var count int
	if err := e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 match, got %d", count)
	}

	for _, m := range []member{a, b} {
		var notifs struct {
			Notifications []struct {
				ID   string            `json:"id"`
				Type string            `json:"type"`
				Data map[string]string `json:"data"`
			} `json:"notifications"`
			UnreadCount int `json:"unreadCount"`
		}
		e.expect(e.do("GET", "/notifications", nil, m.AccessToken), http.StatusOK).decode(t, &notifs)
		if notifs.UnreadCount != 1 || notifs.Notifications[0].Type != "match" || notifs.Notifications[0].Data["conversationId"] != conversationID {
			t.Fatalf("expected one match notification, got %+v", notifs)
		}
		e.expect(e.do("POST", "/notifications/"+notifs.Notifications[0].ID+"/read", nil, b.AccessToken), map[bool]int{true: http.StatusNoContent, false: http.StatusNotFound}[m.User.ID == b.User.ID])
	}
	e.expect(e.do("POST", "/notifications/read-all", nil, a.AccessToken), http.StatusNoContent)

	// Unmatch deletes the conversation for both.
	var match struct {
		MatchID string `json:"matchId"`
	}
	e.expect(e.do("GET", "/conversations/"+conversationID, nil, a.AccessToken), http.StatusOK).decode(t, &match)
	e.expect(e.do("DELETE", "/matches/"+match.MatchID, nil, b.AccessToken), http.StatusNoContent)
	e.expect(e.do("GET", "/conversations/"+conversationID, nil, a.AccessToken), http.StatusNotFound)
	if containsCard(e.deck(a.AccessToken), b.User.ID) {
		t.Fatal("unmatched member must not come back in discovery")
	}
}

func TestSimultaneousLikesCreateOneMatch(t *testing.T) {
	e := setup(t)
	for round := 0; round < 5; round++ {
		a := e.onboard("race-a", profileSpec{name: "Ana", gender: "woman", interestedIn: []string{"man"}, lat: 50.63, lon: 3.06})
		b := e.onboard("race-b", profileSpec{name: "Ben", gender: "man", interestedIn: []string{"woman"}, lat: 50.63, lon: 3.06})
		var wg sync.WaitGroup
		results := make([]response, 2)
		for i, pair := range [][2]member{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to member) {
				defer wg.Done()
				results[i] = e.do("POST", "/discovery/"+to.User.ID+"/like", nil, from.AccessToken)
			}(i, pair[0], pair[1])
		}
		wg.Wait()
		matched := 0
		for _, r := range results {
			e.expect(r, http.StatusOK)
			var s swipeResult
			r.decode(t, &s)
			if s.Matched {
				matched++
			}
		}
		if matched != 1 {
			t.Fatalf("round %d: exactly one of the two likes must report the match, got %d", round, matched)
		}
		var count int
		_ = e.pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		`, a.User.ID, b.User.ID).Scan(&count)
		if count != 1 {
			t.Fatalf("round %d: expected 1 match row, got %d", round, count)
		}
	}
}

type messagesPage struct {
	Messages []struct {
		ID       string    `json:"id"`
		SenderID string    `json:"senderId"`
		Body     string    `json:"body"`
		Created  time.Time `json:"createdAt"`
	} `json:"messages"`
	HasMore         bool       `json:"hasMore"`
	OtherLastReadAt *time.Time `json:"otherLastReadAt"`
}

type conversationList struct {
	Conversations []struct {
		ID          string `json:"id"`
		UnreadCount int    `json:"unreadCount"`
		Profile     card   `json:"profile"`
		LastMessage *struct {
			Body string `json:"body"`
		} `json:"lastMessage"`
	} `json:"conversations"`
}

func TestChatPermissionsReadStateAndPagination(t *testing.T) {
	e := setup(t)
	a, b, conv := e.pair()
	outsider := e.onboard("outsider", profileSpec{name: "Olga", gender: "woman", interestedIn: []string{"man"}, lat: 48.85, lon: 2.35})

	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "   "}, a.AccessToken), http.StatusBadRequest)
	for i := 0; i < 35; i++ {
		e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "Salut " + string(rune('A'+i%26))}, a.AccessToken), http.StatusCreated)
	}

	// Outsiders can neither read, write, mark read nor even learn the conversation exists.
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, outsider.AccessToken), http.StatusNotFound)
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "intrusion"}, outsider.AccessToken), http.StatusNotFound)
	e.expect(e.do("POST", "/conversations/"+conv+"/read", nil, outsider.AccessToken), http.StatusNotFound)
	e.expect(e.do("GET", "/conversations/"+conv, nil, outsider.AccessToken), http.StatusNotFound)
	e.expect(e.do("DELETE", "/conversations/"+conv, nil, outsider.AccessToken), http.StatusNotFound)

	var list conversationList
	e.expect(e.do("GET", "/conversations", nil, b.AccessToken), http.StatusOK).decode(t, &list)
	if len(list.Conversations) != 1 || list.Conversations[0].UnreadCount != 35 || list.Conversations[0].Profile.FirstName != "Alice" {
		t.Fatalf("unexpected conversation list: %+v", list)
	}

	var page messagesPage
	e.expect(e.do("GET", "/conversations/"+conv+"/messages?limit=30", nil, b.AccessToken), http.StatusOK).decode(t, &page)
	if len(page.Messages) != 30 || !page.HasMore || page.OtherLastReadAt == nil {
		t.Fatalf("unexpected first page: %d messages, hasMore=%v", len(page.Messages), page.HasMore)
	}
	last := page.Messages[len(page.Messages)-1].ID
	var older messagesPage
	e.expect(e.do("GET", "/conversations/"+conv+"/messages?limit=30&before="+last, nil, b.AccessToken), http.StatusOK).decode(t, &older)
	if len(older.Messages) != 5 || older.HasMore {
		t.Fatalf("unexpected second page: %d messages, hasMore=%v", len(older.Messages), older.HasMore)
	}

	e.expect(e.do("POST", "/conversations/"+conv+"/read", nil, b.AccessToken), http.StatusOK)
	e.expect(e.do("GET", "/conversations", nil, b.AccessToken), http.StatusOK).decode(t, &list)
	if list.Conversations[0].UnreadCount != 0 {
		t.Fatal("unread count must reset after reading")
	}
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, a.AccessToken), http.StatusOK).decode(t, &page)
	if page.OtherLastReadAt == nil || page.OtherLastReadAt.Before(page.Messages[0].Created) {
		t.Fatal("sender must see the read receipt")
	}

	// Local deletion hides history for one participant only, until a new message arrives.
	e.expect(e.do("DELETE", "/conversations/"+conv, nil, b.AccessToken), http.StatusNoContent)
	e.expect(e.do("GET", "/conversations", nil, b.AccessToken), http.StatusOK).decode(t, &list)
	if len(list.Conversations) != 0 {
		t.Fatal("hidden conversation must not be listed")
	}
	e.expect(e.do("GET", "/conversations", nil, a.AccessToken), http.StatusOK).decode(t, &list)
	if len(list.Conversations) != 1 {
		t.Fatal("the other participant keeps the conversation")
	}
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "Toujours là ?"}, a.AccessToken), http.StatusCreated)
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, b.AccessToken), http.StatusOK).decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].Body != "Toujours là ?" {
		t.Fatalf("only messages after the local deletion must be visible, got %d", len(page.Messages))
	}
}

func TestRealtimeDelivery(t *testing.T) {
	e := setup(t)
	a, b, conv := e.pair()
	server := httptest.NewServer(e.router)
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	// Invalid token is refused.
	bad, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = bad.WriteJSON(map[string]string{"type": "auth", "token": "nope"})
	_ = bad.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := bad.ReadMessage(); err == nil {
		t.Fatal("expected the server to close an unauthenticated socket")
	}
	bad.Close()

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": b.AccessToken}); err != nil {
		t.Fatal(err)
	}
	readEvent := func() map[string]any {
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, raw, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("read event: %v", err)
		}
		var ev map[string]any
		_ = json.Unmarshal(raw, &ev)
		return ev
	}
	if ev := readEvent(); ev["type"] != "ready" {
		t.Fatalf("expected ready event, got %v", ev)
	}

	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "En direct"}, a.AccessToken), http.StatusCreated)
	ev := readEvent()
	data, _ := ev["data"].(map[string]any)
	if ev["type"] != "message.new" || data["body"] != "En direct" || data["conversationId"] != conv {
		t.Fatalf("unexpected realtime event %v", ev)
	}
}

func TestBlockingAndReporting(t *testing.T) {
	e := setup(t)
	a, b, conv := e.pair()

	// Matched members can see each other's profile.
	e.expect(e.do("GET", "/profiles/"+b.User.ID, nil, a.AccessToken), http.StatusOK)

	e.expect(e.do("POST", "/blocks", map[string]string{"userId": a.User.ID}, a.AccessToken), http.StatusBadRequest)
	e.expect(e.do("POST", "/blocks", map[string]string{"userId": b.User.ID}, a.AccessToken), http.StatusNoContent)
	e.expect(e.do("POST", "/blocks", map[string]string{"userId": b.User.ID}, a.AccessToken), http.StatusNoContent) // idempotent

	// The block ends the match and severs every channel, in both directions.
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, b.AccessToken), http.StatusNotFound)
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "?"}, b.AccessToken), http.StatusNotFound)
	e.expect(e.do("GET", "/profiles/"+a.User.ID, nil, b.AccessToken), http.StatusNotFound)
	e.expect(e.do("GET", "/profiles/"+b.User.ID, nil, a.AccessToken), http.StatusNotFound)

	var blocked struct {
		Blocked []struct {
			UserID string `json:"userId"`
		} `json:"blocked"`
	}
	e.expect(e.do("GET", "/blocks", nil, a.AccessToken), http.StatusOK).decode(t, &blocked)
	if len(blocked.Blocked) != 1 || blocked.Blocked[0].UserID != b.User.ID {
		t.Fatalf("unexpected block list %+v", blocked)
	}
	e.expect(e.do("DELETE", "/blocks/"+b.User.ID, nil, a.AccessToken), http.StatusNoContent)

	// Reporting stores the report and blocks the reported member.
	c := e.onboard("creep", profileSpec{name: "Carl", gender: "man", interestedIn: []string{"woman"}, lat: 48.85, lon: 2.35})
	e.expect(e.do("POST", "/reports", map[string]string{"userId": c.User.ID, "reason": "nonsense"}, a.AccessToken), http.StatusBadRequest)
	e.expect(e.do("POST", "/reports", map[string]string{"userId": c.User.ID, "reason": "harassment", "details": "Messages insistants"}, a.AccessToken), http.StatusCreated)
	if containsCard(e.deck(a.AccessToken), c.User.ID) {
		t.Fatal("reported member must be hidden from the reporter")
	}
	if containsCard(e.deck(c.AccessToken), a.User.ID) {
		t.Fatal("reporter must be hidden from the reported member")
	}
	var reports int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reported_id = $1 AND reason = 'harassment'`, c.User.ID).Scan(&reports)
	if reports != 1 {
		t.Fatal("report must be stored for moderation")
	}
}

func TestAccountDeletionRemovesData(t *testing.T) {
	e := setup(t)
	a, b, conv := e.pair()
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "Bye"}, a.AccessToken), http.StatusCreated)

	e.expect(e.do("DELETE", "/me", map[string]string{"password": "WrongPass1"}, a.AccessToken), http.StatusForbidden)
	e.expect(e.do("DELETE", "/me", map[string]string{"password": a.Password}, a.AccessToken), http.StatusNoContent)

	e.expect(e.do("GET", "/me", nil, a.AccessToken), http.StatusUnauthorized)
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": a.Email, "password": a.Password}, ""), http.StatusUnauthorized)
	e.expect(e.do("GET", "/conversations/"+conv, nil, b.AccessToken), http.StatusNotFound)

	ctx := context.Background()
	for _, table := range []string{"profiles", "photos", "swipes", "user_interests", "notifications", "sessions"} {
		var n int
		column := "user_id"
		if table == "swipes" {
			column = "swiper_id"
		}
		if err := e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM `+table+` WHERE `+column+` = $1`, a.User.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s still holds %d rows for the deleted account", table, n)
		}
	}
	var messages int
	_ = e.pool.QueryRow(ctx, `SELECT COUNT(*) FROM messages WHERE sender_id = $1`, a.User.ID).Scan(&messages)
	if messages != 0 {
		t.Fatal("messages of the deleted account must be removed")
	}

	var files int
	_ = filepath.Walk(e.uploads, func(_ string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			files++
		}
		return nil
	})
	if files != 1 {
		t.Fatalf("only the remaining member's photo should stay on disk, found %d files", files)
	}
}
