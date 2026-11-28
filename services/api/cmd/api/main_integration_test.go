package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHealth(t *testing.T) {
	env := setupEnv(t)
	env.expect(env.do(http.MethodGet, "/health", "", nil), http.StatusOK, "health")
}

func TestAuthLifecycle(t *testing.T) {
	env := setupEnv(t)
	email := env.uniqueEmail("auth")

	r := env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": testPassword})
	env.expect(r, http.StatusCreated, "register")
	var auth authResult
	r.decode(t, &auth)
	if auth.User.Email != email {
		t.Fatalf("email must be normalised, got %q", auth.User.Email)
	}

	env.expect(env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword}), http.StatusConflict, "duplicate")
	env.expect(env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": env.uniqueEmail("weak"), "password": "passwordonly"}), http.StatusBadRequest, "weak password")
	env.expect(env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "not-an-email", "password": testPassword}), http.StatusBadRequest, "invalid email")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "Wrong12345"}), http.StatusUnauthorized, "wrong password")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": "nobody_" + email, "password": testPassword}), http.StatusUnauthorized, "unknown email")

	r = env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": testPassword})
	env.expect(r, http.StatusOK, "login")
	var login authResult
	r.decode(t, &login)

	r = env.do(http.MethodGet, "/me", login.AccessToken, nil)
	env.expect(r, http.StatusOK, "me")
	if !strings.Contains(string(r.Body), email) {
		t.Fatalf("me should return the account email: %s", r.Body)
	}
	env.expect(env.do(http.MethodGet, "/me", "", nil), http.StatusUnauthorized, "me without token")
	env.expect(env.do(http.MethodGet, "/me", "garbage.token.value", nil), http.StatusUnauthorized, "me with garbage")

	// Refresh tokens rotate and are single use.
	r = env.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken})
	env.expect(r, http.StatusOK, "refresh")
	var refreshed authResult
	r.decode(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	env.expect(env.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}), http.StatusUnauthorized, "reused refresh token")

	// Logout revokes the session immediately, including its access token.
	env.expect(env.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}), http.StatusNoContent, "logout")
	env.expect(env.do(http.MethodGet, "/me", refreshed.AccessToken, nil), http.StatusUnauthorized, "access token after logout")
	env.expect(env.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": refreshed.RefreshToken}), http.StatusUnauthorized, "refresh after logout")

	// The registration session is unaffected.
	env.expect(env.do(http.MethodGet, "/me", auth.AccessToken, nil), http.StatusOK, "other session still valid")

	// Changing the password keeps the current session and revokes the others.
	env.expect(env.do(http.MethodPut, "/me/password", auth.AccessToken, map[string]string{"currentPassword": "Wrong12345", "newPassword": "NewPassword456"}), http.StatusForbidden, "change with wrong password")
	r = env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": testPassword})
	var other authResult
	r.decode(t, &other)
	env.expect(env.do(http.MethodPut, "/me/password", auth.AccessToken, map[string]string{"currentPassword": testPassword, "newPassword": "NewPassword456"}), http.StatusNoContent, "change password")
	env.expect(env.do(http.MethodGet, "/me", auth.AccessToken, nil), http.StatusOK, "current session kept")
	env.expect(env.do(http.MethodGet, "/me", other.AccessToken, nil), http.StatusUnauthorized, "other session revoked")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "NewPassword456"}), http.StatusOK, "login with new password")
}

func TestLoginIsRateLimited(t *testing.T) {
	env := setupEnv(t)
	email := env.uniqueEmail("ratelimit")
	limited := false
	for i := 0; i < 40; i++ {
		r := env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "Wrong12345"})
		if r.Status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("login brute force must be rate limited")
	}
}

func TestPasswordRecovery(t *testing.T) {
	env := setupEnv(t)
	m := env.register("recovery")

	env.expect(env.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": "unknown_" + m.Email}), http.StatusAccepted, "unknown email gets the same answer")
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": strings.ToUpper(m.Email)}), http.StatusAccepted, "forgot")
	code := env.mailer.code(t, m.Email)

	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": wrong, "password": "Recovered789"}), http.StatusBadRequest, "wrong code")
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "password": "Recovered789"}), http.StatusNoContent, "reset")
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "password": "Recovered000"}), http.StatusBadRequest, "code is single use")

	env.expect(env.do(http.MethodGet, "/me", m.Token, nil), http.StatusUnauthorized, "sessions revoked after reset")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": m.Email, "password": testPassword}), http.StatusUnauthorized, "old password")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": m.Email, "password": "Recovered789"}), http.StatusOK, "new password")

	// Brute force protection: the code dies after 5 wrong attempts.
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": m.Email}), http.StatusAccepted, "forgot again")
	code = env.mailer.code(t, m.Email)
	bad := "123456"
	if code == bad {
		bad = "654321"
	}
	for i := 0; i < 5; i++ {
		env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": bad, "password": "Another1234"})
	}
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "password": "Another1234"}), http.StatusBadRequest, "code locked after attempts")
}

func TestProfileOnboardingAndValidation(t *testing.T) {
	env := setupEnv(t)
	m := env.register("profile")

	cases := []struct {
		name string
		body map[string]any
	}{
		{"underage", map[string]any{"birthdate": time.Now().AddDate(-17, 0, 0).Format("2006-01-02")}},
		{"bad date", map[string]any{"birthdate": "12/05/1990"}},
		{"bad gender", map[string]any{"gender": "robot"}},
		{"bad name", map[string]any{"firstName": "<script>"}},
		{"long bio", map[string]any{"bio": strings.Repeat("a", 501)}},
		{"unknown interest", map[string]any{"interestIds": []int{32000}}},
		{"too many interests", map[string]any{"interestIds": []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}}},
	}
	for _, tc := range cases {
		env.expect(env.do(http.MethodPatch, "/profile/me", m.Token, tc.body), http.StatusUnprocessableEntity, tc.name)
	}

	r := env.do(http.MethodPatch, "/profile/me", m.Token, map[string]any{
		"firstName": "Zoé", "birthdate": "1995-02-03", "gender": "woman", "bio": "  Café & randos  ", "interestIds": []int{1, 2, 3},
	})
	env.expect(r, http.StatusOK, "valid profile")
	var profile struct {
		FirstName  string   `json:"firstName"`
		Bio        string   `json:"bio"`
		Age        *int     `json:"age"`
		IsComplete bool     `json:"isComplete"`
		Missing    []string `json:"missing"`
		Interests  []any    `json:"interests"`
	}
	r.decode(t, &profile)
	if profile.FirstName != "Zoé" || profile.Bio != "Café & randos" || profile.Age == nil || len(profile.Interests) != 3 {
		t.Fatalf("unexpected profile: %s", r.Body)
	}
	if profile.IsComplete {
		t.Fatal("profile without photo/location/preferences cannot be complete")
	}

	env.expect(env.do(http.MethodPut, "/profile/me/preferences", m.Token, map[string]any{
		"interestedIn": []string{"man"}, "ageMin": 30, "ageMax": 25, "maxDistanceKm": 20, "showDistance": true, "discoverable": true,
	}), http.StatusUnprocessableEntity, "inverted age range")
	env.expect(env.do(http.MethodPut, "/profile/me/preferences", m.Token, map[string]any{
		"interestedIn": []string{"man", "nonbinary"}, "ageMin": 25, "ageMax": 40, "maxDistanceKm": 20, "showDistance": false, "discoverable": true,
	}), http.StatusOK, "preferences")

	// Location is snapped to a ~1 km grid before storage.
	env.expect(env.do(http.MethodPut, "/profile/me/location", m.Token, map[string]float64{"latitude": 95, "longitude": 2}), http.StatusUnprocessableEntity, "latitude out of range")
	env.expect(env.do(http.MethodPut, "/profile/me/location", m.Token, map[string]float64{"latitude": 48.856613, "longitude": 2.352222}), http.StatusOK, "location")
	var lat, lng float64
	if err := env.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, m.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("location must be snapped, got %v,%v", lat, lng)
	}

	// Photos: validation, limit, order, replace, delete.
	env.expect(env.upload(http.MethodPost, "/profile/me/photos", m.Token, []byte("<html>not an image</html>")), http.StatusUnprocessableEntity, "html upload")
	env.expect(env.upload(http.MethodPost, "/profile/me/photos", m.Token, pngBytes(t, 50, 50, 0)), http.StatusUnprocessableEntity, "tiny image")
	type photosResp struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	var photos photosResp
	for i := 0; i < 6; i++ {
		r := env.upload(http.MethodPost, "/profile/me/photos", m.Token, pngBytes(t, 300+i, 300, uint8(i*30)))
		env.expect(r, http.StatusCreated, "upload")
		r.decode(t, &photos)
	}
	if len(photos.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(photos.Photos))
	}
	env.expect(env.upload(http.MethodPost, "/profile/me/photos", m.Token, pngBytes(t, 300, 300, 1)), http.StatusConflict, "7th photo")

	r = env.do(http.MethodGet, "/profile/me", m.Token, nil)
	r.decode(t, &profile)
	if !profile.IsComplete || len(profile.Missing) != 0 {
		t.Fatalf("profile should be complete now: %s", r.Body)
	}

	ids := []string{}
	for i := len(photos.Photos) - 1; i >= 0; i-- {
		ids = append(ids, photos.Photos[i].ID)
	}
	env.expect(env.do(http.MethodPut, "/profile/me/photos/order", m.Token, map[string]any{"photoIds": ids[:3]}), http.StatusBadRequest, "partial order")
	env.expect(env.do(http.MethodPut, "/profile/me/photos/order", m.Token, map[string]any{"photoIds": append(ids[:5:5], ids[0])}), http.StatusBadRequest, "duplicate in order")
	r = env.do(http.MethodPut, "/profile/me/photos/order", m.Token, map[string]any{"photoIds": ids})
	env.expect(r, http.StatusOK, "reorder")
	r.decode(t, &photos)
	if photos.Photos[0].ID != ids[0] {
		t.Fatal("first photo of the new order must become primary")
	}

	oldURL := photos.Photos[0].URL
	r = env.upload(http.MethodPut, "/profile/me/photos/"+ids[0], m.Token, pngBytes(t, 640, 480, 200))
	env.expect(r, http.StatusOK, "replace")
	r.decode(t, &photos)
	if photos.Photos[0].ID != ids[0] || photos.Photos[0].URL == oldURL {
		t.Fatal("replace must keep position and change the file")
	}
	env.expect(env.do(http.MethodGet, oldURL, "", nil), http.StatusNotFound, "replaced file deleted")

	r = env.do(http.MethodDelete, "/profile/me/photos/"+ids[0], m.Token, nil)
	env.expect(r, http.StatusOK, "delete photo")
	r.decode(t, &photos)
	if len(photos.Photos) != 5 {
		t.Fatalf("expected 5 photos after delete, got %d", len(photos.Photos))
	}
	for i, p := range photos.Photos {
		if p.Position != i {
			t.Fatalf("positions must stay contiguous: %+v", photos.Photos)
		}
	}

	// Another user's photo cannot be touched.
	intruder := env.register("intruder")
	env.expect(env.do(http.MethodDelete, "/profile/me/photos/"+photos.Photos[0].ID, intruder.Token, nil), http.StatusNotFound, "delete someone else's photo")
	env.expect(env.upload(http.MethodPut, "/profile/me/photos/"+photos.Photos[0].ID, intruder.Token, pngBytes(t, 300, 300, 9)), http.StatusNotFound, "replace someone else's photo")
}

func TestMediaURLsAreSignedAndScrubbed(t *testing.T) {
	env := setupEnv(t)
	m := env.register("media")
	r := env.upload(http.MethodPost, "/profile/me/photos", m.Token, pngBytes(t, 400, 400, 50))
	env.expect(r, http.StatusCreated, "upload")
	var photos struct {
		Photos []struct {
			URL string `json:"url"`
		} `json:"photos"`
	}
	r.decode(t, &photos)
	signed := photos.Photos[0].URL

	r = env.do(http.MethodGet, signed, "", nil)
	env.expect(r, http.StatusOK, "signed media")
	if http.DetectContentType(r.Body) != "image/jpeg" {
		t.Fatal("media must be served as re-encoded JPEG")
	}

	u, _ := url.Parse(signed)
	q := u.Query()
	q.Set("sig", "AAAA"+q.Get("sig")[4:])
	env.expect(env.do(http.MethodGet, u.Path+"?"+q.Encode(), "", nil), http.StatusNotFound, "tampered signature")
	env.expect(env.do(http.MethodGet, u.Path, "", nil), http.StatusNotFound, "unsigned")
	env.expect(env.do(http.MethodGet, "/media/..%2F..%2Fetc%2Fpasswd?exp=9999999999&sig=x", "", nil), http.StatusNotFound, "traversal")
}

func TestDiscoveryMatchingAndChat(t *testing.T) {
	env := setupEnv(t)
	alice := env.createMember(persona{Name: "Alice", Gender: "woman", InterestedIn: []string{"man"}, Interests: []int{1, 2, 3}})
	bob := env.createMember(persona{Name: "Bob", Gender: "man", InterestedIn: []string{"woman"}, DLat: 0.05, Interests: []int{2, 3, 4}})
	carl := env.createMember(persona{Name: "Carl", Gender: "man", InterestedIn: []string{"woman"}, DLat: 3}) // ~330 km away
	dan := env.createMember(persona{Name: "Dan", Gender: "man", InterestedIn: []string{"man"}, DLat: 0.02})
	older := env.createMember(persona{Name: "Henri", Gender: "man", InterestedIn: []string{"woman"}, Birthdate: "1950-01-01", DLng: 0.03})
	env.expect(env.do(http.MethodPut, "/profile/me/preferences", older.Token, map[string]any{
		"interestedIn": []string{"woman"}, "ageMin": 60, "ageMax": 80, "maxDistanceKm": 50, "showDistance": true, "discoverable": true,
	}), http.StatusOK, "older prefs") // Alice is too young for Henri

	// Incomplete users cannot discover.
	newbie := env.register("newbie")
	env.expect(env.do(http.MethodGet, "/discovery", newbie.Token, nil), http.StatusConflict, "incomplete discovery")

	cards := env.discover(alice.Token)
	if !containsCard(cards, bob.ID) {
		t.Fatal("Alice should discover Bob")
	}
	for _, excluded := range []member{carl, dan, older, alice} {
		if containsCard(cards, excluded.ID) {
			t.Fatalf("Alice must not discover %s", excluded.Email)
		}
	}
	var bobCard card
	for _, c := range cards {
		if c.UserID == bob.ID {
			bobCard = c
		}
	}
	if bobCard.DistanceKm == nil || *bobCard.DistanceKm < 1 || *bobCard.DistanceKm > 10 || bobCard.Age < 18 || len(bobCard.Photos) != 1 {
		t.Fatalf("unexpected card %+v", bobCard)
	}
	shared := 0
	for _, i := range bobCard.Interests {
		if i.Shared {
			shared++
		}
	}
	if shared != 2 {
		t.Fatalf("expected 2 shared interests, got %d", shared)
	}
	raw := env.do(http.MethodGet, "/discovery", alice.Token, nil).Body
	for _, leak := range []string{bob.Email, "latitude", "birthdate", "email"} {
		if strings.Contains(string(raw), leak) {
			t.Fatalf("discovery leaks %q", leak)
		}
	}

	// Swipe rules.
	r, _ := env.swipe(alice.Token, alice.ID, "like")
	env.expect(r, http.StatusBadRequest, "self like")
	r, _ = env.swipe(alice.Token, dan.ID, "like")
	env.expect(r, http.StatusNotFound, "ineligible like")
	r, _ = env.swipe(alice.Token, carl.ID, "like")
	env.expect(r, http.StatusNotFound, "out of range like")
	env.expect(env.do(http.MethodPost, "/swipes", alice.Token, map[string]string{"targetUserId": bob.ID, "action": "superlike"}), http.StatusBadRequest, "unknown action")

	r, res := env.swipe(bob.Token, alice.ID, "like")
	env.expect(r, http.StatusCreated, "bob likes alice")
	if res.Matched {
		t.Fatal("no match yet")
	}
	r, _ = env.swipe(bob.Token, alice.ID, "like")
	env.expect(r, http.StatusConflict, "duplicate like")
	r, _ = env.swipe(bob.Token, alice.ID, "pass")
	env.expect(r, http.StatusConflict, "changing answer")

	// Realtime: Bob listens before Alice completes the match.
	events := env.listen(t, bob.Token)

	r, res = env.swipe(alice.Token, bob.ID, "like")
	env.expect(r, http.StatusCreated, "alice likes bob")
	if !res.Matched || res.Match == nil || res.Match.User.ID != bob.ID {
		t.Fatalf("expected a match with Bob: %s", r.Body)
	}
	conversationID := res.Match.ConversationID
	events.waitFor(t, "match.created")
	if n := env.countRows(`SELECT COUNT(*) FROM matches WHERE (user_a_id = $1 AND user_b_id = $2) OR (user_a_id = $2 AND user_b_id = $1)`, alice.ID, bob.ID); n != 1 {
		t.Fatalf("expected exactly one match, got %d", n)
	}
	if containsCard(env.discover(alice.Token), bob.ID) || containsCard(env.discover(bob.Token), alice.ID) {
		t.Fatal("matched profiles must not reappear in discovery")
	}
	if list := env.matches(bob.Token); len(list.Matches) != 1 || list.Matches[0].User.ID != alice.ID {
		t.Fatalf("Bob's matches should contain Alice: %+v", list)
	}

	// Profiles are visible to matches, never to ineligible users.
	env.expect(env.do(http.MethodGet, "/profiles/"+bob.ID, alice.Token, nil), http.StatusOK, "matched profile")
	env.expect(env.do(http.MethodGet, "/profiles/"+dan.ID, alice.Token, nil), http.StatusNotFound, "ineligible profile")
	env.expect(env.do(http.MethodGet, "/profiles/not-a-uuid", alice.Token, nil), http.StatusBadRequest, "invalid id")

	// Chat.
	clientID := "6f1c2a4e-8b7d-4c1e-9a3f-2b5d7e9f0a1c"
	path := "/conversations/" + conversationID + "/messages"
	env.expect(env.do(http.MethodPost, path, alice.Token, map[string]string{"body": "   "}), http.StatusUnprocessableEntity, "empty message")
	env.expect(env.do(http.MethodPost, path, alice.Token, map[string]string{"body": strings.Repeat("x", 2001)}), http.StatusUnprocessableEntity, "long message")
	r = env.do(http.MethodPost, path, alice.Token, map[string]string{"body": "Salut Bob !", "clientId": clientID})
	env.expect(r, http.StatusCreated, "send")
	var first struct {
		ID string `json:"id"`
	}
	r.decode(t, &first)
	r = env.do(http.MethodPost, path, alice.Token, map[string]string{"body": "Salut Bob !", "clientId": clientID})
	env.expect(r, http.StatusCreated, "idempotent retry")
	var retry struct {
		ID string `json:"id"`
	}
	r.decode(t, &retry)
	if retry.ID != first.ID {
		t.Fatal("retry with same clientId must return the same message")
	}
	events.waitFor(t, "message.created")
	env.expect(env.do(http.MethodPost, path, alice.Token, map[string]string{"body": "Tu fais quoi ce week-end ?"}), http.StatusCreated, "second message")

	list := env.matches(bob.Token)
	if list.Matches[0].UnreadCount != 2 || list.Matches[0].LastMessage == nil || list.Matches[0].LastMessage.Body != "Tu fais quoi ce week-end ?" {
		t.Fatalf("unexpected conversation summary: %+v", list.Matches[0])
	}

	var inbox struct {
		Notifications []struct {
			Type   string `json:"type"`
			IsRead bool   `json:"isRead"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	env.do(http.MethodGet, "/notifications", bob.Token, nil).decode(t, &inbox)
	if inbox.UnreadCount != 2 {
		t.Fatalf("Bob should have 1 match + 1 coalesced message notification, got %+v", inbox)
	}

	r = env.do(http.MethodGet, path, bob.Token, nil)
	env.expect(r, http.StatusOK, "list messages")
	var thread struct {
		Messages []struct {
			Body     string `json:"body"`
			SenderID string `json:"senderId"`
		} `json:"messages"`
	}
	r.decode(t, &thread)
	if len(thread.Messages) != 2 || thread.Messages[0].Body != "Tu fais quoi ce week-end ?" || thread.Messages[1].SenderID != alice.ID {
		t.Fatalf("unexpected thread %+v", thread)
	}

	// Pagination.
	r = env.do(http.MethodGet, path+"?limit=1", bob.Token, nil)
	var page struct {
		Messages   []any   `json:"messages"`
		NextCursor *string `json:"nextCursor"`
	}
	r.decode(t, &page)
	if len(page.Messages) != 1 || page.NextCursor == nil {
		t.Fatalf("expected one message and a cursor: %s", r.Body)
	}
	r = env.do(http.MethodGet, path+"?limit=1&cursor="+url.QueryEscape(*page.NextCursor), bob.Token, nil)
	r.decode(t, &page)
	if len(page.Messages) != 1 || page.NextCursor != nil {
		t.Fatalf("expected the last message: %s", r.Body)
	}

	env.expect(env.do(http.MethodPost, "/conversations/"+conversationID+"/read", bob.Token, nil), http.StatusOK, "mark read")
	if list := env.matches(bob.Token); list.Matches[0].UnreadCount != 0 {
		t.Fatal("unread count must reset")
	}
	env.do(http.MethodGet, "/notifications", bob.Token, nil).decode(t, &inbox)
	if inbox.UnreadCount != 0 {
		t.Fatalf("opening the conversation acknowledges its match and message notifications, got %d unread", inbox.UnreadCount)
	}
	r = env.do(http.MethodGet, path, alice.Token, nil)
	var aliceView struct {
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	r.decode(t, &aliceView)
	if aliceView.OtherLastReadAt == nil {
		t.Fatal("Alice should see Bob's read receipt")
	}

	// Strangers can never access the conversation.
	for _, stranger := range []member{carl, dan} {
		env.expect(env.do(http.MethodGet, path, stranger.Token, nil), http.StatusNotFound, "stranger reads")
		env.expect(env.do(http.MethodPost, path, stranger.Token, map[string]string{"body": "intrusion"}), http.StatusNotFound, "stranger writes")
		env.expect(env.do(http.MethodPost, "/conversations/"+conversationID+"/read", stranger.Token, nil), http.StatusNotFound, "stranger marks read")
	}

	// Hiding a conversation only affects the caller and lasts until a new message.
	env.expect(env.do(http.MethodDelete, "/conversations/"+conversationID, bob.Token, nil), http.StatusNoContent, "hide")
	if len(env.matches(bob.Token).Matches) != 0 {
		t.Fatal("hidden conversation must disappear for Bob")
	}
	if len(env.matches(alice.Token).Matches) != 1 {
		t.Fatal("hiding must not affect Alice")
	}
	time.Sleep(10 * time.Millisecond)
	env.expect(env.do(http.MethodPost, path, alice.Token, map[string]string{"body": "Tu es là ?"}), http.StatusCreated, "new message")
	if len(env.matches(bob.Token).Matches) != 1 {
		t.Fatal("a new message must bring the conversation back")
	}

	// Unmatch removes the conversation for both, and they never reappear.
	env.expect(env.do(http.MethodDelete, "/matches/"+res.Match.MatchID, carl.Token, nil), http.StatusNotFound, "stranger unmatch")
	env.expect(env.do(http.MethodDelete, "/matches/"+res.Match.MatchID, bob.Token, nil), http.StatusNoContent, "unmatch")
	events.waitFor(t, "match.removed")
	env.expect(env.do(http.MethodGet, path, alice.Token, nil), http.StatusNotFound, "conversation after unmatch")
	if len(env.matches(alice.Token).Matches) != 0 || containsCard(env.discover(alice.Token), bob.ID) {
		t.Fatal("unmatched users must not see each other again")
	}
	if n := env.countRows(`SELECT COUNT(*) FROM messages m JOIN conversations c ON c.id = m.conversation_id WHERE c.id = $1`, conversationID); n != 0 {
		t.Fatal("messages must be deleted with the match")
	}
}

func TestConcurrentMutualLikesCreateExactlyOneMatch(t *testing.T) {
	env := setupEnv(t)
	for i := 0; i < 8; i++ {
		a := env.createMember(persona{Name: "Ana", Gender: "woman", InterestedIn: []string{"man"}, DLat: float64(i) * 0.001})
		b := env.createMember(persona{Name: "Ben", Gender: "man", InterestedIn: []string{"woman"}, DLat: float64(i) * 0.001})
		var wg sync.WaitGroup
		results := make([]swipeResult, 2)
		statuses := make([]int, 2)
		for j, pair := range [][2]member{{a, b}, {b, a}} {
			wg.Add(1)
			go func(j int, from, to member) {
				defer wg.Done()
				r := env.do(http.MethodPost, "/swipes", from.Token, map[string]string{"targetUserId": to.ID, "action": "like"})
				statuses[j] = r.Status
				if r.Status == http.StatusCreated {
					json.Unmarshal(r.Body, &results[j])
				}
			}(j, pair[0], pair[1])
		}
		wg.Wait()
		if statuses[0] != http.StatusCreated || statuses[1] != http.StatusCreated {
			t.Fatalf("both likes must succeed: %v", statuses)
		}
		if results[0].Matched == results[1].Matched {
			t.Fatalf("exactly one of the two concurrent likes must report the match: %+v", results)
		}
		if n := env.countRows(`SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)`, a.ID, b.ID); n != 1 {
			t.Fatalf("expected one match, got %d", n)
		}
		if n := env.countRows(`SELECT COUNT(*) FROM conversations c JOIN matches m ON m.id = c.match_id WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)`, a.ID, b.ID); n != 1 {
			t.Fatalf("expected one conversation, got %d", n)
		}
	}
}

func TestBlockAndReport(t *testing.T) {
	env := setupEnv(t)
	frank := env.createMember(persona{Name: "Frank", Gender: "man", InterestedIn: []string{"woman"}})
	gina := env.createMember(persona{Name: "Gina", Gender: "woman", InterestedIn: []string{"man"}, DLng: 0.01})
	hugo := env.createMember(persona{Name: "Hugo", Gender: "man", InterestedIn: []string{"woman"}, DLng: 0.02})

	if !containsCard(env.discover(frank.Token), gina.ID) {
		t.Fatal("precondition: Frank discovers Gina")
	}
	env.expect(env.do(http.MethodPost, "/blocks", gina.Token, map[string]string{"userId": gina.ID}), http.StatusBadRequest, "self block")
	env.expect(env.do(http.MethodPost, "/blocks", gina.Token, map[string]string{"userId": frank.ID}), http.StatusNoContent, "block")
	env.expect(env.do(http.MethodPost, "/blocks", gina.Token, map[string]string{"userId": frank.ID}), http.StatusNoContent, "block is idempotent")
	if containsCard(env.discover(frank.Token), gina.ID) || containsCard(env.discover(gina.Token), frank.ID) {
		t.Fatal("blocked users must be hidden both ways")
	}
	env.expect(env.do(http.MethodGet, "/profiles/"+gina.ID, frank.Token, nil), http.StatusNotFound, "blocked profile")
	r, _ := env.swipe(frank.Token, gina.ID, "like")
	env.expect(r, http.StatusNotFound, "like blocked user")

	var blocks struct {
		Blocks []struct {
			UserID string `json:"userId"`
		} `json:"blocks"`
	}
	env.do(http.MethodGet, "/blocks", gina.Token, nil).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != frank.ID {
		t.Fatalf("unexpected block list %+v", blocks)
	}
	env.expect(env.do(http.MethodDelete, "/blocks/"+frank.ID, gina.Token, nil), http.StatusNoContent, "unblock")
	if !containsCard(env.discover(frank.Token), gina.ID) {
		t.Fatal("unblocked users can meet again")
	}

	// Blocking a match removes the match and the conversation.
	_, conversationID := env.match(hugo, gina)
	env.expect(env.do(http.MethodPost, "/conversations/"+conversationID+"/messages", hugo.Token, map[string]string{"body": "Coucou"}), http.StatusCreated, "message")
	env.expect(env.do(http.MethodPost, "/blocks", gina.Token, map[string]string{"userId": hugo.ID}), http.StatusNoContent, "block match")
	env.expect(env.do(http.MethodPost, "/conversations/"+conversationID+"/messages", hugo.Token, map[string]string{"body": "Encore là ?"}), http.StatusNotFound, "message after block")
	if len(env.matches(hugo.Token).Matches) != 0 || len(env.matches(gina.Token).Matches) != 0 {
		t.Fatal("block must remove the match for both")
	}

	// Reports: validation, auto-block, and review threshold.
	target := env.createMember(persona{Name: "Ivan", Gender: "man", InterestedIn: []string{"woman"}, DLat: -0.01})
	env.expect(env.do(http.MethodPost, "/reports", gina.Token, map[string]string{"userId": target.ID, "reason": "because"}), http.StatusBadRequest, "invalid reason")
	env.expect(env.do(http.MethodPost, "/reports", gina.Token, map[string]string{"userId": gina.ID, "reason": "spam"}), http.StatusBadRequest, "self report")
	observer := env.createMember(persona{Name: "Julie", Gender: "woman", InterestedIn: []string{"man"}, DLat: -0.02})
	if !containsCard(env.discover(observer.Token), target.ID) {
		t.Fatal("precondition: Julie discovers Ivan")
	}
	for i := 0; i < 3; i++ {
		reporter := env.createMember(persona{Name: "Kim", Gender: "woman", InterestedIn: []string{"man"}, DLat: -0.03})
		r := env.do(http.MethodPost, "/reports", reporter.Token, map[string]string{"userId": target.ID, "reason": "fake_profile", "details": "photos volées"})
		env.expect(r, http.StatusCreated, "report")
		if containsCard(env.discover(reporter.Token), target.ID) {
			t.Fatal("reporting must also block")
		}
	}
	if containsCard(env.discover(observer.Token), target.ID) {
		t.Fatal("a profile reported by 3 people must be withdrawn pending review")
	}
	if n := env.countRows(`SELECT COUNT(*) FROM reports WHERE reported_id = $1 AND status = 'open'`, target.ID); n != 3 {
		t.Fatalf("expected 3 open reports, got %d", n)
	}
}

func TestDeleteAccountRemovesEverything(t *testing.T) {
	env := setupEnv(t)
	leo := env.createMember(persona{Name: "Leo", Gender: "man", InterestedIn: []string{"woman"}})
	mia := env.createMember(persona{Name: "Mia", Gender: "woman", InterestedIn: []string{"man"}, DLat: 0.01})
	_, conversationID := env.match(leo, mia)
	env.expect(env.do(http.MethodPost, "/conversations/"+conversationID+"/messages", leo.Token, map[string]string{"body": "Hello"}), http.StatusCreated, "message")
	env.expect(env.do(http.MethodPost, "/reports", mia.Token, map[string]string{"userId": leo.ID, "reason": "spam"}), http.StatusCreated, "report kept for moderation")

	files := 0
	filepath.Walk(env.uploadDir, func(_ string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			files++
		}
		return nil
	})
	if files != 2 {
		t.Fatalf("expected 2 stored photos, found %d", files)
	}

	env.expect(env.do(http.MethodDelete, "/me", leo.Token, map[string]string{"password": "Wrong12345"}), http.StatusForbidden, "wrong password")
	env.expect(env.do(http.MethodDelete, "/me", leo.Token, map[string]string{"password": testPassword}), http.StatusNoContent, "delete account")
	env.expect(env.do(http.MethodGet, "/me", leo.Token, nil), http.StatusUnauthorized, "token after deletion")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": leo.Email, "password": testPassword}), http.StatusUnauthorized, "login after deletion")

	for table, query := range map[string]string{
		"users":    `SELECT COUNT(*) FROM users WHERE id = $1`,
		"profiles": `SELECT COUNT(*) FROM profiles WHERE user_id = $1`,
		"photos":   `SELECT COUNT(*) FROM photos WHERE user_id = $1`,
		"swipes":   `SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1`,
		"matches":  `SELECT COUNT(*) FROM matches WHERE user_a_id = $1 OR user_b_id = $1`,
		"messages": `SELECT COUNT(*) FROM messages WHERE sender_id = $1`,
		"sessions": `SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
		"reports":  `SELECT COUNT(*) FROM reports WHERE reported_id = $1`,
	} {
		if n := env.countRows(query, leo.ID); n != 0 {
			t.Errorf("%s still holds %d rows for the deleted user", table, n)
		}
	}
	files = 0
	filepath.Walk(env.uploadDir, func(_ string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			files++
		}
		return nil
	})
	if files != 1 {
		t.Fatalf("deleted user's photo files must be removed, %d files left", files)
	}
	if len(env.matches(mia.Token).Matches) != 0 {
		t.Fatal("the match must disappear for the other user")
	}
}

// --- realtime helpers -------------------------------------------------------

type eventStream struct {
	ch chan string
}

func (env *testEnv) listen(t *testing.T, token string) *eventStream {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(env.server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": token}); err != nil {
		t.Fatal(err)
	}
	stream := &eventStream{ch: make(chan string, 64)}
	go func() {
		for {
			var ev struct {
				Type string `json:"type"`
			}
			if err := conn.ReadJSON(&ev); err != nil {
				close(stream.ch)
				return
			}
			stream.ch <- ev.Type
		}
	}()
	stream.waitFor(t, "ready")
	return stream
}

func (s *eventStream) waitFor(t *testing.T, eventType string) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case got, ok := <-s.ch:
			if !ok {
				t.Fatalf("websocket closed while waiting for %s", eventType)
			}
			if got == eventType {
				return
			}
		case <-deadline:
			t.Fatalf("timed out waiting for realtime event %s", eventType)
		}
	}
}

func TestRealtimeRejectsInvalidTokens(t *testing.T) {
	env := setupEnv(t)
	wsURL := "ws" + strings.TrimPrefix(env.server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.WriteJSON(map[string]string{"type": "auth", "token": "forged"})
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, err = conn.ReadMessage()
	if closeErr, ok := err.(*websocket.CloseError); !ok || closeErr.Code != 4401 {
		t.Fatalf("expected close 4401, got %v", err)
	}
}
