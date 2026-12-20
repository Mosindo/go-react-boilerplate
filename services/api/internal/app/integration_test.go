package app

import (
	"context"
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
	e := newEnv(t, generousLimits())
	e.do("GET", "/health", nil, "").expect(t, http.StatusOK)
	e.do("GET", "/nope", nil, "").expect(t, http.StatusNotFound)
}

func TestAuthFlow(t *testing.T) {
	e := newEnv(t, generousLimits())

	var verr struct {
		Code   string            `json:"code"`
		Fields map[string]string `json:"fields"`
	}
	e.do("POST", "/auth/register", map[string]any{"email": "nope", "password": "short", "acceptTerms": false}, "").
		expect(t, http.StatusBadRequest).decode(t, &verr)
	if verr.Code != "validation_failed" || verr.Fields["email"] == "" || verr.Fields["password"] == "" || verr.Fields["acceptTerms"] == "" {
		t.Fatalf("unexpected validation payload: %+v", verr)
	}
	e.do("POST", "/auth/register", map[string]any{"email": "x@y.co", "password": "abc", "extra": 1}, "").expect(t, http.StatusBadRequest)

	u := e.register("auth")
	var dup = e.do("POST", "/auth/register", map[string]any{"email": "  " + strings.ToUpper(u.Email) + " ", "password": testPassword, "acceptTerms": true}, "")
	dup.expect(t, http.StatusConflict)

	e.do("POST", "/auth/login", map[string]any{"email": u.Email, "password": "WrongPass1"}, "").expect(t, http.StatusUnauthorized)
	e.do("POST", "/auth/login", map[string]any{"email": "missing@meetsme.test", "password": "WrongPass1"}, "").expect(t, http.StatusUnauthorized)

	var login authResp
	e.do("POST", "/auth/login", map[string]any{"email": strings.ToUpper(u.Email), "password": testPassword}, "").
		expect(t, http.StatusOK).decode(t, &login)
	if login.User.ID != u.ID || login.User.ProfileComplete {
		t.Fatalf("unexpected login user: %+v", login.User)
	}

	e.do("GET", "/me", nil, "").expect(t, http.StatusUnauthorized)
	e.do("GET", "/me", nil, "garbage").expect(t, http.StatusUnauthorized)
	e.do("GET", "/me", nil, login.AccessToken).expect(t, http.StatusOK)

	// Refresh tokens rotate and are single-use.
	var refreshed authResp
	e.do("POST", "/auth/refresh", map[string]any{"refreshToken": login.RefreshToken}, "").expect(t, http.StatusOK).decode(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	e.do("POST", "/auth/refresh", map[string]any{"refreshToken": login.RefreshToken}, "").expect(t, http.StatusUnauthorized)

	// Change password keeps the current session and revokes the others.
	e.do("PUT", "/me/password", map[string]any{"currentPassword": "nope", "newPassword": "NewPassw0rd"}, refreshed.AccessToken).expect(t, http.StatusBadRequest)
	e.do("PUT", "/me/password", map[string]any{"currentPassword": testPassword, "newPassword": "NewPassw0rd"}, refreshed.AccessToken).expect(t, http.StatusNoContent)
	e.do("POST", "/auth/refresh", map[string]any{"refreshToken": u.Refresh}, "").expect(t, http.StatusUnauthorized)
	e.do("POST", "/auth/refresh", map[string]any{"refreshToken": refreshed.RefreshToken}, "").expect(t, http.StatusOK)

	// Password recovery.
	e.do("POST", "/auth/password/forgot", map[string]any{"email": "unknown@meetsme.test"}, "").expect(t, http.StatusAccepted)
	e.do("POST", "/auth/password/forgot", map[string]any{"email": u.Email}, "").expect(t, http.StatusAccepted)
	code := e.mailer.code(t, u.Email)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	e.do("POST", "/auth/password/reset", map[string]any{"email": u.Email, "code": wrong, "newPassword": "Reset1234"}, "").expect(t, http.StatusBadRequest)
	e.do("POST", "/auth/password/reset", map[string]any{"email": u.Email, "code": code, "newPassword": "Reset1234"}, "").expect(t, http.StatusNoContent)
	e.do("POST", "/auth/password/reset", map[string]any{"email": u.Email, "code": code, "newPassword": "Reset1234"}, "").expect(t, http.StatusBadRequest)
	e.do("POST", "/auth/login", map[string]any{"email": u.Email, "password": "Reset1234"}, "").expect(t, http.StatusOK)

	e.do("POST", "/auth/logout", map[string]any{"refreshToken": refreshed.RefreshToken}, "").expect(t, http.StatusNoContent)
}

func TestResetCodeLocksAfterTooManyAttempts(t *testing.T) {
	e := newEnv(t, generousLimits())
	u := e.register("lock")
	e.do("POST", "/auth/password/forgot", map[string]any{"email": u.Email}, "").expect(t, http.StatusAccepted)
	code := e.mailer.code(t, u.Email)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		e.do("POST", "/auth/password/reset", map[string]any{"email": u.Email, "code": wrong, "newPassword": "Reset1234"}, "").expect(t, http.StatusBadRequest)
	}
	e.do("POST", "/auth/password/reset", map[string]any{"email": u.Email, "code": code, "newPassword": "Reset1234"}, "").expect(t, http.StatusBadRequest)
}

func TestProfileAndPhotos(t *testing.T) {
	e := newEnv(t, generousLimits())
	u := e.register("profile")
	other := e.register("intruder")

	e.do("GET", "/profile", nil, u.Token).expect(t, http.StatusNotFound)
	e.do("PUT", "/profile", map[string]any{"firstName": "Minor", "birthdate": time.Now().AddDate(-17, 0, 0).Format("2006-01-02"), "gender": "woman"}, u.Token).
		expect(t, http.StatusBadRequest)
	e.do("PUT", "/profile", map[string]any{"firstName": "Ana", "birthdate": "1994-04-02", "gender": "woman", "interestIds": []int{999999}}, u.Token).
		expect(t, http.StatusBadRequest)

	var interests struct {
		Interests []struct {
			ID int `json:"id"`
		} `json:"interests"`
	}
	e.do("GET", "/interests", nil, u.Token).expect(t, http.StatusOK).decode(t, &interests)
	if len(interests.Interests) < 10 {
		t.Fatalf("expected seeded interests, got %d", len(interests.Interests))
	}

	var profile struct {
		FirstName   string `json:"firstName"`
		Age         int    `json:"age"`
		HasLocation bool   `json:"hasLocation"`
		IsComplete  bool   `json:"isComplete"`
		Interests   []any  `json:"interests"`
	}
	e.do("PUT", "/profile", map[string]any{
		"firstName": " Ana ", "birthdate": "1994-04-02", "gender": "woman", "bio": "Café et randonnée",
		"interestIds": []int{interests.Interests[0].ID, interests.Interests[1].ID},
	}, u.Token).expect(t, http.StatusOK).decode(t, &profile)
	if profile.FirstName != "Ana" || profile.IsComplete || len(profile.Interests) != 2 || profile.Age < 30 {
		t.Fatalf("unexpected profile: %+v", profile)
	}

	e.do("PUT", "/profile/location", map[string]any{"latitude": 48.858372, "longitude": 2.294481}, u.Token).expect(t, http.StatusNoContent)
	r := e.do("GET", "/profile", nil, u.Token).expect(t, http.StatusOK)
	if strings.Contains(string(r.Body), "48.8") || strings.Contains(string(r.Body), "latitude") {
		t.Fatalf("coordinates must never be returned: %s", r.Body)
	}
	var stored float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude::float8 FROM profiles WHERE user_id = $1`, u.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != 48.86 {
		t.Fatalf("expected rounded latitude, got %v", stored)
	}

	// Uploads: content sniffing, size limits.
	e.upload("POST", "/profile/photos", []byte("<?php echo 'x'; ?>"), u.Token).expect(t, http.StatusUnsupportedMediaType)
	e.upload("POST", "/profile/photos", pngBytes(t, 50, 50, 1), u.Token).expect(t, http.StatusBadRequest)

	type photo struct {
		ID       string `json:"id"`
		URL      string `json:"url"`
		Position int    `json:"position"`
	}
	var first photo
	e.upload("POST", "/profile/photos", pngBytes(t, 400, 500, 1), u.Token).expect(t, http.StatusCreated).decode(t, &first)
	if first.Position != 0 {
		t.Fatalf("first photo must be main, got position %d", first.Position)
	}

	media := e.do("GET", pathOf(first.URL), nil, "").expect(t, http.StatusOK)
	if media.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("unexpected media type %s", media.Header.Get("Content-Type"))
	}
	tampered := strings.Replace(pathOf(first.URL), "sig=", "sig=0", 1)
	e.do("GET", tampered, nil, "").expect(t, http.StatusNotFound)
	e.do("GET", "/media/../../etc/passwd", nil, "").expect(t, http.StatusNotFound)

	ids := []string{first.ID}
	for i := 0; i < 5; i++ {
		var p photo
		e.upload("POST", "/profile/photos", pngBytes(t, 300, 300, uint8(20*i)), u.Token).expect(t, http.StatusCreated).decode(t, &p)
		ids = append(ids, p.ID)
	}
	e.upload("POST", "/profile/photos", pngBytes(t, 300, 300, 99), u.Token).expect(t, http.StatusConflict)

	// Reorder: last becomes main.
	reordered := append([]string{ids[5]}, ids[:5]...)
	var list struct {
		Photos []photo `json:"photos"`
	}
	e.do("PUT", "/profile/photos/order", map[string]any{"photoIds": reordered}, u.Token).expect(t, http.StatusOK).decode(t, &list)
	if list.Photos[0].ID != ids[5] || list.Photos[1].ID != ids[0] {
		t.Fatalf("unexpected order: %+v", list.Photos)
	}
	e.do("PUT", "/profile/photos/order", map[string]any{"photoIds": ids[:3]}, u.Token).expect(t, http.StatusBadRequest)

	// Another user can neither delete nor replace my photos.
	e.do("DELETE", "/profile/photos/"+ids[0], nil, other.Token).expect(t, http.StatusNotFound)
	e.upload("PUT", "/profile/photos/"+ids[0], pngBytes(t, 300, 300, 5), other.Token).expect(t, http.StatusNotFound)

	var replaced photo
	e.upload("PUT", "/profile/photos/"+ids[0], pngBytes(t, 300, 300, 5), u.Token).expect(t, http.StatusOK).decode(t, &replaced)
	if replaced.Position != 1 || replaced.URL == first.URL {
		t.Fatalf("replace must keep position and change content: %+v", replaced)
	}
	e.do("GET", pathOf(first.URL), nil, "").expect(t, http.StatusNotFound) // old file deleted

	e.do("DELETE", "/profile/photos/"+ids[5], nil, u.Token).expect(t, http.StatusNoContent)
	e.do("GET", "/profile", nil, u.Token).expect(t, http.StatusOK).decode(t, &struct{}{})
	var after struct {
		Photos     []photo `json:"photos"`
		IsComplete bool    `json:"isComplete"`
	}
	e.do("GET", "/profile", nil, u.Token).decode(t, &after)
	if len(after.Photos) != 5 || after.Photos[0].ID != replaced.ID || !after.IsComplete {
		t.Fatalf("positions must be compacted after delete: %+v", after.Photos)
	}
	for i, p := range after.Photos {
		if p.Position != i {
			t.Fatalf("non contiguous positions: %+v", after.Photos)
		}
	}

	var me authResp
	e.do("GET", "/me", nil, u.Token).expect(t, http.StatusOK).decode(t, &me.User)
	if !me.User.ProfileComplete || me.User.PhotoCount != 5 {
		t.Fatalf("unexpected me: %+v", me.User)
	}

	// Pausing the profile.
	var vis struct {
		IsVisible bool `json:"isVisible"`
	}
	e.do("PUT", "/profile/visibility", map[string]any{"isVisible": false}, u.Token).expect(t, http.StatusOK).decode(t, &vis)
	if vis.IsVisible {
		t.Fatal("expected hidden profile")
	}
}

func TestDiscoveryFilters(t *testing.T) {
	e := newEnv(t, generousLimits())
	ana := e.onboard(userSpec{name: "Ana", gender: "woman", birthdate: "1995-05-05", interestedIn: []string{"man"}, minAge: 25, maxAge: 40})
	ben := e.onboard(userSpec{name: "Ben", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"woman"}, latOffset: 0.05})
	gay := e.onboard(userSpec{name: "Carl", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"man"}})
	young := e.onboard(userSpec{name: "Dan", gender: "man", birthdate: time.Now().AddDate(-20, 0, 0).Format("2006-01-02"), interestedIn: []string{"woman"}})
	far := e.onboard(userSpec{name: "Eli", gender: "man", birthdate: "1990-01-01", interestedIn: []string{"woman"}, latOffset: 3})
	picky := e.onboard(userSpec{name: "Fred", gender: "man", birthdate: "1990-01-01", interestedIn: []string{"woman"}, minAge: 18, maxAge: 22})
	nophoto := e.onboard(userSpec{name: "Gus", gender: "man", birthdate: "1990-01-01", interestedIn: []string{"woman"}, noPhoto: true})
	paused := e.onboard(userSpec{name: "Hugo", gender: "man", birthdate: "1990-01-01", interestedIn: []string{"woman"}})
	e.do("PUT", "/profile/visibility", map[string]any{"isVisible": false}, paused.Token).expect(t, http.StatusOK)

	feed := e.feed(ana)
	if !containsProfile(feed, ben.ID) {
		t.Fatalf("Ana should see Ben: %+v", feed)
	}
	for name, u := range map[string]testUser{"gay": gay, "young": young, "far": far, "picky": picky, "nophoto": nophoto, "paused": paused} {
		if containsProfile(feed, u.ID) {
			t.Errorf("Ana must not see %s", name)
		}
	}
	for _, p := range feed {
		if p.UserID == ben.ID {
			if p.DistanceKm == nil || *p.DistanceKm < 4 || *p.DistanceKm > 7 {
				t.Fatalf("expected ~6 km approximate distance, got %v", p.DistanceKm)
			}
			if len(p.Photos) != 1 || !strings.Contains(p.Photos[0].URL, "sig=") {
				t.Fatalf("expected signed photo urls: %+v", p.Photos)
			}
		}
	}
	if containsProfile(feed, ana.ID) {
		t.Fatal("users must never see themselves")
	}

	// Incomplete profiles cannot browse.
	e.do("GET", "/discovery", nil, nophoto.Token).expect(t, http.StatusForbidden)
	fresh := e.register("fresh")
	e.do("GET", "/discovery", nil, fresh.Token).expect(t, http.StatusForbidden)
}

func TestMatchingAndChat(t *testing.T) {
	e := newEnv(t, generousLimits())
	ana := e.onboard(userSpec{name: "Ana", gender: "woman", birthdate: "1995-05-05", interestedIn: []string{"man"}})
	ben := e.onboard(userSpec{name: "Ben", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"woman"}})
	cid := e.onboard(userSpec{name: "Cid", gender: "man", birthdate: "1992-02-02", interestedIn: []string{"woman"}})

	// Validation and duplicate protection.
	e.do("POST", "/swipes", map[string]any{"targetUserId": ana.ID, "action": "like"}, ana.Token).expect(t, http.StatusBadRequest)
	e.do("POST", "/swipes", map[string]any{"targetUserId": ben.ID, "action": "superlike"}, ana.Token).expect(t, http.StatusBadRequest)
	e.do("POST", "/swipes", map[string]any{"targetUserId": "00000000-0000-0000-0000-000000000000", "action": "like"}, ana.Token).expect(t, http.StatusNotFound)

	if res := e.swipe(ana, cid.ID, "pass"); res.Matched {
		t.Fatal("a pass never matches")
	}
	e.do("POST", "/swipes", map[string]any{"targetUserId": cid.ID, "action": "like"}, ana.Token).expect(t, http.StatusConflict)
	if containsProfile(e.feed(ana), cid.ID) {
		t.Fatal("passed profiles must not reappear")
	}

	if res := e.swipe(ana, ben.ID, "like"); res.Matched {
		t.Fatal("one-sided like must not match")
	}

	// Ben sees the like for free, in his likes list and his feed.
	var likes struct {
		Profiles []publicProfile `json:"profiles"`
	}
	e.do("GET", "/likes/received", nil, ben.Token).expect(t, http.StatusOK).decode(t, &likes)
	if len(likes.Profiles) != 1 || likes.Profiles[0].UserID != ana.ID {
		t.Fatalf("expected Ana in Ben's likes: %+v", likes.Profiles)
	}
	var badges struct {
		LikesReceived       int `json:"likesReceived"`
		UnreadNotifications int `json:"unreadNotifications"`
		UnreadMessages      int `json:"unreadMessages"`
	}
	e.do("GET", "/me/badges", nil, ben.Token).expect(t, http.StatusOK).decode(t, &badges)
	if badges.LikesReceived != 1 || badges.UnreadNotifications != 1 {
		t.Fatalf("unexpected badges: %+v", badges)
	}
	for _, p := range e.feed(ben) {
		if p.UserID == ana.ID && !p.LikedYou {
			t.Fatal("likedYou should be set")
		}
	}

	res := e.swipe(ben, ana.ID, "like")
	if !res.Matched || res.Conversation == nil || res.Conversation.User.UserID != ana.ID {
		t.Fatalf("expected match with Ana: %+v", res)
	}
	convID := res.Conversation.ID
	var count int
	if err := e.pool.QueryRow(context.Background(), `
		SELECT COUNT(*) FROM matches WHERE user_low_id = LEAST($1::uuid, $2::uuid) AND user_high_id = GREATEST($1::uuid, $2::uuid)
	`, ana.ID, ben.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected exactly one match row, got %d (%v)", count, err)
	}
	if containsProfile(e.feed(ana), ben.ID) || containsProfile(e.feed(ben), ana.ID) {
		t.Fatal("matched users must leave discovery")
	}

	var notifs struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	e.do("GET", "/notifications", nil, ana.Token).expect(t, http.StatusOK).decode(t, &notifs)
	if len(notifs.Notifications) != 1 || notifs.Notifications[0].Type != "match" {
		t.Fatalf("Ana should have a match notification: %+v", notifs)
	}
	e.do("POST", "/notifications/read-all", nil, ana.Token).expect(t, http.StatusNoContent)

	convs := e.conversations(ana)
	if len(convs) != 1 || convs[0].ID != convID || convs[0].User.FirstName != "Ben" || convs[0].User.PhotoURL == nil {
		t.Fatalf("unexpected conversations: %+v", convs)
	}

	// Outsiders can never read or write the conversation.
	e.do("GET", "/conversations/"+convID+"/messages", nil, cid.Token).expect(t, http.StatusNotFound)
	e.do("POST", "/conversations/"+convID+"/messages", map[string]any{"body": "hi"}, cid.Token).expect(t, http.StatusNotFound)
	e.do("POST", "/conversations/"+convID+"/read", nil, cid.Token).expect(t, http.StatusNotFound)
	e.do("DELETE", "/matches/"+res.Conversation.MatchID, nil, cid.Token).expect(t, http.StatusNotFound)

	e.do("POST", "/conversations/"+convID+"/messages", map[string]any{"body": "   "}, ana.Token).expect(t, http.StatusBadRequest)
	e.do("POST", "/conversations/"+convID+"/messages", map[string]any{"body": strings.Repeat("a", 2001)}, ana.Token).expect(t, http.StatusBadRequest)
	for _, body := range []string{"Salut Ben !", "Tu fais quoi ce week-end ?"} {
		e.do("POST", "/conversations/"+convID+"/messages", map[string]any{"body": body}, ana.Token).expect(t, http.StatusCreated)
	}

	e.do("GET", "/me/badges", nil, ben.Token).decode(t, &badges)
	if badges.UnreadMessages != 2 {
		t.Fatalf("Ben should have 2 unread messages, got %+v", badges)
	}

	type msgPage struct {
		Messages []struct {
			Body     string `json:"body"`
			SenderID string `json:"senderId"`
		} `json:"messages"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
		NextCursor      *string    `json:"nextCursor"`
	}
	var page msgPage
	e.do("GET", "/conversations/"+convID+"/messages?limit=1", nil, ben.Token).expect(t, http.StatusOK).decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].Body != "Tu fais quoi ce week-end ?" || page.NextCursor == nil {
		t.Fatalf("unexpected first page: %+v", page)
	}
	var page2 msgPage
	e.do("GET", "/conversations/"+convID+"/messages?limit=1&cursor="+*page.NextCursor, nil, ben.Token).expect(t, http.StatusOK).decode(t, &page2)
	if len(page2.Messages) != 1 || page2.Messages[0].Body != "Salut Ben !" {
		t.Fatalf("unexpected second page: %+v", page2)
	}
	e.do("GET", "/conversations/"+convID+"/messages?cursor=bogus", nil, ben.Token).expect(t, http.StatusBadRequest)

	e.do("POST", "/conversations/"+convID+"/read", nil, ben.Token).expect(t, http.StatusNoContent)
	var anaView msgPage
	e.do("GET", "/conversations/"+convID+"/messages", nil, ana.Token).decode(t, &anaView)
	if anaView.OtherLastReadAt == nil {
		t.Fatal("Ana should see that Ben read the messages")
	}
	if c := e.conversations(ben); c[0].UnreadCount != 0 || c[0].LastMessage == nil {
		t.Fatalf("unexpected summary after read: %+v", c)
	}

	// Local deletion hides the history for Ana only.
	e.do("DELETE", "/conversations/"+convID, nil, ana.Token).expect(t, http.StatusNoContent)
	if len(e.conversations(ana)) != 0 {
		t.Fatal("hidden conversation should disappear for Ana")
	}
	if len(e.conversations(ben)) != 1 {
		t.Fatal("hiding is local to Ana")
	}
	e.do("POST", "/conversations/"+convID+"/messages", map[string]any{"body": "Coucou ?"}, ben.Token).expect(t, http.StatusCreated)
	var hiddenView msgPage
	e.do("GET", "/conversations/"+convID+"/messages", nil, ana.Token).decode(t, &hiddenView)
	if len(e.conversations(ana)) != 1 || len(hiddenView.Messages) != 1 || hiddenView.Messages[0].Body != "Coucou ?" {
		t.Fatalf("conversation should come back with only new messages: %+v", hiddenView)
	}

	// Unmatch removes the conversation for both.
	e.do("DELETE", "/matches/"+res.Conversation.MatchID, nil, ana.Token).expect(t, http.StatusNoContent)
	e.do("GET", "/conversations/"+convID+"/messages", nil, ben.Token).expect(t, http.StatusNotFound)
	if len(e.conversations(ben)) != 0 {
		t.Fatal("unmatch should remove the conversation for both")
	}
	if containsProfile(e.feed(ben), ana.ID) {
		t.Fatal("unmatched users are not suggested again")
	}
}

func TestConcurrentMutualLikesCreateOneMatch(t *testing.T) {
	e := newEnv(t, generousLimits())
	for i := 0; i < 5; i++ {
		a := e.onboard(userSpec{name: "Amy", gender: "woman", birthdate: "1995-05-05", interestedIn: []string{"man"}})
		b := e.onboard(userSpec{name: "Bob", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"woman"}})
		var wg sync.WaitGroup
		results := make([]swipeResult, 2)
		for j, pair := range [][2]testUser{{a, b}, {b, a}} {
			wg.Add(1)
			go func(j int, from, to testUser) {
				defer wg.Done()
				r := e.do("POST", "/swipes", map[string]any{"targetUserId": to.ID, "action": "like"}, from.Token)
				if r.Status == http.StatusOK {
					r.decode(t, &results[j])
				} else {
					t.Errorf("swipe failed: %d %s", r.Status, r.Body)
				}
			}(j, pair[0], pair[1])
		}
		wg.Wait()
		if results[0].Matched == results[1].Matched {
			t.Fatalf("exactly one of the concurrent likes must report the match: %+v", results)
		}
		var count int
		if err := e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM conversation_participants WHERE user_id = $1`, a.ID).Scan(&count); err != nil || count != 1 {
			t.Fatalf("expected one conversation, got %d (%v)", count, err)
		}
	}
}

func TestBlockAndReport(t *testing.T) {
	e := newEnv(t, generousLimits())
	ana := e.onboard(userSpec{name: "Ana", gender: "woman", birthdate: "1995-05-05", interestedIn: []string{"man"}})
	ben := e.onboard(userSpec{name: "Ben", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"woman"}})
	e.swipe(ana, ben.ID, "like")
	res := e.swipe(ben, ana.ID, "like")
	if !res.Matched {
		t.Fatal("expected match")
	}

	e.do("POST", "/blocks", map[string]any{"userId": ana.ID}, ana.Token).expect(t, http.StatusBadRequest)
	e.do("POST", "/blocks", map[string]any{"userId": ben.ID}, ana.Token).expect(t, http.StatusNoContent)
	e.do("POST", "/blocks", map[string]any{"userId": ben.ID}, ana.Token).expect(t, http.StatusNoContent) // idempotent
	e.do("GET", "/conversations/"+res.Conversation.ID+"/messages", nil, ben.Token).expect(t, http.StatusNotFound)
	e.do("GET", "/profiles/"+ana.ID, nil, ben.Token).expect(t, http.StatusNotFound)
	e.do("GET", "/profiles/"+ben.ID, nil, ana.Token).expect(t, http.StatusNotFound)

	var blocks struct {
		Blocks []struct {
			UserID    string `json:"userId"`
			FirstName string `json:"firstName"`
		} `json:"blocks"`
	}
	e.do("GET", "/blocks", nil, ana.Token).expect(t, http.StatusOK).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].FirstName != "Ben" {
		t.Fatalf("unexpected blocks: %+v", blocks)
	}
	e.do("DELETE", "/blocks/"+ben.ID, nil, ana.Token).expect(t, http.StatusNoContent)
	e.do("DELETE", "/blocks/"+ben.ID, nil, ana.Token).expect(t, http.StatusNotFound)

	// Three distinct reports hide a profile from discovery.
	target := e.onboard(userSpec{name: "Spam", gender: "man", birthdate: "1990-01-01", interestedIn: []string{"woman"}})
	viewer := e.onboard(userSpec{name: "Viv", gender: "woman", birthdate: "1995-01-01", interestedIn: []string{"man"}})
	if !containsProfile(e.feed(viewer), target.ID) {
		t.Fatal("viewer should see the target before reports")
	}
	e.do("POST", "/reports", map[string]any{"userId": target.ID, "reason": "nope"}, ana.Token).expect(t, http.StatusBadRequest)
	for i := 0; i < 3; i++ {
		reporter := e.onboard(userSpec{name: "Rep", gender: "woman", birthdate: "1995-01-01", interestedIn: []string{"man"}})
		e.do("POST", "/reports", map[string]any{"userId": target.ID, "reason": "spam", "details": "sends links"}, reporter.Token).
			expect(t, http.StatusCreated)
		if r := e.do("GET", "/profiles/"+target.ID, nil, reporter.Token); r.Status != http.StatusNotFound {
			t.Fatal("reporting must also block")
		}
	}
	if containsProfile(e.feed(viewer), target.ID) {
		t.Fatal("reported profile should be under review and hidden")
	}
}

func TestDeleteAccountRemovesEverything(t *testing.T) {
	e := newEnv(t, generousLimits())
	ana := e.onboard(userSpec{name: "Ana", gender: "woman", birthdate: "1995-05-05", interestedIn: []string{"man"}})
	ben := e.onboard(userSpec{name: "Ben", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"woman"}})
	e.swipe(ana, ben.ID, "like")
	res := e.swipe(ben, ana.ID, "like")
	e.do("POST", "/conversations/"+res.Conversation.ID+"/messages", map[string]any{"body": "hello"}, ana.Token).expect(t, http.StatusCreated)

	countFiles := func() int {
		n := 0
		_ = filepath.Walk(e.uploadDir, func(_ string, info os.FileInfo, _ error) error {
			if info != nil && !info.IsDir() {
				n++
			}
			return nil
		})
		return n
	}
	if countFiles() != 2 {
		t.Fatalf("expected 2 stored photos, got %d", countFiles())
	}

	e.do("DELETE", "/me", map[string]any{"password": "wrong"}, ana.Token).expect(t, http.StatusBadRequest)
	e.do("DELETE", "/me", map[string]any{"password": testPassword}, ana.Token).expect(t, http.StatusNoContent)

	if countFiles() != 1 {
		t.Fatalf("Ana's photo files must be deleted, %d left", countFiles())
	}
	e.do("POST", "/auth/login", map[string]any{"email": ana.Email, "password": testPassword}, "").expect(t, http.StatusUnauthorized)
	if len(e.conversations(ben)) != 0 {
		t.Fatal("partner conversation must be gone")
	}
	var leftovers int
	if err := e.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM messages WHERE sender_id = $1) + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM photos WHERE user_id = $1) + (SELECT COUNT(*) FROM profiles WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM notifications WHERE user_id = $1 OR data->>'userId' = $1::text)
	`, ana.ID).Scan(&leftovers); err != nil || leftovers != 0 {
		t.Fatalf("expected no leftover data, got %d (%v)", leftovers, err)
	}
}

func TestRealtimeMessages(t *testing.T) {
	e := newEnv(t, generousLimits())
	ana := e.onboard(userSpec{name: "Ana", gender: "woman", birthdate: "1995-05-05", interestedIn: []string{"man"}})
	ben := e.onboard(userSpec{name: "Ben", gender: "man", birthdate: "1993-03-03", interestedIn: []string{"woman"}})

	srv := httptest.NewServer(e.router)
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"

	// Bad token is rejected with 4401.
	bad, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = bad.WriteJSON(map[string]string{"type": "auth", "token": "nope"})
	_ = bad.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err = bad.ReadMessage()
	if !websocket.IsCloseError(err, 4401) {
		t.Fatalf("expected 4401 close, got %v", err)
	}
	bad.Close()

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": ben.Token}); err != nil {
		t.Fatal(err)
	}
	read := func() map[string]any {
		var ev map[string]any
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if err := conn.ReadJSON(&ev); err != nil {
			t.Fatalf("read event: %v", err)
		}
		return ev
	}
	if ev := read(); ev["type"] != "ready" {
		t.Fatalf("expected ready, got %v", ev)
	}

	e.swipe(ben, ana.ID, "like")
	res := e.swipe(ana, ben.ID, "like")
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		seen[read()["type"].(string)] = true
	}
	if !seen["match.created"] || !seen["notification.created"] {
		t.Fatalf("expected match + notification events, got %v", seen)
	}

	e.do("POST", "/conversations/"+res.Conversation.ID+"/messages", map[string]any{"body": "en direct"}, ana.Token).expect(t, http.StatusCreated)
	ev := read()
	data, _ := ev["data"].(map[string]any)
	if ev["type"] != "message.created" || data["body"] != "en direct" {
		t.Fatalf("unexpected event %v", ev)
	}
}

func TestRateLimiting(t *testing.T) {
	limits := generousLimits()
	limits.Auth = 2
	e := newEnv(t, limits)
	for i := 0; i < 2; i++ {
		e.do("POST", "/auth/login", map[string]any{"email": "x@meetsme.test", "password": "Password1"}, "").expect(t, http.StatusUnauthorized)
	}
	r := e.do("POST", "/auth/login", map[string]any{"email": "x@meetsme.test", "password": "Password1"}, "").expect(t, http.StatusTooManyRequests)
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}
