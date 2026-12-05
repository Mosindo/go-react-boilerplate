package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHealth(t *testing.T) {
	env := setupEnv(t)
	resp := env.expect(t, http.StatusOK, http.MethodGet, "/health", nil, "")
	if !containsString(string(resp.Body), `"status":"ok"`) {
		t.Fatalf("unexpected body %s", resp.Body)
	}
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	env := setupEnv(t)
	for _, ep := range []struct{ method, path string }{
		{http.MethodGet, "/me"},
		{http.MethodGet, "/me/profile"},
		{http.MethodGet, "/discovery/candidates"},
		{http.MethodPost, "/swipes"},
		{http.MethodGet, "/conversations"},
		{http.MethodGet, "/notifications"},
		{http.MethodGet, "/blocks"},
		{http.MethodPost, "/reports"},
		{http.MethodPost, "/realtime/ticket"},
		{http.MethodDelete, "/me"},
	} {
		env.expect(t, http.StatusUnauthorized, ep.method, ep.path, nil, "")
		env.expect(t, http.StatusUnauthorized, ep.method, ep.path, nil, "not-a-jwt")
	}
}

func TestAuthLifecycle(t *testing.T) {
	env := setupEnv(t)

	env.expect(t, http.StatusBadRequest, http.MethodPost, "/auth/register", map[string]string{"email": uniqueEmail("weak"), "password": "short"}, "")
	env.expect(t, http.StatusBadRequest, http.MethodPost, "/auth/register", map[string]string{"email": "nope", "password": "Password123"}, "")

	u := env.register(t, "auth")
	env.expect(t, http.StatusConflict, http.MethodPost, "/auth/register", map[string]string{"email": strings.ToUpper(u.Email), "password": u.Password}, "")
	env.expect(t, http.StatusUnauthorized, http.MethodPost, "/auth/login", map[string]string{"email": u.Email, "password": "WrongPass1"}, "")
	env.expect(t, http.StatusUnauthorized, http.MethodPost, "/auth/login", map[string]string{"email": uniqueEmail("ghost"), "password": "WrongPass1"}, "")

	var login authPayload
	env.expect(t, http.StatusOK, http.MethodPost, "/auth/login", map[string]string{"email": "  " + strings.ToUpper(u.Email) + " ", "password": u.Password}, "").decode(t, &login)
	if login.User.ID != u.ID {
		t.Fatal("login returned another user")
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/me", nil, login.AccessToken)

	var refreshed authPayload
	env.expect(t, http.StatusOK, http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, "").decode(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	env.expect(t, http.StatusUnauthorized, http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, "")

	// Logout revokes the session: the access token stops working immediately.
	env.expect(t, http.StatusNoContent, http.MethodPost, "/auth/logout", map[string]string{"refreshToken": refreshed.RefreshToken}, "")
	env.expect(t, http.StatusUnauthorized, http.MethodGet, "/me", nil, refreshed.AccessToken)
	env.expect(t, http.StatusOK, http.MethodGet, "/me", nil, u.Token) // other session untouched

	// Password change keeps the current session and revokes the others.
	env.expect(t, http.StatusForbidden, http.MethodPut, "/me/password", map[string]string{"currentPassword": "WrongPass1", "newPassword": "NewPassword456"}, u.Token)
	var other authPayload
	env.expect(t, http.StatusOK, http.MethodPost, "/auth/login", map[string]string{"email": u.Email, "password": u.Password}, "").decode(t, &other)
	env.expect(t, http.StatusNoContent, http.MethodPut, "/me/password", map[string]string{"currentPassword": u.Password, "newPassword": "NewPassword456"}, u.Token)
	env.expect(t, http.StatusOK, http.MethodGet, "/me", nil, u.Token)
	env.expect(t, http.StatusUnauthorized, http.MethodGet, "/me", nil, other.AccessToken)
	env.expect(t, http.StatusOK, http.MethodPost, "/auth/login", map[string]string{"email": u.Email, "password": "NewPassword456"}, "")
}

func TestPasswordRecovery(t *testing.T) {
	env := setupEnv(t)
	u := env.register(t, "recover")

	// Unknown emails get the same answer (no account enumeration).
	env.expect(t, http.StatusAccepted, http.MethodPost, "/auth/password/forgot", map[string]string{"email": uniqueEmail("nobody")}, "")
	env.expect(t, http.StatusAccepted, http.MethodPost, "/auth/password/forgot", map[string]string{"email": u.Email}, "")
	code := env.mailer.code(t, u.Email)

	env.expect(t, http.StatusBadRequest, http.MethodPost, "/auth/password/reset", map[string]string{"email": u.Email, "code": "AAAAAAAA", "newPassword": "Recovered123"}, "")
	env.expect(t, http.StatusNoContent, http.MethodPost, "/auth/password/reset", map[string]string{"email": u.Email, "code": strings.ToLower(code), "newPassword": "Recovered123"}, "")
	// Code is single use, and every session was revoked.
	env.expect(t, http.StatusBadRequest, http.MethodPost, "/auth/password/reset", map[string]string{"email": u.Email, "code": code, "newPassword": "Another1234"}, "")
	env.expect(t, http.StatusUnauthorized, http.MethodGet, "/me", nil, u.Token)
	env.expect(t, http.StatusOK, http.MethodPost, "/auth/login", map[string]string{"email": u.Email, "password": "Recovered123"}, "")
}

func TestPasswordRecoveryLocksAfterTooManyAttempts(t *testing.T) {
	env := setupEnv(t)
	u := env.register(t, "bruteforce")
	env.expect(t, http.StatusAccepted, http.MethodPost, "/auth/password/forgot", map[string]string{"email": u.Email}, "")
	code := env.mailer.code(t, u.Email)
	// Direct service-level attempts (the HTTP route is rate limited per IP).
	for i := 0; i < 5; i++ {
		_, _ = env.pool.Exec(context.Background(), `UPDATE password_reset_tokens SET attempts = attempts + 1 WHERE user_id = $1 AND used_at IS NULL`, u.ID)
	}
	env.expect(t, http.StatusBadRequest, http.MethodPost, "/auth/password/reset", map[string]string{"email": u.Email, "code": code, "newPassword": "Recovered123"}, "")
}

func TestProfileOnboardingAndValidation(t *testing.T) {
	env := setupEnv(t)
	u := env.register(t, "profile")

	var mine struct {
		Onboarding struct {
			Complete bool `json:"complete"`
		} `json:"onboarding"`
		Profile *struct {
			Age         int  `json:"age"`
			HasLocation bool `json:"hasLocation"`
		} `json:"profile"`
		Photos []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"photos"`
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/me/profile", nil, u.Token).decode(t, &mine)
	if mine.Onboarding.Complete || mine.Profile != nil {
		t.Fatal("new account must not be onboarded")
	}
	env.expect(t, http.StatusForbidden, http.MethodGet, "/discovery/candidates", nil, u.Token)

	base := map[string]any{"firstName": "Zoé", "birthdate": birthdateForAge(25), "gender": "woman", "interests": []string{"yoga"}}
	bad := []map[string]any{
		{"firstName": "Zoé", "birthdate": birthdateForAge(17), "gender": "woman"},
		{"firstName": "Zoé", "birthdate": "2000-02-31", "gender": "woman"},
		{"firstName": "Zoé", "birthdate": birthdateForAge(25), "gender": "robot"},
		{"firstName": "<b>", "birthdate": birthdateForAge(25), "gender": "woman"},
		{"firstName": "Zoé", "birthdate": birthdateForAge(25), "gender": "woman", "interests": []string{"unknown-interest"}},
		{"firstName": "Zoé", "birthdate": birthdateForAge(25), "gender": "woman", "bio": strings.Repeat("x", 501)},
	}
	for _, payload := range bad {
		env.expect(t, http.StatusBadRequest, http.MethodPut, "/me/profile", payload, u.Token)
	}
	env.expect(t, http.StatusOK, http.MethodPut, "/me/profile", base, u.Token)
	locked := map[string]any{"firstName": "Zoé", "birthdate": birthdateForAge(30), "gender": "woman"}
	env.expect(t, http.StatusBadRequest, http.MethodPut, "/me/profile", locked, u.Token)

	env.expect(t, http.StatusBadRequest, http.MethodPut, "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "ageMin": 30, "ageMax": 20, "maxDistanceKm": 10}, u.Token)
	env.expect(t, http.StatusBadRequest, http.MethodPut, "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "ageMin": 16, "ageMax": 20, "maxDistanceKm": 10}, u.Token)
	env.expect(t, http.StatusOK, http.MethodPut, "/me/preferences", map[string]any{"interestedIn": []string{"man", "nonbinary"}, "ageMin": 25, "ageMax": 40, "maxDistanceKm": 30}, u.Token)

	env.expect(t, http.StatusBadRequest, http.MethodPut, "/me/location", map[string]float64{"latitude": 95, "longitude": 2}, u.Token)
	env.expect(t, http.StatusOK, http.MethodPut, "/me/location", map[string]float64{"latitude": 48.856613, "longitude": 2.352222}, u.Token)
	var lat, lng float64
	if err := env.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, u.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("location must be coarsened before storage, got %v,%v", lat, lng)
	}

	// Photos: validation, limit, reorder, delete, signed media.
	if resp := env.upload(t, http.MethodPost, "/me/photos", u.Token, []byte("GIF89a not really")); resp.Status != http.StatusBadRequest {
		t.Fatalf("expected non-image to be rejected, got %d", resp.Status)
	}
	if resp := env.upload(t, http.MethodPost, "/me/photos", u.Token, testPNG(t, 50, 50)); resp.Status != http.StatusBadRequest {
		t.Fatalf("expected tiny image to be rejected, got %d", resp.Status)
	}
	for i := 0; i < 6; i++ {
		if resp := env.upload(t, http.MethodPost, "/me/photos", u.Token, testPNG(t, 240+i, 320)); resp.Status != http.StatusCreated {
			t.Fatalf("upload %d: %d %s", i, resp.Status, resp.Body)
		}
	}
	if resp := env.upload(t, http.MethodPost, "/me/photos", u.Token, testPNG(t, 240, 320)); resp.Status != http.StatusConflict {
		t.Fatalf("expected 7th photo to be refused, got %d", resp.Status)
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/me/profile", nil, u.Token).decode(t, &mine)
	if !mine.Onboarding.Complete || len(mine.Photos) != 6 || mine.Profile.Age != 25 || !mine.Profile.HasLocation {
		t.Fatalf("unexpected profile state %+v", mine)
	}

	ids := make([]string, 0, 6)
	for i := len(mine.Photos) - 1; i >= 0; i-- {
		ids = append(ids, mine.Photos[i].ID)
	}
	env.expect(t, http.StatusBadRequest, http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids[:5]}, u.Token)
	var photos struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	env.expect(t, http.StatusOK, http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids}, u.Token).decode(t, &photos)
	if photos.Photos[0].ID != ids[0] {
		t.Fatal("reorder must change the main photo")
	}
	env.expect(t, http.StatusOK, http.MethodDelete, "/me/photos/"+ids[0], nil, u.Token).decode(t, &photos)
	if len(photos.Photos) != 5 || photos.Photos[0].Position != 0 || photos.Photos[0].ID != ids[1] {
		t.Fatalf("positions must be compacted after delete: %+v", photos.Photos)
	}
	if resp := env.upload(t, http.MethodPut, "/me/photos/"+photos.Photos[0].ID, u.Token, testPNG(t, 500, 500)); resp.Status != http.StatusOK {
		t.Fatalf("replace photo: %d %s", resp.Status, resp.Body)
	}

	env.expect(t, http.StatusOK, http.MethodGet, "/me/photos", nil, u.Token).decode(t, &photos)
	media := env.do(t, http.MethodGet, photos.Photos[0].URL, nil, "")
	if media.Status != http.StatusOK || len(media.Body) < 100 || media.Body[0] != 0xFF {
		t.Fatalf("expected signed media to be served as JPEG, got %d", media.Status)
	}
	tampered := strings.Replace(photos.Photos[0].URL, "sig=", "sig=00", 1)
	env.expect(t, http.StatusNotFound, http.MethodGet, tampered, nil, "")
	env.expect(t, http.StatusNotFound, http.MethodGet, "/media/photos/../../etc/passwd?exp=9999999999&sig=x", nil, "")

	// Another user cannot touch my photos.
	intruder := env.register(t, "intruder")
	env.expect(t, http.StatusNotFound, http.MethodDelete, "/me/photos/"+photos.Photos[0].ID, nil, intruder.Token)
}

func TestDiscoveryFiltersAreMutual(t *testing.T) {
	env := setupEnv(t)
	lat, lng := env.spot()
	viewer := env.register(t, "viewer")
	env.onboard(t, viewer, profileSpec{FirstName: "Inès", Gender: "woman", InterestedIn: []string{"man"}, Age: 30, Lat: lat, Lng: lng, Interests: []string{"hiking", "coffee", "wine"}})

	match := env.register(t, "fit")
	env.onboard(t, match, profileSpec{FirstName: "Hugo", Gender: "man", InterestedIn: []string{"woman"}, Age: 32, Lat: lat + 0.01, Lng: lng, Interests: []string{"hiking", "coffee"}})
	wrongGender := env.register(t, "wronggender")
	env.onboard(t, wrongGender, profileSpec{FirstName: "Léa", Gender: "woman", InterestedIn: []string{"woman"}, Age: 30, Lat: lat, Lng: lng})
	notInterested := env.register(t, "notinterested")
	env.onboard(t, notInterested, profileSpec{FirstName: "Paul", Gender: "man", InterestedIn: []string{"man"}, Age: 30, Lat: lat, Lng: lng})
	tooFar := env.register(t, "toofar")
	env.onboard(t, tooFar, profileSpec{FirstName: "Marc", Gender: "man", InterestedIn: []string{"woman"}, Age: 30, Lat: lat + 1, Lng: lng})
	tooOld := env.register(t, "tooold")
	env.onboard(t, tooOld, profileSpec{FirstName: "Henri", Gender: "man", InterestedIn: []string{"woman"}, Age: 70, Lat: lat, Lng: lng})
	paused := env.register(t, "paused")
	env.onboard(t, paused, profileSpec{FirstName: "Noé", Gender: "man", InterestedIn: []string{"woman"}, Age: 33, Lat: lat, Lng: lng})
	env.expect(t, http.StatusOK, http.MethodPut, "/me/settings", map[string]bool{"discoverable": false}, paused.Token)

	cards := env.candidates(t, viewer, "")
	if !hasCard(cards, match.ID) {
		t.Fatal("compatible profile must be suggested")
	}
	for _, u := range []testUser{wrongGender, notInterested, tooFar, tooOld, paused} {
		if hasCard(cards, u.ID) {
			t.Fatalf("profile %s must be filtered out", u.Email)
		}
	}
	for _, c := range cards {
		if c.UserID == match.ID {
			if c.DistanceKm == nil || *c.DistanceKm > 2 || len(c.Photos) == 0 || c.Age != 32 {
				t.Fatalf("unexpected card %+v", c)
			}
		}
	}
	if strings.Contains(string(env.do(t, http.MethodGet, "/discovery/candidates", nil, viewer.Token).Body), "latitude") {
		t.Fatal("coordinates must never be exposed")
	}

	// Hiding distance.
	env.expect(t, http.StatusOK, http.MethodPut, "/me/settings", map[string]bool{"showDistance": false}, match.Token)
	for _, c := range env.candidates(t, viewer, "") {
		if c.UserID == match.ID && c.DistanceKm != nil {
			t.Fatal("distance must be hidden when the member disabled it")
		}
	}

	// Exclusion list (client queue) and swiped profiles never come back.
	if hasCard(env.candidates(t, viewer, "?exclude="+match.ID), match.ID) {
		t.Fatal("excluded ids must not be returned")
	}
	env.expect(t, http.StatusBadRequest, http.MethodGet, "/discovery/candidates?exclude=bad", nil, viewer.Token)
	env.expect(t, http.StatusBadRequest, http.MethodGet, "/discovery/candidates?limit=1000", nil, viewer.Token)
	env.swipe(t, viewer, match.ID, "pass")
	if hasCard(env.candidates(t, viewer, ""), match.ID) {
		t.Fatal("passed profiles must not reappear")
	}
	env.expect(t, http.StatusConflict, http.MethodPost, "/swipes", map[string]string{"targetUserId": match.ID, "action": "like"}, viewer.Token)
}

func TestDiscoveryRanksPeopleWhoLikedYouFirst(t *testing.T) {
	env := setupEnv(t)
	lat, lng := env.spot()
	viewer := env.register(t, "rank_viewer")
	env.onboard(t, viewer, profileSpec{FirstName: "Clara", Gender: "woman", InterestedIn: []string{"man"}, Age: 28, Lat: lat, Lng: lng})
	others := make([]testUser, 3)
	for i := range others {
		others[i] = env.register(t, "rank_other")
		env.onboard(t, others[i], profileSpec{FirstName: "Tom", Gender: "man", InterestedIn: []string{"woman"}, Age: 30, Lat: lat, Lng: lng, Interests: []string{"reading"}})
	}
	env.swipe(t, others[2], viewer.ID, "like")
	cards := env.candidates(t, viewer, "")
	if len(cards) < 3 || cards[0].UserID != others[2].ID {
		t.Fatalf("expected the member who liked first, got %+v", cards)
	}
}

func TestMatchingAndChatFlow(t *testing.T) {
	env := setupEnv(t)
	a, b, res := env.matchPair(t)
	if res.Match.User.UserID != a.ID || res.Match.User.FirstName != "Alice" {
		t.Fatalf("match must carry the other member's card: %+v", res.Match.User)
	}
	convID := res.Match.ConversationID
	env.expect(t, http.StatusBadRequest, http.MethodPost, "/swipes", map[string]string{"targetUserId": a.ID, "action": "like"}, a.Token)

	var count int
	if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_low_id IN ($1::UUID, $2::UUID) AND user_high_id IN ($1::UUID, $2::UUID)`, a.ID, b.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected exactly one match, got %d (%v)", count, err)
	}

	// Both receive a match notification.
	for _, u := range []testUser{a, b} {
		var notifs struct {
			Notifications []struct {
				ID   string `json:"id"`
				Type string `json:"type"`
			} `json:"notifications"`
			UnreadCount int `json:"unreadCount"`
		}
		env.expect(t, http.StatusOK, http.MethodGet, "/notifications", nil, u.Token).decode(t, &notifs)
		if len(notifs.Notifications) != 1 || notifs.Notifications[0].Type != "match" || notifs.UnreadCount != 1 {
			t.Fatalf("expected one match notification, got %+v", notifs)
		}
	}

	// Conversation list shows the new match with no message yet.
	var convs struct {
		Conversations []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			LastMessage *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
			User struct {
				FirstName string  `json:"firstName"`
				PhotoURL  *string `json:"photoUrl"`
			} `json:"user"`
		} `json:"conversations"`
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/conversations", nil, a.Token).decode(t, &convs)
	if len(convs.Conversations) != 1 || convs.Conversations[0].ID != convID || convs.Conversations[0].LastMessage != nil ||
		convs.Conversations[0].User.FirstName != "Bruno" || convs.Conversations[0].User.PhotoURL == nil {
		t.Fatalf("unexpected conversations %+v", convs)
	}

	// Messages, idempotency and validation.
	msgPath := "/conversations/" + convID + "/messages"
	env.expect(t, http.StatusBadRequest, http.MethodPost, msgPath, map[string]string{"body": "   "}, a.Token)
	clientID := "11111111-2222-4333-8444-555555555555"
	var first, retry struct {
		ID string `json:"id"`
	}
	env.expect(t, http.StatusCreated, http.MethodPost, msgPath, map[string]string{"body": "Salut Bruno !", "clientMessageId": clientID}, a.Token).decode(t, &first)
	env.expect(t, http.StatusCreated, http.MethodPost, msgPath, map[string]string{"body": "Salut Bruno !", "clientMessageId": clientID}, a.Token).decode(t, &retry)
	if first.ID != retry.ID {
		t.Fatal("retrying with the same clientMessageId must not duplicate the message")
	}
	env.expect(t, http.StatusCreated, http.MethodPost, msgPath, map[string]string{"body": "Tu vas bien ?"}, a.Token)

	env.expect(t, http.StatusOK, http.MethodGet, "/conversations", nil, b.Token).decode(t, &convs)
	if convs.Conversations[0].UnreadCount != 2 || convs.Conversations[0].LastMessage.Body != "Tu vas bien ?" {
		t.Fatalf("expected 2 unread messages for b, got %+v", convs.Conversations[0])
	}

	var page struct {
		Messages []struct {
			ID   string `json:"id"`
			Body string `json:"body"`
		} `json:"messages"`
		HasMore         bool       `json:"hasMore"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	env.expect(t, http.StatusOK, http.MethodGet, msgPath+"?limit=1", nil, b.Token).decode(t, &page)
	if len(page.Messages) != 1 || !page.HasMore || page.Messages[0].Body != "Tu vas bien ?" {
		t.Fatalf("unexpected first page %+v", page)
	}
	env.expect(t, http.StatusOK, http.MethodGet, msgPath+"?limit=10&before="+page.Messages[0].ID, nil, b.Token).decode(t, &page)
	if len(page.Messages) != 1 || page.HasMore || page.Messages[0].Body != "Salut Bruno !" {
		t.Fatalf("unexpected second page %+v", page)
	}

	// Message notification is deduplicated per conversation.
	var notifCount int
	env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND type = 'message'`, b.ID).Scan(&notifCount)
	if notifCount != 1 {
		t.Fatalf("expected 1 message notification, got %d", notifCount)
	}

	// Read receipts.
	env.expect(t, http.StatusNoContent, http.MethodPost, "/conversations/"+convID+"/read", nil, b.Token)
	env.expect(t, http.StatusOK, http.MethodGet, msgPath, nil, a.Token).decode(t, &page)
	if page.OtherLastReadAt == nil {
		t.Fatal("sender must see the read receipt")
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/conversations", nil, b.Token).decode(t, &convs)
	if convs.Conversations[0].UnreadCount != 0 {
		t.Fatal("unread count must be reset after reading")
	}
	env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND type = 'message' AND read_at IS NULL`, b.ID).Scan(&notifCount)
	if notifCount != 0 {
		t.Fatal("reading a conversation must mark its message notifications as read")
	}

	// A third member can neither read nor write in the conversation.
	intruder := env.register(t, "intruder")
	env.expect(t, http.StatusNotFound, http.MethodGet, msgPath, nil, intruder.Token)
	env.expect(t, http.StatusNotFound, http.MethodPost, msgPath, map[string]string{"body": "hack"}, intruder.Token)
	env.expect(t, http.StatusNotFound, http.MethodGet, "/conversations/"+convID, nil, intruder.Token)
	env.expect(t, http.StatusNotFound, http.MethodPost, "/conversations/"+convID+"/read", nil, intruder.Token)
	env.expect(t, http.StatusNotFound, http.MethodDelete, "/matches/"+res.Match.ID, nil, intruder.Token)

	// Local deletion hides history for one side only.
	env.expect(t, http.StatusNoContent, http.MethodDelete, "/conversations/"+convID, nil, b.Token)
	env.expect(t, http.StatusOK, http.MethodGet, "/conversations", nil, b.Token).decode(t, &convs)
	if len(convs.Conversations) != 0 {
		t.Fatal("cleared conversation must be hidden until a new message arrives")
	}
	env.expect(t, http.StatusOK, http.MethodGet, msgPath, nil, b.Token).decode(t, &page)
	if len(page.Messages) != 0 {
		t.Fatal("cleared messages must be hidden for b")
	}
	env.expect(t, http.StatusOK, http.MethodGet, msgPath, nil, a.Token).decode(t, &page)
	if len(page.Messages) != 2 {
		t.Fatal("a must still see the full history")
	}
	env.expect(t, http.StatusCreated, http.MethodPost, msgPath, map[string]string{"body": "Coucou ?"}, a.Token)
	env.expect(t, http.StatusOK, http.MethodGet, "/conversations", nil, b.Token).decode(t, &convs)
	if len(convs.Conversations) != 1 || convs.Conversations[0].UnreadCount != 1 {
		t.Fatalf("new message must bring the conversation back: %+v", convs)
	}

	// Full profile view for matches.
	var viewed card
	env.expect(t, http.StatusOK, http.MethodGet, "/profiles/"+a.ID, nil, b.Token).decode(t, &viewed)
	if viewed.FirstName != "Alice" {
		t.Fatal("matches must see each other's profile")
	}

	// Unmatch removes the conversation for both.
	env.expect(t, http.StatusNoContent, http.MethodDelete, "/matches/"+res.Match.ID, nil, a.Token)
	env.expect(t, http.StatusNotFound, http.MethodGet, msgPath, nil, b.Token)
	env.expect(t, http.StatusOK, http.MethodGet, "/conversations", nil, a.Token).decode(t, &convs)
	if len(convs.Conversations) != 0 {
		t.Fatal("unmatched conversation must disappear")
	}
	if hasCard(env.candidates(t, a, ""), b.ID) {
		t.Fatal("an unmatched member must not reappear in discovery")
	}
}

func TestConcurrentLikesCreateSingleMatch(t *testing.T) {
	env := setupEnv(t)
	lat, lng := env.spot()
	a := env.register(t, "race_a")
	b := env.register(t, "race_b")
	env.onboard(t, a, profileSpec{FirstName: "Emma", Gender: "woman", InterestedIn: []string{"man"}, Age: 27, Lat: lat, Lng: lng})
	env.onboard(t, b, profileSpec{FirstName: "Louis", Gender: "man", InterestedIn: []string{"woman"}, Age: 27, Lat: lat, Lng: lng})

	var wg sync.WaitGroup
	results := make([]response, 2)
	for i, pair := range [][2]testUser{{a, b}, {b, a}} {
		wg.Add(1)
		go func(i int, from, to testUser) {
			defer wg.Done()
			results[i] = env.do(t, http.MethodPost, "/swipes", map[string]string{"targetUserId": to.ID, "action": "like"}, from.Token)
		}(i, pair[0], pair[1])
	}
	wg.Wait()
	matched := 0
	for _, r := range results {
		if r.Status != http.StatusOK {
			t.Fatalf("swipe failed: %d %s", r.Status, r.Body)
		}
		if strings.Contains(string(r.Body), `"matched":true`) {
			matched++
		}
	}
	var count int
	env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_low_id IN ($1::UUID, $2::UUID) AND user_high_id IN ($1::UUID, $2::UUID)`, a.ID, b.ID).Scan(&count)
	if count != 1 || matched != 1 {
		t.Fatalf("expected exactly one match announced once, got matches=%d announced=%d", count, matched)
	}
}

func TestBlockAndReport(t *testing.T) {
	env := setupEnv(t)
	a, b, res := env.matchPair(t)
	convID := res.Match.ConversationID

	env.expect(t, http.StatusBadRequest, http.MethodPost, "/blocks", map[string]string{"userId": a.ID}, a.Token)
	env.expect(t, http.StatusNoContent, http.MethodPost, "/blocks", map[string]string{"userId": b.ID}, a.Token)
	env.expect(t, http.StatusNoContent, http.MethodPost, "/blocks", map[string]string{"userId": b.ID}, a.Token) // idempotent

	// Blocking dissolves the match and its conversation for both members.
	env.expect(t, http.StatusNotFound, http.MethodGet, "/conversations/"+convID+"/messages", nil, b.Token)
	env.expect(t, http.StatusNotFound, http.MethodPost, "/conversations/"+convID+"/messages", map[string]string{"body": "still there?"}, b.Token)
	env.expect(t, http.StatusNotFound, http.MethodGet, "/profiles/"+a.ID, nil, b.Token)
	env.expect(t, http.StatusNotFound, http.MethodGet, "/profiles/"+b.ID, nil, a.Token)

	var blocks struct {
		Blocks []struct {
			UserID    string `json:"userId"`
			FirstName string `json:"firstName"`
		} `json:"blocks"`
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/blocks", nil, a.Token).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != b.ID || blocks.Blocks[0].FirstName != "Bruno" {
		t.Fatalf("unexpected block list %+v", blocks)
	}
	env.expect(t, http.StatusNoContent, http.MethodDelete, "/blocks/"+b.ID, nil, a.Token)
	env.expect(t, http.StatusOK, http.MethodGet, "/blocks", nil, a.Token).decode(t, &blocks)
	if len(blocks.Blocks) != 0 {
		t.Fatal("unblock must remove the block")
	}

	// Reporting blocks too and stores the report for moderation.
	c := env.register(t, "reported")
	lat, lng := env.spot()
	env.onboard(t, c, profileSpec{FirstName: "Kevin", Gender: "man", InterestedIn: []string{"woman"}, Age: 35, Lat: lat, Lng: lng})
	env.expect(t, http.StatusBadRequest, http.MethodPost, "/reports", map[string]string{"userId": c.ID, "reason": "because"}, a.Token)
	env.expect(t, http.StatusNotFound, http.MethodPost, "/reports", map[string]string{"userId": "00000000-0000-4000-8000-000000000000", "reason": "spam"}, a.Token)
	env.expect(t, http.StatusCreated, http.MethodPost, "/reports", map[string]string{"userId": c.ID, "reason": "harassment", "details": "Messages insistants"}, a.Token)
	var reports, blocked int
	env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2 AND status = 'open'`, a.ID, c.ID).Scan(&reports)
	env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, a.ID, c.ID).Scan(&blocked)
	if reports != 1 || blocked != 1 {
		t.Fatalf("expected report + block, got reports=%d blocks=%d", reports, blocked)
	}
	// A blocked member cannot like the blocker.
	env.expect(t, http.StatusNotFound, http.MethodPost, "/swipes", map[string]string{"targetUserId": a.ID, "action": "like"}, c.Token)
}

func TestNotificationsReadFlow(t *testing.T) {
	env := setupEnv(t)
	a, _, _ := env.matchPair(t)
	var notifs struct {
		Notifications []struct {
			ID     string `json:"id"`
			IsRead bool   `json:"isRead"`
		} `json:"notifications"`
		UnreadCount int     `json:"unreadCount"`
		NextCursor  *string `json:"nextCursor"`
	}
	env.expect(t, http.StatusOK, http.MethodGet, "/notifications", nil, a.Token).decode(t, &notifs)
	if notifs.UnreadCount != 1 {
		t.Fatalf("expected 1 unread notification, got %d", notifs.UnreadCount)
	}
	env.expect(t, http.StatusNoContent, http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", nil, a.Token)
	other := env.register(t, "notif_other")
	env.expect(t, http.StatusNotFound, http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", nil, other.Token)
	env.expect(t, http.StatusOK, http.MethodGet, "/notifications", nil, a.Token).decode(t, &notifs)
	if notifs.UnreadCount != 0 || !notifs.Notifications[0].IsRead {
		t.Fatal("notification must be read")
	}
	env.expect(t, http.StatusNoContent, http.MethodPost, "/notifications/read-all", nil, a.Token)
	env.expect(t, http.StatusBadRequest, http.MethodGet, "/notifications?limit=0", nil, a.Token)
}

func TestRealtimeDeliversMessagesAndMatches(t *testing.T) {
	env := setupEnv(t)
	server := httptest.NewServer(env.router)
	defer server.Close()

	lat, lng := env.spot()
	a := env.register(t, "rt_a")
	b := env.register(t, "rt_b")
	env.onboard(t, a, profileSpec{FirstName: "Jade", Gender: "woman", InterestedIn: []string{"woman"}, Age: 26, Lat: lat, Lng: lng})
	env.onboard(t, b, profileSpec{FirstName: "Lina", Gender: "woman", InterestedIn: []string{"woman"}, Age: 27, Lat: lat, Lng: lng})

	// Invalid tickets are refused.
	wsBase := "ws" + strings.TrimPrefix(server.URL, "http") + "/realtime?ticket="
	if _, resp, err := websocket.DefaultDialer.Dial(wsBase+"forged", nil); err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatal("forged ticket must be refused")
	}

	var ticket struct {
		Ticket string `json:"ticket"`
	}
	env.expect(t, http.StatusOK, http.MethodPost, "/realtime/ticket", nil, a.Token).decode(t, &ticket)
	conn, _, err := websocket.DefaultDialer.Dial(wsBase+ticket.Ticket, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	if _, _, err := websocket.DefaultDialer.Dial(wsBase+ticket.Ticket, nil); err == nil {
		t.Fatal("tickets must be single use")
	}

	read := func(wantType string) map[string]any {
		t.Helper()
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		for {
			var ev map[string]any
			if err := conn.ReadJSON(&ev); err != nil {
				t.Fatalf("waiting for %s: %v", wantType, err)
			}
			if ev["type"] == wantType {
				return ev
			}
		}
	}
	read("ready")

	env.swipe(t, a, b.ID, "like")
	res := env.swipe(t, b, a.ID, "like")
	matchEvent := read("match.new")
	if data, _ := matchEvent["data"].(map[string]any); data["conversationId"] != res.Match.ConversationID {
		t.Fatalf("unexpected match event %+v", matchEvent)
	}
	env.expect(t, http.StatusCreated, http.MethodPost, "/conversations/"+res.Match.ConversationID+"/messages", map[string]string{"body": "Hello en direct"}, b.Token)
	msgEvent := read("message.new")
	if data, _ := msgEvent["data"].(map[string]any); data["body"] != "Hello en direct" {
		t.Fatalf("unexpected message event %+v", msgEvent)
	}
	env.expect(t, http.StatusNoContent, http.MethodPost, "/conversations/"+res.Match.ConversationID+"/read", nil, a.Token)
}

func TestAccountDeletionRemovesEverything(t *testing.T) {
	env := setupEnv(t)
	a, b, res := env.matchPair(t)
	env.expect(t, http.StatusCreated, http.MethodPost, "/conversations/"+res.Match.ConversationID+"/messages", map[string]string{"body": "Bye"}, a.Token)

	env.expect(t, http.StatusForbidden, http.MethodDelete, "/me", map[string]string{"password": "WrongPass1"}, a.Token)
	env.expect(t, http.StatusNoContent, http.MethodDelete, "/me", map[string]string{"password": a.Password}, a.Token)
	env.expect(t, http.StatusUnauthorized, http.MethodGet, "/me", nil, a.Token)
	env.expect(t, http.StatusUnauthorized, http.MethodPost, "/auth/login", map[string]string{"email": a.Email, "password": a.Password}, "")

	var leftovers int
	env.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM profiles WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM photos WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM messages WHERE sender_id = $1)
		     + (SELECT COUNT(*) FROM matches WHERE user_low_id = $1 OR user_high_id = $1)
		     + (SELECT COUNT(*) FROM sessions WHERE user_id = $1)
	`, a.ID).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("expected all personal data to be deleted, %d rows left", leftovers)
	}
	env.expect(t, http.StatusNotFound, http.MethodGet, "/conversations/"+res.Match.ConversationID+"/messages", nil, b.Token)
}

func TestSecurityHeadersAndRequestID(t *testing.T) {
	env := setupEnv(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("X-Request-ID", "req-123")
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)
	if rec.Header().Get("X-Request-ID") != "req-123" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing headers: %v", rec.Header())
	}
}

func TestRealtimeSocketClosedOnLogout(t *testing.T) {
	env := setupEnv(t)
	server := httptest.NewServer(env.router)
	defer server.Close()
	u := env.register(t, "rt_logout")

	var ticket struct {
		Ticket string `json:"ticket"`
	}
	env.expect(t, http.StatusOK, http.MethodPost, "/realtime/ticket", nil, u.Token).decode(t, &ticket)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/realtime?ticket="+ticket.Ticket, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var ready map[string]any
	if err := conn.ReadJSON(&ready); err != nil {
		t.Fatalf("ready: %v", err)
	}

	env.expect(t, http.StatusNoContent, http.MethodPost, "/auth/logout", map[string]string{"refreshToken": u.Refresh}, "")
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var ev map[string]any
		if err := conn.ReadJSON(&ev); err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) || websocket.IsUnexpectedCloseError(err) {
				return
			}
			if strings.Contains(err.Error(), "timeout") {
				t.Fatal("socket of a revoked session must be closed")
			}
			return
		}
	}
}

func TestConversationsCursorPagination(t *testing.T) {
	env := setupEnv(t)
	lat, lng := env.spot()
	me := env.register(t, "page_me")
	env.onboard(t, me, profileSpec{FirstName: "Rose", Gender: "woman", InterestedIn: []string{"man"}, Age: 30, Lat: lat, Lng: lng})
	for i := 0; i < 3; i++ {
		other := env.register(t, "page_other")
		env.onboard(t, other, profileSpec{FirstName: "Paul", Gender: "man", InterestedIn: []string{"woman"}, Age: 30, Lat: lat, Lng: lng})
		env.swipe(t, other, me.ID, "like")
		env.swipe(t, me, other.ID, "like")
	}
	type page struct {
		Conversations []struct {
			ID string `json:"id"`
		} `json:"conversations"`
		NextCursor *string `json:"nextCursor"`
	}
	seen := map[string]bool{}
	cursor := ""
	for i := 0; i < 5; i++ {
		var p page
		path := "/conversations?limit=2"
		if cursor != "" {
			path += "&before=" + cursor
		}
		env.expect(t, http.StatusOK, http.MethodGet, path, nil, me.Token).decode(t, &p)
		for _, c := range p.Conversations {
			if seen[c.ID] {
				t.Fatal("a conversation must not appear on two pages")
			}
			seen[c.ID] = true
		}
		if p.NextCursor == nil {
			break
		}
		cursor = *p.NextCursor
	}
	if len(seen) != 3 {
		t.Fatalf("expected 3 conversations across pages, got %d", len(seen))
	}
	env.expect(t, http.StatusBadRequest, http.MethodGet, "/conversations?before=garbage", nil, me.Token)
}
