package main

import (
	"context"
	"net/http"
	"net/http/httptest"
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
	env := newTestEnv(t)
	env.expect(http.MethodGet, "/health", "", nil, http.StatusOK)
}

func TestAuthLifecycle(t *testing.T) {
	env := newTestEnv(t)
	email := uniqueEmail("auth")

	weak := env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": "password"})
	if weak.Status != http.StatusBadRequest || weak.code(t) != "weak_password" {
		t.Fatalf("weak password should be rejected: %d %s", weak.Status, weak.Body)
	}
	env.expect(http.MethodPost, "/auth/register", "", map[string]string{"email": "not-an-email", "password": testPassword}, http.StatusBadRequest)

	res := env.expect(http.MethodPost, "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": testPassword}, http.StatusCreated)
	var registered authPayload
	res.decode(t, &registered)
	if registered.User.Email != email || registered.User.ProfileComplete {
		t.Fatalf("unexpected user %+v", registered.User)
	}

	dup := env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword})
	if dup.Status != http.StatusConflict || dup.code(t) != "email_taken" {
		t.Fatalf("duplicate e-mail: %d %s", dup.Status, dup.Body)
	}

	env.expect(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "Wrong12345"}, http.StatusUnauthorized)
	env.expect(http.MethodPost, "/auth/login", "", map[string]string{"email": uniqueEmail("ghost"), "password": testPassword}, http.StatusUnauthorized)
	res = env.expect(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": testPassword}, http.StatusOK)
	var login authPayload
	res.decode(t, &login)

	env.expect(http.MethodGet, "/me", login.AccessToken, nil, http.StatusOK)
	env.expect(http.MethodGet, "/me", "", nil, http.StatusUnauthorized)
	env.expect(http.MethodGet, "/me", "garbage.token.value", nil, http.StatusUnauthorized)

	// Refresh rotates the refresh token: the old one stops working.
	res = env.expect(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}, http.StatusOK)
	var refreshed authPayload
	res.decode(t, &refreshed)
	env.expect(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}, http.StatusUnauthorized)

	// Logout revokes the session: its access token is rejected immediately.
	env.expect(http.MethodGet, "/me", refreshed.AccessToken, nil, http.StatusOK)
	env.expect(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}, http.StatusNoContent)
	env.expect(http.MethodGet, "/me", refreshed.AccessToken, nil, http.StatusUnauthorized)
	// The other session is untouched.
	env.expect(http.MethodGet, "/me", registered.AccessToken, nil, http.StatusOK)
}

func TestPasswordRecovery(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("recovery")

	// Unknown e-mails get the same answer (no account enumeration).
	env.expect(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": uniqueEmail("nobody")}, http.StatusAccepted)
	env.expect(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": s.Email}, http.StatusAccepted)
	code := env.mailer.lastCodeFor(s.Email)
	if code == "" {
		t.Fatal("expected a recovery e-mail with a 6-digit code")
	}

	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	bad := env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": wrong, "password": "NewPassword9"})
	if bad.Status != http.StatusBadRequest || bad.code(t) != "invalid_reset_code" {
		t.Fatalf("wrong code: %d %s", bad.Status, bad.Body)
	}

	res := env.expect(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": code, "password": "NewPassword9"}, http.StatusOK)
	var payload authPayload
	res.decode(t, &payload)

	// Old sessions are revoked, the code is single-use, the new password works.
	env.expect(http.MethodGet, "/me", s.AccessToken, nil, http.StatusUnauthorized)
	env.expect(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": code, "password": "Another9pass"}, http.StatusBadRequest)
	env.expect(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": testPassword}, http.StatusUnauthorized)
	env.expect(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": "NewPassword9"}, http.StatusOK)
	env.expect(http.MethodGet, "/me", payload.AccessToken, nil, http.StatusOK)
}

func TestPasswordRecoveryLocksAfterTooManyAttempts(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("bruteforce")
	env.expect(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": s.Email}, http.StatusAccepted)
	code := env.mailer.lastCodeFor(s.Email)
	wrong := "123456"
	if code == wrong {
		wrong = "654321"
	}
	// 20 parallel wrong guesses: the attempt budget (5) must hold anyway.
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": wrong, "password": "NewPassword9"})
		}()
	}
	wg.Wait()
	var attempts int
	if err := env.pool.QueryRow(context.Background(), `SELECT attempts FROM password_resets WHERE user_id = $1 AND used_at IS NULL`, s.ID).Scan(&attempts); err != nil || attempts != 5 {
		t.Fatalf("attempts must be capped at 5, got %d (%v)", attempts, err)
	}
	// Even the right code is refused once the attempt budget is spent.
	env.expect(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": code, "password": "NewPassword9"}, http.StatusBadRequest)
}

func TestProfileValidationAndPrivacy(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("profile")

	res := env.expect(http.MethodGet, "/me/profile", s.AccessToken, nil, http.StatusOK)
	var empty struct {
		Profile  *map[string]any `json:"profile"`
		Complete bool            `json:"complete"`
	}
	res.decode(t, &empty)
	if empty.Profile != nil || empty.Complete {
		t.Fatal("new account must have no profile")
	}

	base := map[string]any{"firstName": "Camille", "birthdate": birthdateForAge(30), "gender": "woman", "bio": "Hello", "interestIds": []int{1, 2}}
	cases := map[string]map[string]any{
		"underage":       {"birthdate": birthdateForAge(17)},
		"invalid_gender": {"gender": "robot"},
		"invalid_first_name": {
			"firstName": "<script>",
		},
		"invalid_birthdate": {"birthdate": "31/12/1990"},
		"invalid_interests": {"interestIds": []int{99999}},
	}
	for code, override := range cases {
		body := map[string]any{}
		for k, v := range base {
			body[k] = v
		}
		for k, v := range override {
			body[k] = v
		}
		got := env.do(http.MethodPut, "/me/profile", s.AccessToken, body)
		if got.Status != http.StatusBadRequest || got.code(t) != code {
			t.Errorf("%s: expected 400 %s, got %d %s", code, code, got.Status, got.Body)
		}
	}

	// Location before profile is refused.
	env.expect(http.MethodPut, "/me/location", s.AccessToken, map[string]any{"latitude": 48.8, "longitude": 2.3}, http.StatusConflict)

	env.expect(http.MethodPut, "/me/profile", s.AccessToken, base, http.StatusOK)
	env.expect(http.MethodPut, "/me/location", s.AccessToken, map[string]any{"latitude": 95, "longitude": 2.3}, http.StatusBadRequest)
	env.expect(http.MethodPut, "/me/location", s.AccessToken, map[string]any{"latitude": 48.856613, "longitude": 2.352222, "city": "Paris"}, http.StatusOK)

	// Exact GPS coordinates are never stored.
	var lat, lon float64
	if err := env.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, s.ID).Scan(&lat, &lon); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lon != 2.35 {
		t.Fatalf("coordinates must be coarsened, got %f,%f", lat, lon)
	}

	env.expect(http.MethodPut, "/me/preferences", s.AccessToken, map[string]any{"interestedIn": []string{"man"}, "ageMin": 40, "ageMax": 30, "maxDistanceKm": 10}, http.StatusBadRequest)
	env.expect(http.MethodPut, "/me/preferences", s.AccessToken, map[string]any{"interestedIn": []string{"alien"}, "ageMin": 20, "ageMax": 30, "maxDistanceKm": 10}, http.StatusBadRequest)
	env.expect(http.MethodPut, "/me/preferences", s.AccessToken, map[string]any{"interestedIn": []string{"man"}, "ageMin": 25, "ageMax": 40, "maxDistanceKm": 900}, http.StatusBadRequest)
	env.expect(http.MethodPut, "/me/preferences", s.AccessToken, map[string]any{"interestedIn": []string{"man"}, "ageMin": 25, "ageMax": 40, "maxDistanceKm": 30}, http.StatusOK)

	// Discovery needs a photo.
	incomplete := env.do(http.MethodGet, "/discovery", s.AccessToken, nil)
	if incomplete.Status != http.StatusConflict || incomplete.code(t) != "profile_incomplete" {
		t.Fatalf("expected profile_incomplete, got %d %s", incomplete.Status, incomplete.Body)
	}

	res = env.expect(http.MethodPut, "/me/privacy", s.AccessToken, map[string]any{"discoverable": false, "showDistance": false}, http.StatusOK)
	var updated struct {
		Profile struct {
			Discoverable bool `json:"discoverable"`
			ShowDistance bool `json:"showDistance"`
			HasLocation  bool `json:"hasLocation"`
		} `json:"profile"`
	}
	res.decode(t, &updated)
	if updated.Profile.Discoverable || updated.Profile.ShowDistance || !updated.Profile.HasLocation {
		t.Fatalf("unexpected privacy state %+v", updated.Profile)
	}
	if strings.Contains(string(res.Body), "latitude") || strings.Contains(string(res.Body), "48.86") {
		t.Fatal("own profile response must not expose coordinates")
	}
}

func TestPhotosLifecycle(t *testing.T) {
	env := newTestEnv(t)
	lat, lon := isolatedArea(1)
	s := env.onboard("photos", profileSpec{FirstName: "Alex", Gender: "man", Age: 28, InterestedIn: []string{"woman"}, Lat: lat, Lon: lon})

	type photosPayload struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}

	// Dangerous or invalid uploads.
	if res := env.upload(http.MethodPost, "/me/photos", s.AccessToken, []byte("<?php system($_GET['c']); ?>")); res.Status != http.StatusUnsupportedMediaType {
		t.Fatalf("script upload should be refused: %d %s", res.Status, res.Body)
	}
	if res := env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(t, 50, 50)); res.Status != http.StatusBadRequest {
		t.Fatalf("tiny image should be refused: %d", res.Status)
	}

	for i := 0; i < 5; i++ {
		if res := env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(t, 300, 300)); res.Status != http.StatusOK {
			t.Fatalf("upload %d: %d %s", i, res.Status, res.Body)
		}
	}
	if res := env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(t, 300, 300)); res.Status != http.StatusConflict {
		t.Fatalf("7th photo should be refused: %d", res.Status)
	}

	var list photosPayload
	env.expect(http.MethodGet, "/me/photos", s.AccessToken, nil, http.StatusOK).decode(t, &list)
	if len(list.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(list.Photos))
	}

	// Signed URL serves the image; tampering is rejected.
	photoURL := list.Photos[0].URL
	media := env.do(http.MethodGet, photoURL, "", nil)
	if media.Status != http.StatusOK || !strings.HasPrefix(string(media.Body[:3]), "\xff\xd8\xff") {
		t.Fatalf("media should be served as JPEG: %d", media.Status)
	}
	u, _ := url.Parse(photoURL)
	q := u.Query()
	q.Set("sig", strings.Repeat("0", 64))
	env.expect(http.MethodGet, u.Path+"?"+q.Encode(), "", nil, http.StatusNotFound)
	env.expect(http.MethodGet, "/media/photos/../../etc/passwd.jpg", "", nil, http.StatusNotFound)

	// Reorder: last becomes main.
	ids := make([]string, 0, 6)
	ids = append(ids, list.Photos[5].ID)
	for _, p := range list.Photos[:5] {
		ids = append(ids, p.ID)
	}
	var reordered photosPayload
	env.expect(http.MethodPut, "/me/photos/order", s.AccessToken, map[string]any{"photoIds": ids}, http.StatusOK).decode(t, &reordered)
	if reordered.Photos[0].ID != list.Photos[5].ID {
		t.Fatal("reorder should make the chosen photo the main one")
	}
	env.expect(http.MethodPut, "/me/photos/order", s.AccessToken, map[string]any{"photoIds": ids[:3]}, http.StatusBadRequest)
	dupIDs := append([]string{ids[0]}, ids[:5]...)
	env.expect(http.MethodPut, "/me/photos/order", s.AccessToken, map[string]any{"photoIds": dupIDs}, http.StatusBadRequest)

	// Replace keeps position and removes the old file.
	oldKey := strings.TrimPrefix(strings.SplitN(reordered.Photos[0].URL, "?", 2)[0], "/media/")
	if res := env.upload(http.MethodPut, "/me/photos/"+reordered.Photos[0].ID, s.AccessToken, testPNG(t, 320, 320)); res.Status != http.StatusOK {
		t.Fatalf("replace: %d %s", res.Status, res.Body)
	}
	if _, err := os.Stat(filepath.Join(env.storage, filepath.FromSlash(oldKey))); !os.IsNotExist(err) {
		t.Fatal("replaced file should be deleted from storage")
	}

	// Another user cannot delete my photo.
	other := env.register("photos-other")
	env.expect(http.MethodDelete, "/me/photos/"+reordered.Photos[1].ID, other.AccessToken, nil, http.StatusNotFound)

	// Delete down to one photo; the last one cannot be removed.
	var current photosPayload
	env.expect(http.MethodGet, "/me/photos", s.AccessToken, nil, http.StatusOK).decode(t, &current)
	for _, p := range current.Photos[1:] {
		env.expect(http.MethodDelete, "/me/photos/"+p.ID, s.AccessToken, nil, http.StatusOK)
	}
	env.expect(http.MethodDelete, "/me/photos/"+current.Photos[0].ID, s.AccessToken, nil, http.StatusConflict)
}

func TestDiscoveryRespectsMutualPreferences(t *testing.T) {
	env := newTestEnv(t)
	lat, lon := isolatedArea(2)
	near := func(km float64) (float64, float64) { return lat + km/111.0, lon }

	aLat, aLon := near(0)
	alice := env.onboard("alice", profileSpec{FirstName: "Alice", Gender: "woman", Age: 30, InterestedIn: []string{"man"}, Lat: aLat, Lon: aLon, MaxKm: 30, InterestIDs: []int{1, 2, 3}})
	bLat, bLon := near(5)
	bob := env.onboard("bob", profileSpec{FirstName: "Bob", Gender: "man", Age: 32, InterestedIn: []string{"woman"}, Lat: bLat, Lon: bLon, InterestIDs: []int{2, 3}})
	cLat, cLon := near(3)
	carl := env.onboard("carl", profileSpec{FirstName: "Carl", Gender: "man", Age: 31, InterestedIn: []string{"man"}, Lat: cLat, Lon: cLon})
	dLat, dLon := near(80)
	dan := env.onboard("dan", profileSpec{FirstName: "Dan", Gender: "man", Age: 29, InterestedIn: []string{"woman"}, Lat: dLat, Lon: dLon, MaxKm: 200})
	eLat, eLon := near(2)
	eve := env.onboard("eve", profileSpec{FirstName: "Eve", Gender: "woman", Age: 27, InterestedIn: []string{"man"}, Lat: eLat, Lon: eLon})

	seen := env.discover(alice.AccessToken)
	if !containsProfile(seen, bob.ID) {
		t.Fatal("Alice should see Bob")
	}
	if containsProfile(seen, carl.ID) {
		t.Fatal("Carl is not interested in women: must not be shown to Alice")
	}
	if containsProfile(seen, dan.ID) {
		t.Fatal("Dan is beyond Alice's max distance")
	}
	if containsProfile(seen, eve.ID) || containsProfile(seen, alice.ID) {
		t.Fatal("Alice must not see women or herself")
	}
	for _, p := range seen {
		if p.ID == bob.ID {
			if p.DistanceKm == nil || *p.DistanceKm < 4 || *p.DistanceKm > 6 {
				t.Fatalf("expected an approximate distance around 5 km, got %v", p.DistanceKm)
			}
			if len(p.Photos) != 1 || len(p.Interests) != 2 {
				t.Fatalf("card should be hydrated: %+v", p)
			}
		}
	}
	if strings.Contains(string(env.expect(http.MethodGet, "/discovery", alice.AccessToken, nil, http.StatusOK).Body), "latitude") {
		t.Fatal("discovery must never expose coordinates")
	}

	// Age preferences are mutual: Bob only wants 18-25 → Alice (30) disappears.
	env.expect(http.MethodPut, "/me/preferences", bob.AccessToken, map[string]any{"interestedIn": []string{"woman"}, "ageMin": 18, "ageMax": 25, "maxDistanceKm": 50}, http.StatusOK)
	if containsProfile(env.discover(alice.AccessToken), bob.ID) {
		t.Fatal("Bob's age range excludes Alice")
	}
	env.expect(http.MethodPut, "/me/preferences", bob.AccessToken, map[string]any{"interestedIn": []string{"woman"}, "ageMin": 18, "ageMax": 99, "maxDistanceKm": 50}, http.StatusOK)

	// Hidden profiles are not discoverable nor viewable.
	env.expect(http.MethodPut, "/me/privacy", bob.AccessToken, map[string]any{"discoverable": false, "showDistance": true}, http.StatusOK)
	if containsProfile(env.discover(alice.AccessToken), bob.ID) {
		t.Fatal("paused profile must be hidden")
	}
	env.expect(http.MethodGet, "/profiles/"+bob.ID, alice.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodPut, "/me/privacy", bob.AccessToken, map[string]any{"discoverable": true, "showDistance": false}, http.StatusOK)

	var card publicProfile
	env.expect(http.MethodGet, "/profiles/"+bob.ID, alice.AccessToken, nil, http.StatusOK).decode(t, &card)
	if card.DistanceKm != nil {
		t.Fatal("distance must be hidden when showDistance is false")
	}
	// Distances beyond the viewer's own search radius are never disclosed.
	var far publicProfile
	env.expect(http.MethodGet, "/profiles/"+dan.ID, alice.AccessToken, nil, http.StatusOK).decode(t, &far)
	if far.DistanceKm != nil {
		t.Fatalf("distance beyond the search radius must be hidden, got %v", *far.DistanceKm)
	}

	// Passing removes the profile for good; it never comes back.
	env.swipe(alice.AccessToken, bob.ID, "pass", http.StatusOK)
	if containsProfile(env.discover(alice.AccessToken), bob.ID) {
		t.Fatal("passed profile must not re-appear")
	}
	env.swipe(alice.AccessToken, bob.ID, "like", http.StatusConflict)

	// Swiping someone not eligible (Carl) is refused server-side.
	env.swipe(alice.AccessToken, carl.ID, "like", http.StatusNotFound)
	env.swipe(alice.AccessToken, alice.ID, "like", http.StatusNotFound)
}

func TestMatchingAndChatFlow(t *testing.T) {
	env := newTestEnv(t)
	lat, lon := isolatedArea(3)
	alice := env.onboard("m-alice", profileSpec{FirstName: "Alice", Gender: "woman", Age: 30, InterestedIn: []string{"man"}, Lat: lat, Lon: lon})
	bob := env.onboard("m-bob", profileSpec{FirstName: "Bob", Gender: "man", Age: 32, InterestedIn: []string{"woman"}, Lat: lat + 0.02, Lon: lon})
	mallory := env.onboard("m-mallory", profileSpec{FirstName: "Mallory", Gender: "man", Age: 35, InterestedIn: []string{"woman"}, Lat: lat + 0.03, Lon: lon})

	// One-sided like: no match, no conversation, duplicates refused.
	first := env.swipe(alice.AccessToken, bob.ID, "like", http.StatusOK)
	if first.Matched {
		t.Fatal("one-sided like must not match")
	}
	env.swipe(alice.AccessToken, bob.ID, "like", http.StatusConflict)

	// Bob sees Alice first because she already liked him.
	seen := env.discover(bob.AccessToken)
	if len(seen) == 0 || seen[0].ID != alice.ID {
		t.Fatalf("Alice should be ranked first for Bob, got %+v", seen)
	}

	result := env.swipe(bob.AccessToken, alice.ID, "like", http.StatusCreated)
	if !result.Matched || result.Match.Profile.ID != alice.ID {
		t.Fatalf("expected match with Alice: %+v", result)
	}
	conversationID := result.Match.ConversationID

	var matchCount int
	if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_low_id = least($1::uuid,$2::uuid) AND user_high_id = greatest($1::uuid,$2::uuid)`, alice.ID, bob.ID).Scan(&matchCount); err != nil || matchCount != 1 {
		t.Fatalf("expected exactly one match row, got %d (%v)", matchCount, err)
	}

	// Both receive a match notification.
	for _, s := range []session{alice, bob} {
		var notes struct {
			Notifications []struct {
				ID   string            `json:"id"`
				Type string            `json:"type"`
				Data map[string]string `json:"data"`
			} `json:"notifications"`
		}
		env.expect(http.MethodGet, "/notifications", s.AccessToken, nil, http.StatusOK).decode(t, &notes)
		if len(notes.Notifications) != 1 || notes.Notifications[0].Type != "match" || notes.Notifications[0].Data["conversationId"] != conversationID {
			t.Fatalf("expected one match notification, got %+v", notes)
		}
		env.expect(http.MethodPost, "/notifications/"+notes.Notifications[0].ID+"/read", s.AccessToken, nil, http.StatusOK)
	}

	// Matched profiles remain viewable even if they pause discovery.
	env.expect(http.MethodPut, "/me/privacy", bob.AccessToken, map[string]any{"discoverable": false, "showDistance": true}, http.StatusOK)
	env.expect(http.MethodGet, "/profiles/"+bob.ID, alice.AccessToken, nil, http.StatusOK)
	env.expect(http.MethodGet, "/profiles/"+bob.ID, mallory.AccessToken, nil, http.StatusNotFound)

	// Conversation appears for both, not for outsiders.
	type convList struct {
		Conversations []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			Peer        struct {
				ID       string `json:"id"`
				PhotoURL string `json:"photoUrl"`
			} `json:"peer"`
			LastMessage *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
		} `json:"conversations"`
	}
	var bobConvs convList
	env.expect(http.MethodGet, "/conversations", bob.AccessToken, nil, http.StatusOK).decode(t, &bobConvs)
	if len(bobConvs.Conversations) != 1 || bobConvs.Conversations[0].Peer.ID != alice.ID || bobConvs.Conversations[0].Peer.PhotoURL == "" {
		t.Fatalf("unexpected conversations %+v", bobConvs)
	}

	base := "/conversations/" + conversationID
	env.expect(http.MethodGet, base+"/messages", mallory.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodPost, base+"/messages", mallory.AccessToken, map[string]string{"body": "intrusion"}, http.StatusNotFound)
	env.expect(http.MethodGet, base, mallory.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodPost, base+"/read", mallory.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodPost, base+"/messages", alice.AccessToken, map[string]string{"body": "   "}, http.StatusBadRequest)

	env.expect(http.MethodPost, base+"/messages", alice.AccessToken, map[string]string{"body": "Salut Bob !", "clientId": "c1"}, http.StatusCreated)
	env.expect(http.MethodPost, base+"/messages", alice.AccessToken, map[string]string{"body": "Tu vas bien ?"}, http.StatusCreated)

	var badges struct {
		UnreadConversations int `json:"unreadConversations"`
	}
	env.expect(http.MethodGet, "/badges", bob.AccessToken, nil, http.StatusOK).decode(t, &badges)
	if badges.UnreadConversations != 1 {
		t.Fatalf("Bob should have 1 unread conversation, got %d", badges.UnreadConversations)
	}

	env.expect(http.MethodGet, "/conversations", bob.AccessToken, nil, http.StatusOK).decode(t, &bobConvs)
	if bobConvs.Conversations[0].UnreadCount != 2 || bobConvs.Conversations[0].LastMessage.Body != "Tu vas bien ?" {
		t.Fatalf("unexpected summary %+v", bobConvs.Conversations[0])
	}

	// Pagination: newest first with a cursor to older messages.
	var page struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
		NextCursor     *string    `json:"nextCursor"`
		PeerLastReadAt *time.Time `json:"peerLastReadAt"`
	}
	env.expect(http.MethodGet, base+"/messages?limit=1", bob.AccessToken, nil, http.StatusOK).decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].Body != "Tu vas bien ?" || page.NextCursor == nil {
		t.Fatalf("unexpected first page %+v", page)
	}
	env.expect(http.MethodGet, base+"/messages?limit=1&cursor="+url.QueryEscape(*page.NextCursor), bob.AccessToken, nil, http.StatusOK).decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].Body != "Salut Bob !" {
		t.Fatalf("unexpected second page %+v", page)
	}
	env.expect(http.MethodGet, base+"/messages?cursor=not-a-cursor", bob.AccessToken, nil, http.StatusBadRequest)

	// Read receipts.
	env.expect(http.MethodPost, base+"/read", bob.AccessToken, nil, http.StatusOK)
	env.expect(http.MethodGet, base+"/messages", alice.AccessToken, nil, http.StatusOK).decode(t, &page)
	if page.PeerLastReadAt == nil {
		t.Fatal("Alice should see Bob's read receipt")
	}
	env.expect(http.MethodGet, "/badges", bob.AccessToken, nil, http.StatusOK).decode(t, &badges)
	if badges.UnreadConversations != 0 {
		t.Fatal("conversation should be read")
	}

	// Local deletion hides history for Bob only.
	env.expect(http.MethodDelete, base, bob.AccessToken, nil, http.StatusNoContent)
	env.expect(http.MethodGet, base+"/messages", bob.AccessToken, nil, http.StatusOK).decode(t, &page)
	if len(page.Messages) != 0 {
		t.Fatal("cleared history must be hidden for Bob")
	}
	env.expect(http.MethodGet, base+"/messages", alice.AccessToken, nil, http.StatusOK).decode(t, &page)
	if len(page.Messages) != 2 {
		t.Fatal("Alice keeps her history")
	}

	// Unmatch: conversation disappears for both; messaging is impossible.
	env.expect(http.MethodDelete, "/matches/"+result.Match.ID, mallory.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodDelete, "/matches/"+result.Match.ID, alice.AccessToken, nil, http.StatusNoContent)
	env.expect(http.MethodPost, base+"/messages", bob.AccessToken, map[string]string{"body": "Hello?"}, http.StatusNotFound)
	env.expect(http.MethodGet, "/conversations", bob.AccessToken, nil, http.StatusOK).decode(t, &bobConvs)
	if len(bobConvs.Conversations) != 0 {
		t.Fatal("unmatched conversation must disappear")
	}
	if containsProfile(env.discover(alice.AccessToken), bob.ID) {
		t.Fatal("unmatched profile must not come back in discovery")
	}
}

func TestConcurrentReciprocalLikesCreateOneMatch(t *testing.T) {
	env := newTestEnv(t)
	lat, lon := isolatedArea(4)
	for round := 0; round < 5; round++ {
		a := env.onboard("race-a", profileSpec{FirstName: "Ana", Gender: "woman", Age: 26, InterestedIn: []string{"man"}, Lat: lat, Lon: lon})
		b := env.onboard("race-b", profileSpec{FirstName: "Ben", Gender: "man", Age: 27, InterestedIn: []string{"woman"}, Lat: lat, Lon: lon})

		var wg sync.WaitGroup
		results := make([]response, 2)
		for i, pair := range [][2]session{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to session) {
				defer wg.Done()
				results[i] = env.do(http.MethodPost, "/swipes", from.AccessToken, map[string]string{"targetUserId": to.ID, "action": "like"})
			}(i, pair[0], pair[1])
		}
		wg.Wait()

		created := 0
		for _, r := range results {
			if r.Status == http.StatusCreated {
				created++
			} else if r.Status != http.StatusOK {
				t.Fatalf("unexpected status %d %s", r.Status, r.Body)
			}
		}
		var count int
		if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_low_id = least($1::uuid,$2::uuid) AND user_high_id = greatest($1::uuid,$2::uuid)`, a.ID, b.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 || created != 1 {
			t.Fatalf("round %d: expected exactly one match (rows=%d, created=%d)", round, count, created)
		}
	}
}

func TestBlockAndReport(t *testing.T) {
	env := newTestEnv(t)
	lat, lon := isolatedArea(5)
	alice := env.onboard("b-alice", profileSpec{FirstName: "Alice", Gender: "woman", Age: 30, InterestedIn: []string{"man"}, Lat: lat, Lon: lon})
	bob := env.onboard("b-bob", profileSpec{FirstName: "Bob", Gender: "man", Age: 32, InterestedIn: []string{"woman"}, Lat: lat, Lon: lon})
	_, conversationID := env.match(alice, bob)
	env.expect(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.AccessToken, map[string]string{"body": "Coucou"}, http.StatusCreated)

	env.expect(http.MethodPost, "/blocks", alice.AccessToken, map[string]string{"userId": alice.ID}, http.StatusBadRequest)
	env.expect(http.MethodPost, "/blocks", alice.AccessToken, map[string]string{"userId": "00000000-0000-0000-0000-000000000000"}, http.StatusNotFound)
	env.expect(http.MethodPost, "/blocks", alice.AccessToken, map[string]string{"userId": bob.ID}, http.StatusNoContent)

	// Bob can no longer reach Alice in any way.
	env.expect(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.AccessToken, map[string]string{"body": "Pourquoi ?"}, http.StatusNotFound)
	env.expect(http.MethodGet, "/conversations/"+conversationID+"/messages", bob.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodGet, "/profiles/"+alice.ID, bob.AccessToken, nil, http.StatusNotFound)
	env.expect(http.MethodGet, "/profiles/"+bob.ID, alice.AccessToken, nil, http.StatusNotFound)

	var blocks struct {
		Blocks []struct {
			ID string `json:"id"`
		} `json:"blocks"`
	}
	env.expect(http.MethodGet, "/blocks", alice.AccessToken, nil, http.StatusOK).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].ID != bob.ID {
		t.Fatalf("unexpected blocks %+v", blocks)
	}
	env.expect(http.MethodDelete, "/blocks/"+bob.ID, alice.AccessToken, nil, http.StatusNoContent)
	env.expect(http.MethodDelete, "/blocks/"+bob.ID, alice.AccessToken, nil, http.StatusNotFound)

	// Reports: three distinct reporters put the account under review.
	troll := env.onboard("b-troll", profileSpec{FirstName: "Troll", Gender: "man", Age: 40, InterestedIn: []string{"woman"}, Lat: lat, Lon: lon})
	env.expect(http.MethodPost, "/reports", alice.AccessToken, map[string]string{"userId": troll.ID, "reason": "nonsense"}, http.StatusBadRequest)

	victims := []session{}
	for i := 0; i < 3; i++ {
		victims = append(victims, env.onboard("b-victim", profileSpec{FirstName: "Victime", Gender: "woman", Age: 29, InterestedIn: []string{"man"}, Lat: lat, Lon: lon}))
	}
	observer := env.onboard("b-observer", profileSpec{FirstName: "Zoé", Gender: "woman", Age: 33, InterestedIn: []string{"man"}, Lat: lat, Lon: lon})
	if !containsProfile(env.discover(observer.AccessToken), troll.ID) {
		t.Fatal("troll should be visible before reports")
	}
	for i, v := range victims {
		env.expect(http.MethodPost, "/reports", v.AccessToken, map[string]string{"userId": troll.ID, "reason": "harassment", "details": "Messages insistants"}, http.StatusCreated)
		// Reporting also blocks for the reporter.
		if containsProfile(env.discover(v.AccessToken), troll.ID) {
			t.Fatalf("reporter %d should not see the reported user", i)
		}
	}
	var status string
	if err := env.pool.QueryRow(context.Background(), `SELECT status FROM users WHERE id = $1`, troll.ID).Scan(&status); err != nil || status != "under_review" {
		t.Fatalf("expected under_review, got %q (%v)", status, err)
	}
	if containsProfile(env.discover(observer.AccessToken), troll.ID) {
		t.Fatal("account under review must be hidden from discovery")
	}
}

func TestRealtimeDelivery(t *testing.T) {
	env := newTestEnv(t)
	server := httptest.NewServer(env.router)
	defer server.Close()

	lat, lon := isolatedArea(6)
	alice := env.onboard("rt-alice", profileSpec{FirstName: "Alice", Gender: "woman", Age: 30, InterestedIn: []string{"man"}, Lat: lat, Lon: lon})
	bob := env.onboard("rt-bob", profileSpec{FirstName: "Bob", Gender: "man", Age: 32, InterestedIn: []string{"woman"}, Lat: lat, Lon: lon})

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/realtime"

	// Unauthenticated sockets are closed.
	bad, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = bad.WriteJSON(map[string]string{"type": "auth", "token": "nope"})
	_ = bad.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := bad.ReadMessage(); err == nil {
		t.Fatal("invalid token must close the socket")
	}
	bad.Close()

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": alice.AccessToken}); err != nil {
		t.Fatal(err)
	}
	read := func() map[string]any {
		t.Helper()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var evt map[string]any
		if err := conn.ReadJSON(&evt); err != nil {
			t.Fatalf("read event: %v", err)
		}
		return evt
	}
	if evt := read(); evt["type"] != "ready" {
		t.Fatalf("expected ready, got %v", evt)
	}

	_, conversationID := env.match(alice, bob)
	gotMatch, gotNotification := false, false
	for i := 0; i < 2; i++ {
		switch read()["type"] {
		case "match.created":
			gotMatch = true
		case "notification.created":
			gotNotification = true
		}
	}
	if !gotMatch || !gotNotification {
		t.Fatal("Alice should receive match and notification events")
	}

	env.expect(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.AccessToken, map[string]string{"body": "Hello en temps réel"}, http.StatusCreated)
	evt := read()
	data, _ := evt["data"].(map[string]any)
	if evt["type"] != "message.created" || data["body"] != "Hello en temps réel" {
		t.Fatalf("unexpected event %v", evt)
	}

	env.expect(http.MethodPost, "/conversations/"+conversationID+"/read", bob.AccessToken, nil, http.StatusOK)
	if evt := read(); evt["type"] != "conversation.read" {
		t.Fatalf("expected read receipt, got %v", evt)
	}
}

func TestAccountDeletion(t *testing.T) {
	env := newTestEnv(t)
	lat, lon := isolatedArea(7)
	alice := env.onboard("del-alice", profileSpec{FirstName: "Alice", Gender: "woman", Age: 30, InterestedIn: []string{"man"}, Lat: lat, Lon: lon})
	bob := env.onboard("del-bob", profileSpec{FirstName: "Bob", Gender: "man", Age: 32, InterestedIn: []string{"woman"}, Lat: lat, Lon: lon})
	_, conversationID := env.match(alice, bob)
	env.expect(http.MethodPost, "/conversations/"+conversationID+"/messages", alice.AccessToken, map[string]string{"body": "Bientôt partie"}, http.StatusCreated)
	env.expect(http.MethodPost, "/reports", bob.AccessToken, map[string]string{"userId": alice.ID, "reason": "spam"}, http.StatusCreated)

	files := func() int {
		count := 0
		_ = filepath.Walk(env.storage, func(_ string, info os.FileInfo, _ error) error {
			if info != nil && !info.IsDir() {
				count++
			}
			return nil
		})
		return count
	}
	before := files()

	env.expect(http.MethodDelete, "/me", alice.AccessToken, map[string]string{"password": "WrongPass1"}, http.StatusForbidden)
	env.expect(http.MethodDelete, "/me", alice.AccessToken, map[string]string{"password": testPassword}, http.StatusNoContent)

	if files() != before-1 {
		t.Fatal("photos must be purged from storage")
	}
	env.expect(http.MethodGet, "/me", alice.AccessToken, nil, http.StatusUnauthorized)
	env.expect(http.MethodPost, "/auth/login", "", map[string]string{"email": alice.Email, "password": testPassword}, http.StatusUnauthorized)
	env.expect(http.MethodGet, "/conversations/"+conversationID+"/messages", bob.AccessToken, nil, http.StatusNotFound)

	ctx := context.Background()
	for table, query := range map[string]string{
		"profiles": `SELECT COUNT(*) FROM profiles WHERE user_id = $1`,
		"photos":   `SELECT COUNT(*) FROM photos WHERE user_id = $1`,
		"swipes":   `SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1`,
		"messages": `SELECT COUNT(*) FROM messages WHERE sender_id = $1`,
		"sessions": `SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
	} {
		var count int
		if err := env.pool.QueryRow(ctx, query, alice.ID).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s should be purged (count=%d, err=%v)", table, count, err)
		}
	}
	// The report survives for moderation, without the deleted user's id.
	var reports int
	if err := env.pool.QueryRow(ctx, `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id IS NULL`, bob.ID).Scan(&reports); err != nil || reports != 1 {
		t.Fatalf("report should be kept anonymised (count=%d, err=%v)", reports, err)
	}

	// The e-mail can be reused for a brand-new account.
	env.expect(http.MethodPost, "/auth/register", "", map[string]string{"email": alice.Email, "password": testPassword}, http.StatusCreated)
}

func TestValidationOfIdentifiersAndPagination(t *testing.T) {
	env := newTestEnv(t)
	s := env.register("ids")
	env.expect(http.MethodGet, "/profiles/not-a-uuid", s.AccessToken, nil, http.StatusBadRequest)
	env.expect(http.MethodGet, "/conversations/1%3BDROP%20TABLE%20users/messages", s.AccessToken, nil, http.StatusBadRequest)
	env.expect(http.MethodGet, "/conversations?cursor=%25%25%25", s.AccessToken, nil, http.StatusBadRequest)
	env.expect(http.MethodPost, "/swipes", s.AccessToken, map[string]string{"targetUserId": "x", "action": "like"}, http.StatusBadRequest)
	env.expect(http.MethodPost, "/swipes", s.AccessToken, map[string]string{"targetUserId": s.ID, "action": "superlike"}, http.StatusBadRequest)
	env.expect(http.MethodGet, "/notifications?limit=100000&offset=-5", s.AccessToken, nil, http.StatusOK)
	env.expect(http.MethodGet, "/interests", s.AccessToken, nil, http.StatusOK)
}
