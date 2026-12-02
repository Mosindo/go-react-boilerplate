package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gorilla/websocket"
)

var (
	alice = profileSpec{Name: "Alice", Gender: "woman", Birthdate: "1994-05-02", Seeking: []string{"man"}, Lat: 45.7640, Lng: 4.8357}
	bruno = profileSpec{Name: "Bruno", Gender: "man", Birthdate: "1992-11-20", Seeking: []string{"woman"}, Lat: 45.7500, Lng: 4.8500}
	chloe = profileSpec{Name: "Chloé", Gender: "woman", Birthdate: "1996-01-15", Seeking: []string{"woman"}, Lat: 45.76, Lng: 4.84}
)

type card struct {
	UserID     string `json:"userId"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	Photos     []struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	} `json:"photos"`
	Interests []struct {
		ID int `json:"id"`
	} `json:"interests"`
}

func feedIDs(t *testing.T, env *testEnv, m member) []string {
	t.Helper()
	var feed struct {
		Profiles []card `json:"profiles"`
	}
	env.expect(env.do("GET", "/discovery", m.Token, nil), 200).decode(t, &feed)
	ids := make([]string, 0, len(feed.Profiles))
	for _, p := range feed.Profiles {
		ids = append(ids, p.UserID)
	}
	return ids
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func TestHealth(t *testing.T) {
	env := newTestEnv(t, noLimits())
	env.expect(env.do("GET", "/health", "", nil), 200)
	env.expect(env.do("GET", "/does-not-exist", "", nil), 404)
}

func TestAuthLifecycle(t *testing.T) {
	env := newTestEnv(t, noLimits())

	env.expect(env.do("POST", "/auth/register", "", map[string]string{"email": "weak@lueur.test", "password": "short"}), 400)
	env.expect(env.do("POST", "/auth/register", "", map[string]string{"email": "not-an-email", "password": "Motdepasse1"}), 400)

	var reg authPayload
	env.expect(env.do("POST", "/auth/register", "", map[string]string{"email": "  Mixed.Case@Lueur.TEST ", "password": "Motdepasse1"}), 201).decode(t, &reg)
	if reg.User.Email != "mixed.case@lueur.test" || reg.User.OnboardingComplete {
		t.Fatalf("unexpected user %+v", reg.User)
	}
	env.expect(env.do("POST", "/auth/register", "", map[string]string{"email": "mixed.case@lueur.test", "password": "Motdepasse1"}), 409)
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "mixed.case@lueur.test", "password": "Wrongpass1"}), 401)
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "nobody@lueur.test", "password": "Wrongpass1"}), 401)

	var login authPayload
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "MIXED.case@lueur.test", "password": "Motdepasse1"}), 200).decode(t, &login)
	env.expect(env.do("GET", "/me", login.AccessToken, nil), 200)
	env.expect(env.do("GET", "/me", "", nil), 401)
	env.expect(env.do("GET", "/me", "garbage", nil), 401)

	var refreshed authPayload
	env.expect(env.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}), 200).decode(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatalf("refresh token must rotate")
	}
	env.expect(env.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}), 401)

	env.expect(env.do("GET", "/me", refreshed.AccessToken, nil), 200)
	env.expect(env.do("POST", "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}), 204)
	env.expect(env.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": refreshed.RefreshToken}), 401)
	// The access token of a revoked session stops working immediately.
	if r := env.do("GET", "/me", refreshed.AccessToken, nil); r.Status != 401 || !strings.Contains(string(r.Body), "session_revoked") {
		t.Fatalf("revoked session must be rejected, got %d %s", r.Status, r.Body)
	}

	// Password change revokes other sessions.
	env.expect(env.do("POST", "/me/password", reg.AccessToken, map[string]string{"currentPassword": "nope", "newPassword": "Nouveau123"}), 403)
	var other authPayload
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "mixed.case@lueur.test", "password": "Motdepasse1"}), 200).decode(t, &other)
	env.expect(env.do("POST", "/me/password", reg.AccessToken, map[string]string{"currentPassword": "Motdepasse1", "newPassword": "Nouveau123"}), 204)
	env.expect(env.do("GET", "/me", other.AccessToken, nil), 401) // other devices are signed out
	env.expect(env.do("GET", "/me", reg.AccessToken, nil), 200)   // the current one is kept
	env.expect(env.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": reg.RefreshToken}), 200)
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "mixed.case@lueur.test", "password": "Nouveau123"}), 200)
}

func TestPasswordReset(t *testing.T) {
	env := newTestEnv(t, noLimits())
	m := env.register("reset")

	env.expect(env.do("POST", "/auth/password/forgot", "", map[string]string{"email": "unknown@lueur.test"}), 202)
	env.expect(env.do("POST", "/auth/password/forgot", "", map[string]string{"email": m.Email}), 202)
	code := env.mailer.code(t, m.Email)

	env.expect(env.do("POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": "AAAAAAAA", "password": "Nouveau123"}), 400)
	env.expect(env.do("POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": strings.ToLower(code[:4]) + "-" + code[4:], "password": "Nouveau123"}), 204)
	// Single use, and every session was revoked.
	env.expect(env.do("POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "password": "Autre1234"}), 400)
	env.expect(env.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": m.Refresh}), 401)
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": m.Email, "password": "Nouveau123"}), 200)

	// Brute force protection: the code dies after 5 wrong attempts.
	env.expect(env.do("POST", "/auth/password/forgot", "", map[string]string{"email": m.Email}), 202)
	code = env.mailer.code(t, m.Email)
	for i := 0; i < 5; i++ {
		env.expect(env.do("POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": "ZZZZZZZZ", "password": "Nouveau123"}), 400)
	}
	env.expect(env.do("POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "password": "Nouveau123"}), 400)
}

func TestProfileAndPhotos(t *testing.T) {
	env := newTestEnv(t, noLimits())
	m := env.register("profile")

	env.expect(env.do("GET", "/me/profile", m.Token, nil), 404)
	env.expect(env.do("PUT", "/me/preferences", m.Token, map[string]any{"interestedIn": []string{"man"}, "ageMin": 18, "ageMax": 40, "maxDistanceKm": 20}), 409)
	env.expect(env.do("PUT", "/me/profile", m.Token, map[string]any{"firstName": "Zoé", "birthdate": time.Now().AddDate(-17, 0, 0).Format("2006-01-02"), "gender": "woman"}), 400)
	env.expect(env.do("PUT", "/me/profile", m.Token, map[string]any{"firstName": "Zoé", "birthdate": "1999-02-03", "gender": "woman", "interestIds": []int{9999}}), 400)

	var interests struct {
		Interests []struct{ ID int } `json:"interests"`
	}
	env.expect(env.do("GET", "/interests", m.Token, nil), 200).decode(t, &interests)
	if len(interests.Interests) < 20 {
		t.Fatalf("expected interest catalog, got %d", len(interests.Interests))
	}

	var profile struct {
		FirstName   string `json:"firstName"`
		Age         int    `json:"age"`
		HasLocation bool   `json:"hasLocation"`
		Interests   []any  `json:"interests"`
		Preferences *struct {
			InterestedIn []string `json:"interestedIn"`
		} `json:"preferences"`
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	env.expect(env.do("PUT", "/me/profile", m.Token, map[string]any{"firstName": " Zoé ", "birthdate": "1999-02-03", "gender": "woman", "bio": "Hello", "interestIds": []int{1, 2, 3}}), 200).decode(t, &profile)
	if profile.FirstName != "Zoé" || len(profile.Interests) != 3 || profile.Preferences != nil {
		t.Fatalf("unexpected profile %+v", profile)
	}
	env.expect(env.do("PUT", "/me/preferences", m.Token, map[string]any{"interestedIn": []string{"man", "nonbinary"}, "ageMin": 25, "ageMax": 40, "maxDistanceKm": 20}), 200)
	env.expect(env.do("PUT", "/me/location", m.Token, map[string]float64{"latitude": 48.8566139, "longitude": 2.3522219}), 204)
	env.expect(env.do("PUT", "/me/location", m.Token, map[string]float64{"latitude": 120, "longitude": 2}), 400)

	var lat, lng float64
	if err := env.pool.QueryRow(t.Context(), `SELECT lat_approx, lng_approx FROM profiles WHERE user_id = $1`, m.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("location must be stored rounded, got %v,%v", lat, lng)
	}

	// Photos: validation, upload, limit, order, replace, delete.
	env.expect(env.upload("POST", "/me/photos", m.Token, []byte("<svg onload=alert(1)>")), 415)
	var me authPayload
	for i := 0; i < 6; i++ {
		env.expect(env.upload("POST", "/me/photos", m.Token, testImage(t, uint8(i*30))), 201)
	}
	env.expect(env.upload("POST", "/me/photos", m.Token, testImage(t, 1)), 409)
	env.expect(env.do("GET", "/me", m.Token, nil), 200).decode(t, &me.User)
	if !me.User.OnboardingComplete {
		t.Fatalf("onboarding should be complete")
	}

	env.expect(env.do("GET", "/me/profile", m.Token, nil), 200).decode(t, &profile)
	if len(profile.Photos) != 6 || !profile.HasLocation {
		t.Fatalf("unexpected profile %+v", profile)
	}
	ids := make([]string, 0, 6)
	for i := len(profile.Photos) - 1; i >= 0; i-- {
		ids = append(ids, profile.Photos[i].ID)
	}
	env.expect(env.do("PUT", "/me/photos/order", m.Token, map[string]any{"photoIds": ids[:5]}), 400)
	var ordered struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	env.expect(env.do("PUT", "/me/photos/order", m.Token, map[string]any{"photoIds": ids}), 200).decode(t, &ordered)
	if ordered.Photos[0].ID != ids[0] || ordered.Photos[0].Position != 0 {
		t.Fatalf("reorder failed: %+v", ordered.Photos)
	}

	// Signed media URL: served with the right signature only.
	media := env.do("GET", ordered.Photos[0].URL, "", nil)
	env.expect(media, 200)
	if !strings.HasPrefix(string(media.Body), "\xff\xd8") {
		t.Fatalf("expected a JPEG")
	}
	env.expect(env.do("GET", strings.Replace(ordered.Photos[0].URL, "sig=", "sig=x", 1), "", nil), 403)
	env.expect(env.do("GET", "/media/photos/"+ordered.Photos[0].ID, "", nil), 403)

	var replaced struct {
		ID string `json:"id"`
	}
	env.expect(env.upload("PUT", "/me/photos/"+ordered.Photos[0].ID, m.Token, testImage(t, 200)), 200).decode(t, &replaced)
	if replaced.ID == ordered.Photos[0].ID {
		t.Fatalf("a replaced photo must get a new id")
	}
	env.expect(env.do("GET", ordered.Photos[0].URL, "", nil), 404) // old signed URL is dead
	env.expect(env.do("GET", "/me/photos", m.Token, nil), 200).decode(t, &ordered)
	env.expect(env.do("DELETE", "/me/photos/"+ordered.Photos[1].ID, m.Token, nil), 204)
	env.expect(env.do("GET", "/me/photos", m.Token, nil), 200).decode(t, &ordered)
	for i, p := range ordered.Photos {
		if p.Position != i {
			t.Fatalf("positions must be compact after delete: %+v", ordered.Photos)
		}
	}
	for len(ordered.Photos) > 1 {
		env.expect(env.do("DELETE", "/me/photos/"+ordered.Photos[0].ID, m.Token, nil), 204)
		env.expect(env.do("GET", "/me/photos", m.Token, nil), 200).decode(t, &ordered)
	}
	env.expect(env.do("DELETE", "/me/photos/"+ordered.Photos[0].ID, m.Token, nil), 409)

	// Another member cannot touch these photos.
	other := env.register("intruder")
	env.expect(env.do("DELETE", "/me/photos/"+ordered.Photos[0].ID, other.Token, nil), 404)
	env.expect(env.upload("PUT", "/me/photos/"+ordered.Photos[0].ID, other.Token, testImage(t, 9)), 404)
}

func TestDiscoveryMatchChatFlow(t *testing.T) {
	env := newTestEnv(t, noLimits())
	a := env.onboard("alice", alice)
	b := env.onboard("bruno", bruno)
	c := env.onboard("chloe", chloe)
	incomplete := env.register("incomplete")

	env.expect(env.do("GET", "/discovery", incomplete.Token, nil), 409)

	// Mutual preferences: Alice and Bruno see each other, Chloé (seeking women) sees nobody
	// who wants her except... nobody here seeks women except Bruno, whom she does not seek.
	aFeed := feedIDs(t, env, a)
	if !contains(aFeed, b.ID) || contains(aFeed, c.ID) {
		t.Fatalf("unexpected feed for Alice: %v", aFeed)
	}
	if ids := feedIDs(t, env, c); len(ids) != 0 {
		t.Fatalf("Chloé should see nobody, got %v", ids)
	}

	var bobCard struct {
		Profiles []card `json:"profiles"`
	}
	env.expect(env.do("GET", "/discovery", a.Token, nil), 200).decode(t, &bobCard)
	if bobCard.Profiles[0].DistanceKm == nil || *bobCard.Profiles[0].DistanceKm < 1 || len(bobCard.Profiles[0].Photos) != 1 {
		t.Fatalf("unexpected card %+v", bobCard.Profiles[0])
	}
	if strings.Contains(string(env.do("GET", "/discovery", a.Token, nil).Body), "lat") {
		t.Fatalf("discovery must not leak coordinates")
	}

	// Swipe validation.
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": a.ID, "action": "like"}), 400)
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": b.ID, "action": "superlike"}), 400)
	env.expect(env.do("POST", "/swipes", incomplete.Token, map[string]string{"targetUserId": b.ID, "action": "like"}), 409)
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": incomplete.ID, "action": "like"}), 404)
	// Chloé only wants to meet women: Bruno cannot like her by id, bypassing her preferences.
	env.expect(env.do("POST", "/swipes", b.Token, map[string]string{"targetUserId": c.ID, "action": "like"}), 404)

	var swipe struct {
		Matched bool `json:"matched"`
		Match   *struct {
			MatchID        string `json:"matchId"`
			ConversationID string `json:"conversationId"`
		} `json:"match"`
	}
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": b.ID, "action": "like"}), 200).decode(t, &swipe)
	if swipe.Matched {
		t.Fatalf("one-way like must not match")
	}
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": b.ID, "action": "like"}), 409)
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": b.ID, "action": "pass"}), 409)
	if contains(feedIDs(t, env, a), b.ID) {
		t.Fatalf("already swiped profiles must not reappear")
	}

	// Bruno sees Alice among received likes, and as a badge.
	var likes struct {
		Likes []struct {
			Profile card `json:"profile"`
		} `json:"likes"`
	}
	env.expect(env.do("GET", "/likes/received", b.Token, nil), 200).decode(t, &likes)
	if len(likes.Likes) != 1 || likes.Likes[0].Profile.UserID != a.ID {
		t.Fatalf("expected Alice in Bruno's likes: %+v", likes)
	}
	var badges struct {
		UnreadNotifications, UnreadMessages, LikesReceived int
	}
	env.expect(env.do("GET", "/me/badges", b.Token, nil), 200).decode(t, &badges)
	if badges.LikesReceived != 1 {
		t.Fatalf("expected 1 like badge, got %+v", badges)
	}

	// Realtime: Alice listens on a WebSocket.
	events := connectRealtime(t, env, a)

	env.expect(env.do("POST", "/swipes", b.Token, map[string]string{"targetUserId": a.ID, "action": "like"}), 200).decode(t, &swipe)
	if !swipe.Matched || swipe.Match == nil || swipe.Match.ConversationID == "" {
		t.Fatalf("mutual like must create a match: %+v", swipe)
	}
	waitEvent(t, events, "match.created")
	var matchCount int
	_ = env.pool.QueryRow(t.Context(), `SELECT count(*) FROM matches`).Scan(&matchCount)
	if matchCount != 1 {
		t.Fatalf("expected exactly one match, got %d", matchCount)
	}
	conv := swipe.Match.ConversationID

	// Both see the conversation and a match notification.
	for _, m := range []member{a, b} {
		var list struct {
			Conversations []struct {
				ID   string `json:"id"`
				Peer card   `json:"peer"`
			} `json:"conversations"`
		}
		env.expect(env.do("GET", "/conversations", m.Token, nil), 200).decode(t, &list)
		if len(list.Conversations) != 1 || list.Conversations[0].ID != conv {
			t.Fatalf("expected the new conversation: %+v", list)
		}
		var notifs struct {
			Notifications []struct {
				ID   string `json:"id"`
				Type string `json:"type"`
			} `json:"notifications"`
		}
		env.expect(env.do("GET", "/notifications", m.Token, nil), 200).decode(t, &notifs)
		if len(notifs.Notifications) != 1 || notifs.Notifications[0].Type != "match" {
			t.Fatalf("expected a match notification: %+v", notifs)
		}
		env.expect(env.do("POST", "/notifications/"+notifs.Notifications[0].ID+"/read", m.Token, nil), 204)
	}

	// Chat permissions: an outsider can neither read nor write.
	env.expect(env.do("GET", "/conversations/"+conv+"/messages", c.Token, nil), 404)
	env.expect(env.do("POST", "/conversations/"+conv+"/messages", c.Token, map[string]string{"body": "intrusion"}), 404)
	env.expect(env.do("POST", "/conversations/"+conv+"/read", c.Token, nil), 404)
	env.expect(env.do("GET", "/conversations/"+conv, c.Token, nil), 404)

	env.expect(env.do("POST", "/conversations/"+conv+"/messages", b.Token, map[string]string{"body": "   "}), 400)
	env.expect(env.do("POST", "/conversations/"+conv+"/messages", b.Token, map[string]string{"body": "Salut Alice !"}), 201)
	ev := waitEvent(t, events, "message.created")
	if !strings.Contains(string(ev), "Salut Alice") {
		t.Fatalf("unexpected realtime payload %s", ev)
	}

	env.expect(env.do("GET", "/me/badges", a.Token, nil), 200).decode(t, &badges)
	if badges.UnreadMessages != 1 {
		t.Fatalf("expected 1 unread message, got %+v", badges)
	}
	for i := 0; i < 4; i++ {
		env.expect(env.do("POST", "/conversations/"+conv+"/messages", a.Token, map[string]string{"body": "Message " + string(rune('A'+i))}), 201)
	}
	// Keyset pagination, newest first.
	var page struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
		NextCursor string `json:"nextCursor"`
	}
	env.expect(env.do("GET", "/conversations/"+conv+"/messages?limit=3", a.Token, nil), 200).decode(t, &page)
	if len(page.Messages) != 3 || page.Messages[0].Body != "Message D" || page.NextCursor == "" {
		t.Fatalf("unexpected first page %+v", page)
	}
	env.expect(env.do("GET", "/conversations/"+conv+"/messages?limit=3&cursor="+page.NextCursor, a.Token, nil), 200).decode(t, &page)
	if len(page.Messages) != 2 || page.Messages[1].Body != "Salut Alice !" {
		t.Fatalf("unexpected second page %+v", page)
	}
	env.expect(env.do("GET", "/conversations/"+conv+"/messages?cursor=garbage", a.Token, nil), 400)

	// Read receipts.
	env.expect(env.do("POST", "/conversations/"+conv+"/read", b.Token, nil), 200)
	waitEvent(t, events, "conversation.read")
	var thread struct {
		PeerLastReadAt *time.Time `json:"peerLastReadAt"`
	}
	env.expect(env.do("GET", "/conversations/"+conv+"/messages", a.Token, nil), 200).decode(t, &thread)
	if thread.PeerLastReadAt == nil {
		t.Fatalf("expected peer read receipt")
	}

	// Local delete hides history for one side only, until a new message arrives.
	env.expect(env.do("DELETE", "/conversations/"+conv, a.Token, nil), 204)
	var list struct {
		Conversations []struct{ ID string } `json:"conversations"`
	}
	env.expect(env.do("GET", "/conversations", a.Token, nil), 200).decode(t, &list)
	if len(list.Conversations) != 0 {
		t.Fatalf("hidden conversation must disappear for Alice")
	}
	env.expect(env.do("GET", "/conversations", b.Token, nil), 200).decode(t, &list)
	if len(list.Conversations) != 1 {
		t.Fatalf("Bruno must still see the conversation")
	}
	env.expect(env.do("POST", "/conversations/"+conv+"/messages", b.Token, map[string]string{"body": "Tu es là ?"}), 201)
	env.expect(env.do("GET", "/conversations/"+conv+"/messages", a.Token, nil), 200).decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].Body != "Tu es là ?" {
		t.Fatalf("Alice must only see messages after her local delete: %+v", page)
	}

	// Public profile access, then block: everything disappears for both sides.
	env.expect(env.do("GET", "/profiles/"+b.ID, a.Token, nil), 200)
	env.expect(env.do("POST", "/blocks", b.Token, map[string]string{"userId": a.ID}), 204)
	waitEvent(t, events, "match.ended")
	env.expect(env.do("GET", "/profiles/"+b.ID, a.Token, nil), 404)
	env.expect(env.do("GET", "/profiles/"+a.ID, b.Token, nil), 404)
	env.expect(env.do("GET", "/conversations/"+conv+"/messages", a.Token, nil), 404)
	env.expect(env.do("POST", "/conversations/"+conv+"/messages", b.Token, map[string]string{"body": "x"}), 404)
	env.expect(env.do("GET", "/conversations", a.Token, nil), 200).decode(t, &list)
	if len(list.Conversations) != 0 {
		t.Fatalf("blocked conversation must disappear")
	}
	var blocks struct {
		Blocks []struct{ UserID string } `json:"blocks"`
	}
	env.expect(env.do("GET", "/blocks", b.Token, nil), 200).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != a.ID {
		t.Fatalf("unexpected block list %+v", blocks)
	}
	env.expect(env.do("DELETE", "/blocks/"+a.ID, b.Token, nil), 204)
	env.expect(env.do("GET", "/conversations/"+conv+"/messages", a.Token, nil), 404) // match stays ended
}

func TestReportBlocksAndUnmatch(t *testing.T) {
	env := newTestEnv(t, noLimits())
	a := env.onboard("alice", alice)
	b := env.onboard("bruno", bruno)
	b2 := env.onboard("bruno2", profileSpec{Name: "Basile", Gender: "man", Birthdate: "1990-01-01", Seeking: []string{"woman"}})

	env.expect(env.do("POST", "/reports", a.Token, map[string]string{"userId": b2.ID, "reason": "nope"}), 400)
	env.expect(env.do("POST", "/reports", a.Token, map[string]string{"userId": a.ID, "reason": "scam"}), 400)
	env.expect(env.do("POST", "/reports", a.Token, map[string]string{"userId": "00000000-0000-0000-0000-000000000000", "reason": "scam"}), 404)
	env.expect(env.do("POST", "/reports", a.Token, map[string]string{"userId": b2.ID, "reason": "fake_profile", "details": "Photos volées"}), 201)
	if contains(feedIDs(t, env, a), b2.ID) || contains(feedIDs(t, env, b2), a.ID) {
		t.Fatalf("reported member must disappear from both feeds")
	}
	env.expect(env.do("POST", "/swipes", b2.Token, map[string]string{"targetUserId": a.ID, "action": "like"}), 404)

	var swipe struct {
		Match *struct {
			MatchID        string `json:"matchId"`
			ConversationID string `json:"conversationId"`
		} `json:"match"`
	}
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": b.ID, "action": "like"}), 200)
	env.expect(env.do("POST", "/swipes", b.Token, map[string]string{"targetUserId": a.ID, "action": "like"}), 200).decode(t, &swipe)
	env.expect(env.do("DELETE", "/matches/"+swipe.Match.MatchID, b2.Token, nil), 404)
	env.expect(env.do("DELETE", "/matches/"+swipe.Match.MatchID, a.Token, nil), 204)
	var notifs struct {
		Notifications []any `json:"notifications"`
	}
	env.expect(env.do("GET", "/notifications", b.Token, nil), 200).decode(t, &notifs)
	if len(notifs.Notifications) != 0 {
		t.Fatalf("match notifications must be removed after an unmatch: %+v", notifs)
	}
	env.expect(env.do("DELETE", "/matches/"+swipe.Match.MatchID, a.Token, nil), 404)
	env.expect(env.do("GET", "/conversations/"+swipe.Match.ConversationID+"/messages", b.Token, nil), 404)
}

func TestConcurrentMutualLikesCreateExactlyOneMatch(t *testing.T) {
	env := newTestEnv(t, noLimits())
	for round := 0; round < 5; round++ {
		a := env.onboard("ca", alice)
		b := env.onboard("cb", bruno)
		var wg sync.WaitGroup
		results := make([]bool, 2)
		for i, pair := range [][2]member{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to member) {
				defer wg.Done()
				var out struct {
					Matched bool `json:"matched"`
				}
				r := env.do("POST", "/swipes", from.Token, map[string]string{"targetUserId": to.ID, "action": "like"})
				if r.Status != 200 {
					t.Errorf("swipe failed: %d %s", r.Status, r.Body)
					return
				}
				_ = json.Unmarshal(r.Body, &out)
				results[i] = out.Matched
			}(i, pair[0], pair[1])
		}
		wg.Wait()
		if results[0] == results[1] {
			t.Fatalf("round %d: exactly one of the two likes must report the match, got %v", round, results)
		}
		var n int
		_ = env.pool.QueryRow(t.Context(), `SELECT count(*) FROM matches WHERE user_a_id = LEAST($1::uuid,$2::uuid) AND user_b_id = GREATEST($1::uuid,$2::uuid)`, a.ID, b.ID).Scan(&n)
		if n != 1 {
			t.Fatalf("round %d: expected one match row, got %d", round, n)
		}
	}
}

func TestDeleteAccountErasesData(t *testing.T) {
	env := newTestEnv(t, noLimits())
	a := env.onboard("alice", alice)
	b := env.onboard("bruno", bruno)
	env.expect(env.do("POST", "/swipes", a.Token, map[string]string{"targetUserId": b.ID, "action": "like"}), 200)
	env.expect(env.do("POST", "/swipes", b.Token, map[string]string{"targetUserId": a.ID, "action": "like"}), 200)
	env.expect(env.do("POST", "/reports", b.Token, map[string]string{"userId": a.ID, "reason": "other"}), 201)

	var keys []string
	rows, _ := env.pool.Query(t.Context(), `SELECT storage_key FROM photos WHERE user_id = $1`, a.ID)
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()

	env.expect(env.do("DELETE", "/me", a.Token, map[string]string{"password": "wrong"}), 403)
	env.expect(env.do("DELETE", "/me", a.Token, map[string]string{"password": "Motdepasse1"}), 204)
	env.expect(env.do("GET", "/me", a.Token, nil), 401)
	env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": a.Email, "password": "Motdepasse1"}), 401)

	for _, table := range []string{"profiles", "photos", "preferences", "user_interests", "sessions", "notifications"} {
		var n int
		if err := env.pool.QueryRow(t.Context(), `SELECT count(*) FROM `+table+` WHERE user_id = $1`, a.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s still has %d rows for the deleted user", table, n)
		}
	}
	var swipes, matches, reports int
	_ = env.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM swipes WHERE from_user_id = $1 OR to_user_id = $1), (SELECT count(*) FROM matches), (SELECT count(*) FROM reports WHERE reported_user_id IS NULL)`, a.ID).Scan(&swipes, &matches, &reports)
	if swipes != 0 || matches != 0 || reports != 1 {
		t.Fatalf("unexpected leftovers swipes=%d matches=%d anonymized reports=%d", swipes, matches, reports)
	}
	for _, k := range keys {
		if _, _, err := env.store.Open(t.Context(), k); err == nil {
			t.Fatalf("photo file %s should be deleted", k)
		}
	}
	var conv struct {
		Conversations []any `json:"conversations"`
	}
	env.expect(env.do("GET", "/conversations", b.Token, nil), 200).decode(t, &conv)
	if len(conv.Conversations) != 0 {
		t.Fatalf("conversation with a deleted member must disappear")
	}
}

func TestAuthRateLimit(t *testing.T) {
	limits := noLimits()
	limits.Auth = middleware.RateLimit{Requests: 3, Window: time.Minute}
	env := newTestEnv(t, limits)
	for i := 0; i < 3; i++ {
		env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "x@lueur.test", "password": "Wrongpass1"}), 401)
	}
	r := env.expect(env.do("POST", "/auth/login", "", map[string]string{"email": "x@lueur.test", "password": "Wrongpass1"}), http.StatusTooManyRequests)
	if !strings.Contains(string(r.Body), "rate_limited") {
		t.Fatalf("unexpected body %s", r.Body)
	}
}

func TestRealtimeRejectsBadTickets(t *testing.T) {
	env := newTestEnv(t, noLimits())
	url := "ws" + strings.TrimPrefix(env.server.URL, "http") + "/realtime/ws?ticket=forged"
	_, res, err := websocket.DefaultDialer.Dial(url, nil)
	if err == nil || res == nil || res.StatusCode != 401 {
		t.Fatalf("forged ticket must be refused, got err=%v res=%v", err, res)
	}
	env.expect(env.do("POST", "/realtime/ticket", "", nil), 401)
}

func connectRealtime(t *testing.T, env *testEnv, m member) <-chan []byte {
	t.Helper()
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	env.expect(env.do("POST", "/realtime/ticket", m.Token, nil), 200).decode(t, &ticket)
	url := "ws" + strings.TrimPrefix(env.server.URL, "http") + "/realtime/ws?ticket=" + ticket.Ticket
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial realtime: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	// A ticket is single use.
	if _, _, err := websocket.DefaultDialer.Dial(url, nil); err == nil {
		t.Fatalf("ticket reuse must fail")
	}
	out := make(chan []byte, 32)
	go func() {
		defer close(out)
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			out <- msg
		}
	}()
	waitEvent(t, out, "ready")
	return out
}

func waitEvent(t *testing.T, events <-chan []byte, eventType string) []byte {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case msg, ok := <-events:
			if !ok {
				t.Fatalf("realtime connection closed while waiting for %s", eventType)
			}
			var ev struct {
				Type string `json:"type"`
			}
			_ = json.Unmarshal(msg, &ev)
			if ev.Type == eventType {
				return msg
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s", eventType)
		}
	}
}
