package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testJWTSecret = "integration-0123456789abcdef0123456789"

// captureMailer records sent emails so the password reset flow can be tested.
type captureMailer struct {
	mu   sync.Mutex
	last map[string]string
}

func (m *captureMailer) Send(_ context.Context, to, _, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.last == nil {
		m.last = map[string]string{}
	}
	m.last[to] = body
	return nil
}

func (m *captureMailer) code(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	body := m.last[to]
	idx := strings.Index(body, ": ")
	if idx < 0 {
		return ""
	}
	return strings.Fields(body[idx+2:])[0]
}

type testEnv struct {
	t      *testing.T
	server *httptest.Server
	pool   *pgxpool.Pool
	mailer *captureMailer
	store  *storage.LocalStore
	emails []string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("integration tests need DATABASE_URL_TEST")
	}
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	store, err := storage.NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	relaxed := func(name string) *middleware.RateLimiter { return middleware.NewRateLimiter(name, 100000, time.Minute) }
	m := &captureMailer{}
	router, err := setupRouter(Deps{
		Pool:      pool,
		JWTSecret: []byte(testJWTSecret),
		Store:     store,
		Mailer:    m,
		Hub:       realtime.NewHub(),
		Limits: RateLimits{
			Credentials: relaxed("c"), Recovery: relaxed("r"), Uploads: relaxed("u"),
			Swipes: relaxed("s"), Messages: relaxed("m"), Reports: relaxed("rp"), Realtime: relaxed("rt"), Location: relaxed("l"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{t: t, server: httptest.NewServer(router), pool: pool, mailer: m, store: store}
	t.Cleanup(func() {
		env.server.Close()
		if len(env.emails) > 0 {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, env.emails)
		}
		pool.Close()
	})
	return env
}

type apiUser struct {
	ID           string
	Email        string
	Password     string
	AccessToken  string
	RefreshToken string
}

func (e *testEnv) do(method, path, token string, body any) (int, []byte) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, e.server.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

func (e *testEnv) mustJSON(method, path, token string, body any, wantStatus int, out any) {
	e.t.Helper()
	status, raw := e.do(method, path, token, body)
	if status != wantStatus {
		e.t.Fatalf("%s %s: status %d, want %d, body %s", method, path, status, wantStatus, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			e.t.Fatalf("%s %s: decode %s: %v", method, path, raw, err)
		}
	}
}

func (e *testEnv) register(prefix string) *apiUser {
	e.t.Helper()
	email := fmt.Sprintf("%s.%d@integration.test", prefix, time.Now().UnixNano())
	e.emails = append(e.emails, email)
	var resp struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		User         struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	e.mustJSON("POST", "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(email), "password": "Password123"}, http.StatusCreated, &resp)
	return &apiUser{ID: resp.User.ID, Email: email, Password: "Password123", AccessToken: resp.AccessToken, RefreshToken: resp.RefreshToken}
}

func (e *testEnv) onboard(u *apiUser, name, gender string, interestedIn []string, lat, lng float64) {
	e.t.Helper()
	e.mustJSON("PUT", "/profile", u.AccessToken, map[string]any{
		"firstName": name, "birthdate": "1994-05-10", "gender": gender,
		"bio": "Bio de " + name, "interests": []string{"travel", "music"},
	}, http.StatusOK, nil)
	e.mustJSON("PUT", "/profile/preferences", u.AccessToken, map[string]any{
		"interestedIn": interestedIn, "ageMin": 18, "ageMax": 60, "maxDistanceKm": 50,
		"isDiscoverable": true, "showDistance": true,
	}, http.StatusOK, nil)
	e.mustJSON("PUT", "/profile/location", u.AccessToken, map[string]any{"latitude": lat, "longitude": lng}, http.StatusOK, nil)
	e.uploadPhoto(u, http.StatusCreated)
}

func testJPEG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	return buf.Bytes()
}

func (e *testEnv) uploadRaw(u *apiUser, method, path string, data []byte) (int, []byte) {
	e.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("photo", "photo.jpg")
	_, _ = part.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest(method, e.server.URL+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+u.AccessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

type photoList struct {
	Photos []struct {
		ID       string `json:"id"`
		URL      string `json:"url"`
		Position int    `json:"position"`
	} `json:"photos"`
}

func (e *testEnv) uploadPhoto(u *apiUser, want int) photoList {
	e.t.Helper()
	status, raw := e.uploadRaw(u, "POST", "/photos", testJPEG(400, 500))
	if status != want {
		e.t.Fatalf("upload: status %d want %d: %s", status, want, raw)
	}
	var out photoList
	_ = json.Unmarshal(raw, &out)
	return out
}

type publicProfile struct {
	UserID     string `json:"userId"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	Photos     []struct {
		URL string `json:"url"`
	} `json:"photos"`
}

func (e *testEnv) discover(u *apiUser) []publicProfile {
	e.t.Helper()
	var resp struct {
		Profiles []publicProfile `json:"profiles"`
	}
	e.mustJSON("GET", "/discovery?limit=30", u.AccessToken, nil, http.StatusOK, &resp)
	return resp.Profiles
}

func containsProfile(list []publicProfile, id string) bool {
	for _, p := range list {
		if p.UserID == id {
			return true
		}
	}
	return false
}

func TestHealth(t *testing.T) {
	env := newTestEnv(t)
	env.mustJSON("GET", "/health", "", nil, http.StatusOK, nil)
}

func TestAuthFlow(t *testing.T) {
	env := newTestEnv(t)
	u := env.register("auth")

	env.mustJSON("POST", "/auth/register", "", map[string]string{"email": u.Email, "password": "Password123"}, http.StatusConflict, nil)
	env.mustJSON("POST", "/auth/register", "", map[string]string{"email": "not-an-email", "password": "Password123"}, http.StatusBadRequest, nil)
	env.mustJSON("POST", "/auth/register", "", map[string]string{"email": "weak@integration.test", "password": "short"}, http.StatusBadRequest, nil)
	env.mustJSON("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "WrongPassword1"}, http.StatusUnauthorized, nil)
	env.mustJSON("POST", "/auth/login", "", map[string]string{"email": "nobody@integration.test", "password": "Password123"}, http.StatusUnauthorized, nil)

	var me struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	env.mustJSON("GET", "/me", u.AccessToken, nil, http.StatusOK, &me)
	if me.ID != u.ID || me.Email != u.Email {
		t.Fatalf("unexpected /me %+v", me)
	}
	env.mustJSON("GET", "/me", "", nil, http.StatusUnauthorized, nil)
	env.mustJSON("GET", "/me", "garbage.token.value", nil, http.StatusUnauthorized, nil)

	// Refresh rotates the token; the old one is single-use.
	var refreshed struct {
		RefreshToken string `json:"refreshToken"`
	}
	env.mustJSON("POST", "/auth/refresh", "", map[string]string{"refreshToken": u.RefreshToken}, http.StatusOK, &refreshed)
	env.mustJSON("POST", "/auth/refresh", "", map[string]string{"refreshToken": u.RefreshToken}, http.StatusUnauthorized, nil)
	env.mustJSON("POST", "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}, http.StatusNoContent, nil)
	env.mustJSON("POST", "/auth/refresh", "", map[string]string{"refreshToken": refreshed.RefreshToken}, http.StatusUnauthorized, nil)
	// Access tokens of a revoked session stop working immediately.
	env.mustJSON("GET", "/me", u.AccessToken, nil, http.StatusUnauthorized, nil)

	// Password reset: unknown emails get the same answer.
	env.mustJSON("POST", "/auth/password/forgot", "", map[string]string{"email": "ghost@integration.test"}, http.StatusAccepted, nil)
	env.mustJSON("POST", "/auth/password/forgot", "", map[string]string{"email": u.Email}, http.StatusAccepted, nil)
	code := env.mailer.code(u.Email)
	if code == "" {
		t.Fatal("expected a reset code to be emailed")
	}
	env.mustJSON("POST", "/auth/password/reset", "", map[string]string{"code": "AAAAA-AAAAA", "password": "NewPassword456"}, http.StatusBadRequest, nil)
	env.mustJSON("POST", "/auth/password/reset", "", map[string]string{"code": strings.ToLower(code), "password": "NewPassword456"}, http.StatusNoContent, nil)
	env.mustJSON("POST", "/auth/password/reset", "", map[string]string{"code": code, "password": "OtherPassword789"}, http.StatusBadRequest, nil)
	env.mustJSON("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "Password123"}, http.StatusUnauthorized, nil)
	env.mustJSON("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "NewPassword456"}, http.StatusOK, nil)
}

func TestProfileAndPhotos(t *testing.T) {
	env := newTestEnv(t)
	u := env.register("profile")

	var own struct {
		Profile    *struct{ FirstName string } `json:"profile"`
		Completion struct {
			IsComplete bool `json:"isComplete"`
			PhotoCount int  `json:"photoCount"`
		} `json:"completion"`
	}
	env.mustJSON("GET", "/profile", u.AccessToken, nil, http.StatusOK, &own)
	if own.Profile != nil || own.Completion.IsComplete {
		t.Fatal("new account should have no profile")
	}

	env.mustJSON("PUT", "/profile", u.AccessToken, map[string]any{"firstName": "Kid", "birthdate": time.Now().AddDate(-17, 0, 0).Format("2006-01-02"), "gender": "man"}, http.StatusBadRequest, nil)
	env.mustJSON("PUT", "/profile", u.AccessToken, map[string]any{"firstName": "Léo", "birthdate": "1990-01-01", "gender": "man", "interests": []string{"not-a-topic"}}, http.StatusBadRequest, nil)
	env.mustJSON("PUT", "/profile/preferences", u.AccessToken, map[string]any{"interestedIn": []string{"woman"}, "ageMin": 18, "ageMax": 40, "maxDistanceKm": 20, "isDiscoverable": true, "showDistance": true}, http.StatusBadRequest, nil)

	env.onboard(u, "Léo", "man", []string{"woman"}, 48.85661, 2.35222)
	env.mustJSON("GET", "/profile", u.AccessToken, nil, http.StatusOK, &own)
	if !own.Completion.IsComplete || own.Completion.PhotoCount != 1 {
		t.Fatalf("profile should be complete: %+v", own.Completion)
	}

	// The stored location is snapped to the grid, never the exact value.
	var lat, lng float64
	if err := env.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, u.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("location should be snapped, got %v,%v", lat, lng)
	}

	// Upload validation.
	if status, _ := env.uploadRaw(u, "POST", "/photos", []byte("<svg onload=alert(1)>")); status != http.StatusUnsupportedMediaType {
		t.Fatalf("svg upload should be rejected, got %d", status)
	}
	for i := 0; i < 5; i++ {
		env.uploadPhoto(u, http.StatusCreated)
	}
	env.uploadPhoto(u, http.StatusConflict)

	var photos photoList
	env.mustJSON("GET", "/photos", u.AccessToken, nil, http.StatusOK, &photos)
	if len(photos.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(photos.Photos))
	}

	// Reorder: last photo becomes primary.
	ids := make([]string, len(photos.Photos))
	for i, p := range photos.Photos {
		ids[len(ids)-1-i] = p.ID
	}
	env.mustJSON("PUT", "/photos/order", u.AccessToken, map[string]any{"photoIds": ids}, http.StatusOK, &photos)
	if photos.Photos[0].ID != ids[0] {
		t.Fatal("reorder not applied")
	}
	env.mustJSON("PUT", "/photos/order", u.AccessToken, map[string]any{"photoIds": ids[:3]}, http.StatusBadRequest, nil)

	// Delete compacts positions.
	env.mustJSON("DELETE", "/photos/"+ids[1], u.AccessToken, nil, http.StatusOK, &photos)
	for i, p := range photos.Photos {
		if p.Position != i {
			t.Fatalf("positions should be compact after delete: %+v", photos.Photos)
		}
	}

	// Replace keeps the position and changes the served file.
	status, raw := env.uploadRaw(u, "PUT", "/photos/"+ids[0], testJPEG(600, 600))
	if status != http.StatusOK {
		t.Fatalf("replace: %d %s", status, raw)
	}

	// Signed media URL works; tampered or unsigned ones do not.
	_ = json.Unmarshal(raw, &photos)
	resp, err := http.Get(env.server.URL + photos.Photos[0].URL)
	if err != nil || resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("signed photo should be served: %v %v", err, resp)
	}
	resp.Body.Close()
	for _, bad := range []string{
		"/media/photos/" + photos.Photos[0].ID,
		strings.Replace(photos.Photos[0].URL, "sig=", "sig=x", 1),
	} {
		resp, _ := http.Get(env.server.URL + bad)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s should be rejected, got %d", bad, resp.StatusCode)
		}
		resp.Body.Close()
	}

	// Another user cannot modify these photos.
	other := env.register("intruder")
	env.mustJSON("DELETE", "/photos/"+ids[0], other.AccessToken, nil, http.StatusNotFound, nil)
}

func TestDiscoveryMatchChatAndSafety(t *testing.T) {
	env := newTestEnv(t)
	alice := env.register("alice")
	bob := env.register("bob")
	carol := env.register("carol")
	farAway := env.register("faraway")
	env.onboard(alice, "Alice", "woman", []string{"man"}, 48.8566, 2.3522)
	env.onboard(bob, "Bob", "man", []string{"woman"}, 48.8600, 2.3400)
	env.onboard(carol, "Carol", "woman", []string{"woman"}, 48.8570, 2.3500)
	env.onboard(farAway, "Fabien", "man", []string{"woman"}, 43.2965, 5.3698) // Marseille

	// Incomplete profiles cannot discover.
	newbie := env.register("newbie")
	env.mustJSON("GET", "/discovery", newbie.AccessToken, nil, http.StatusForbidden, nil)

	aliceSees := env.discover(alice)
	if !containsProfile(aliceSees, bob.ID) {
		t.Fatal("alice should discover bob")
	}
	if containsProfile(aliceSees, carol.ID) {
		t.Fatal("orientation must be mutual: carol only wants women and alice wants men")
	}
	if containsProfile(aliceSees, farAway.ID) {
		t.Fatal("profiles beyond the distance preference must be excluded")
	}
	for _, p := range aliceSees {
		if p.UserID == bob.ID {
			if p.DistanceKm == nil || *p.DistanceKm < 1 || *p.DistanceKm > 3 {
				t.Fatalf("expected an approximate distance for bob, got %v", p.DistanceKm)
			}
			if len(p.Photos) == 0 || p.Age < 18 {
				t.Fatalf("incomplete public profile %+v", p)
			}
		}
	}
	raw, _ := json.Marshal(aliceSees)
	for _, leak := range []string{"latitude", "longitude", "birthdate", "email", "likedMe"} {
		if strings.Contains(string(raw), leak) {
			t.Fatalf("discovery payload leaks %q", leak)
		}
	}

	// Liking someone who is not eligible fails; self-like fails.
	env.mustJSON("POST", "/discovery/"+carol.ID+"/like", alice.AccessToken, nil, http.StatusNotFound, nil)
	env.mustJSON("POST", "/discovery/"+alice.ID+"/like", alice.AccessToken, nil, http.StatusBadRequest, nil)

	// One-sided like: no match; the like cannot be repeated.
	var swipe struct {
		Matched bool `json:"matched"`
		Match   *struct {
			MatchID        string `json:"matchId"`
			ConversationID string `json:"conversationId"`
		} `json:"match"`
	}
	env.mustJSON("POST", "/discovery/"+bob.ID+"/like", alice.AccessToken, nil, http.StatusOK, &swipe)
	if swipe.Matched {
		t.Fatal("one-sided like must not match")
	}
	env.mustJSON("POST", "/discovery/"+bob.ID+"/like", alice.AccessToken, nil, http.StatusConflict, nil)
	env.mustJSON("POST", "/discovery/"+bob.ID+"/pass", alice.AccessToken, nil, http.StatusConflict, nil)
	if containsProfile(env.discover(alice), bob.ID) {
		t.Fatal("already-answered profiles must not be shown again")
	}

	// Bob opens a realtime connection before liking back.
	bobEvents := env.connectRealtime(bob)

	env.mustJSON("POST", "/discovery/"+alice.ID+"/like", bob.AccessToken, nil, http.StatusOK, &swipe)
	if !swipe.Matched || swipe.Match == nil || swipe.Match.ConversationID == "" {
		t.Fatalf("mutual like should match: %+v", swipe)
	}
	matchID, convID := swipe.Match.MatchID, swipe.Match.ConversationID
	bobEvents.expect(t, realtime.EventMatchCreated)

	var matchCount int
	_ = env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid,$2::uuid) AND user_b_id = GREATEST($1::uuid,$2::uuid)`, alice.ID, bob.ID).Scan(&matchCount)
	if matchCount != 1 {
		t.Fatalf("expected exactly one match, got %d", matchCount)
	}

	// Both see the conversation; outsiders cannot read or write it.
	var convs struct {
		Conversations []struct {
			ID    string `json:"id"`
			Other struct {
				UserID string `json:"userId"`
			} `json:"other"`
			UnreadCount int `json:"unreadCount"`
		} `json:"conversations"`
	}
	env.mustJSON("GET", "/conversations", alice.AccessToken, nil, http.StatusOK, &convs)
	if len(convs.Conversations) != 1 || convs.Conversations[0].Other.UserID != bob.ID {
		t.Fatalf("alice should have one conversation with bob: %+v", convs)
	}
	env.mustJSON("GET", "/conversations/"+convID+"/messages", carol.AccessToken, nil, http.StatusNotFound, nil)
	env.mustJSON("POST", "/conversations/"+convID+"/messages", carol.AccessToken, map[string]string{"body": "intrusion"}, http.StatusNotFound, nil)
	env.mustJSON("POST", "/conversations/"+convID+"/read", carol.AccessToken, nil, http.StatusNotFound, nil)
	env.mustJSON("DELETE", "/matches/"+matchID, carol.AccessToken, nil, http.StatusNotFound, nil)
	env.mustJSON("GET", "/profiles/"+bob.ID, carol.AccessToken, nil, http.StatusOK, nil) // bob is discoverable

	// Messaging with realtime delivery and unread counters.
	env.mustJSON("POST", "/conversations/"+convID+"/messages", alice.AccessToken, map[string]string{"body": "   "}, http.StatusBadRequest, nil)
	var sent struct {
		ID   string `json:"id"`
		Body string `json:"body"`
	}
	env.mustJSON("POST", "/conversations/"+convID+"/messages", alice.AccessToken, map[string]string{"body": "  Salut Bob !  "}, http.StatusCreated, &sent)
	if sent.Body != "Salut Bob !" {
		t.Fatalf("message should be trimmed: %q", sent.Body)
	}
	bobEvents.expect(t, realtime.EventMessageCreated)

	env.mustJSON("GET", "/conversations", bob.AccessToken, nil, http.StatusOK, &convs)
	if convs.Conversations[0].UnreadCount != 1 {
		t.Fatalf("bob should have 1 unread message, got %d", convs.Conversations[0].UnreadCount)
	}
	var notifs struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	env.mustJSON("GET", "/notifications", bob.AccessToken, nil, http.StatusOK, &notifs)
	if notifs.UnreadCount != 2 {
		t.Fatalf("bob should have a match and a message notification, got %+v", notifs)
	}
	// A second message refreshes the same notification instead of adding one.
	env.mustJSON("POST", "/conversations/"+convID+"/messages", alice.AccessToken, map[string]string{"body": "Tu es là ?"}, http.StatusCreated, nil)
	env.mustJSON("GET", "/notifications", bob.AccessToken, nil, http.StatusOK, &notifs)
	if notifs.UnreadCount != 2 {
		t.Fatalf("message notifications should be coalesced, got %d unread", notifs.UnreadCount)
	}

	env.mustJSON("POST", "/conversations/"+convID+"/read", bob.AccessToken, nil, http.StatusNoContent, nil)
	env.mustJSON("GET", "/conversations", bob.AccessToken, nil, http.StatusOK, &convs)
	if convs.Conversations[0].UnreadCount != 0 {
		t.Fatal("reading the conversation should clear unread count")
	}
	var msgs struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	env.mustJSON("GET", "/conversations/"+convID+"/messages", alice.AccessToken, nil, http.StatusOK, &msgs)
	if len(msgs.Messages) != 2 || msgs.Messages[0].Body != "Salut Bob !" || msgs.OtherLastReadAt == nil {
		t.Fatalf("alice should see both messages in order and bob's read receipt: %+v", msgs)
	}
	env.mustJSON("POST", "/notifications/read-all", bob.AccessToken, nil, http.StatusNoContent, nil)
	env.mustJSON("GET", "/notifications", bob.AccessToken, nil, http.StatusOK, &notifs)
	if notifs.UnreadCount != 0 {
		t.Fatal("read-all should clear notifications")
	}

	// Local deletion hides the conversation for alice only.
	env.mustJSON("DELETE", "/conversations/"+convID, alice.AccessToken, nil, http.StatusNoContent, nil)
	env.mustJSON("GET", "/conversations", alice.AccessToken, nil, http.StatusOK, &convs)
	if len(convs.Conversations) != 0 {
		t.Fatal("hidden conversation should not be listed")
	}
	env.mustJSON("GET", "/conversations", bob.AccessToken, nil, http.StatusOK, &convs)
	if len(convs.Conversations) != 1 {
		t.Fatal("hiding is local to alice")
	}
	env.mustJSON("POST", "/conversations/"+convID+"/messages", bob.AccessToken, map[string]string{"body": "Oui !"}, http.StatusCreated, nil)
	env.mustJSON("GET", "/conversations/"+convID+"/messages", alice.AccessToken, nil, http.StatusOK, &msgs)
	if len(msgs.Messages) != 1 || msgs.Messages[0].Body != "Oui !" {
		t.Fatalf("after hiding, alice should only see new messages: %+v", msgs.Messages)
	}

	// Report + block: the match, conversation and visibility disappear.
	env.mustJSON("POST", "/reports", alice.AccessToken, map[string]string{"userId": bob.ID, "reason": "nope"}, http.StatusBadRequest, nil)
	env.mustJSON("POST", "/reports", alice.AccessToken, map[string]string{"userId": bob.ID, "reason": "harassment", "details": "messages insistants"}, http.StatusCreated, nil)
	bobEvents.expect(t, realtime.EventMatchRemoved)
	env.mustJSON("GET", "/conversations/"+convID+"/messages", bob.AccessToken, nil, http.StatusNotFound, nil)
	env.mustJSON("GET", "/profiles/"+alice.ID, bob.AccessToken, nil, http.StatusNotFound, nil)
	env.mustJSON("GET", "/profiles/"+bob.ID, alice.AccessToken, nil, http.StatusNotFound, nil)
	var blocks struct {
		Blocks []struct {
			UserID string `json:"userId"`
		} `json:"blocks"`
	}
	env.mustJSON("GET", "/blocks", alice.AccessToken, nil, http.StatusOK, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != bob.ID {
		t.Fatalf("report should block: %+v", blocks)
	}
	var reports int
	_ = env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2`, alice.ID, bob.ID).Scan(&reports)
	if reports != 1 {
		t.Fatalf("expected one stored report, got %d", reports)
	}
	var evidence int
	_ = env.pool.QueryRow(context.Background(), `SELECT jsonb_array_length(evidence) FROM reports WHERE reporter_id = $1 AND reported_id = $2`, alice.ID, bob.ID).Scan(&evidence)
	if evidence < 3 {
		t.Fatalf("report should keep the conversation as evidence, got %d messages", evidence)
	}
	env.mustJSON("DELETE", "/blocks/"+bob.ID, alice.AccessToken, nil, http.StatusNoContent, nil)

	// Account deletion removes data and photos.
	var keys []string
	rows, _ := env.pool.Query(context.Background(), `SELECT storage_key FROM photos WHERE user_id = $1`, bob.ID)
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()
	env.mustJSON("DELETE", "/me", bob.AccessToken, map[string]string{"password": "WrongPassword1"}, http.StatusForbidden, nil)
	env.mustJSON("DELETE", "/me", bob.AccessToken, map[string]string{"password": bob.Password}, http.StatusNoContent, nil)
	env.mustJSON("POST", "/auth/login", "", map[string]string{"email": bob.Email, "password": bob.Password}, http.StatusUnauthorized, nil)
	for _, k := range keys {
		if _, err := env.store.Path(k); err != storage.ErrNotFound {
			t.Fatalf("photo %s should be deleted from disk", k)
		}
	}
	var leftovers int
	_ = env.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM profiles WHERE user_id = $1) + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM photos WHERE user_id = $1) + (SELECT COUNT(*) FROM messages WHERE sender_id = $1)`, bob.ID).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("account deletion left %d rows behind", leftovers)
	}
	reports = 0
	_ = env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id IS NULL`, alice.ID).Scan(&reports)
	if reports != 1 {
		t.Fatal("reports should be kept for moderation with the deleted member anonymised")
	}
}

func TestConcurrentMutualLikesCreateOneMatch(t *testing.T) {
	env := newTestEnv(t)
	for round := 0; round < 5; round++ {
		a := env.register("race-a")
		b := env.register("race-b")
		env.onboard(a, "Anna", "woman", []string{"man"}, 45.76, 4.83)
		env.onboard(b, "Bruno", "man", []string{"woman"}, 45.76, 4.84)

		var wg sync.WaitGroup
		results := make([]bool, 2)
		for i, pair := range [][2]*apiUser{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to *apiUser) {
				defer wg.Done()
				status, raw := env.do("POST", "/discovery/"+to.ID+"/like", from.AccessToken, nil)
				if status != http.StatusOK {
					t.Errorf("like failed: %d %s", status, raw)
					return
				}
				var resp struct {
					Matched bool `json:"matched"`
				}
				_ = json.Unmarshal(raw, &resp)
				results[i] = resp.Matched
			}(i, pair[0], pair[1])
		}
		wg.Wait()
		if results[0] == results[1] {
			t.Fatalf("exactly one of the two concurrent likes should report the match, got %v", results)
		}
		var n int
		_ = env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid,$2::uuid) AND user_b_id = GREATEST($1::uuid,$2::uuid)`, a.ID, b.ID).Scan(&n)
		if n != 1 {
			t.Fatalf("expected one match, got %d", n)
		}
	}
}

func TestRealtimeRejectsInvalidToken(t *testing.T) {
	env := newTestEnv(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, strings.Replace(env.server.URL, "http", "ws", 1)+"/realtime", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	_ = wsjson.Write(ctx, conn, map[string]string{"type": "auth", "token": "forged"})
	_, _, err = conn.Read(ctx)
	if websocket.CloseStatus(err) != 4401 {
		t.Fatalf("expected close 4401, got %v", err)
	}
}

type eventStream struct {
	events chan realtime.Event
}

func (e *testEnv) connectRealtime(u *apiUser) *eventStream {
	e.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	e.t.Cleanup(cancel)
	conn, _, err := websocket.Dial(ctx, strings.Replace(e.server.URL, "http", "ws", 1)+"/realtime", nil)
	if err != nil {
		e.t.Fatalf("dial realtime: %v", err)
	}
	if err := wsjson.Write(ctx, conn, map[string]string{"type": "auth", "token": u.AccessToken}); err != nil {
		e.t.Fatal(err)
	}
	var ready realtime.Event
	if err := wsjson.Read(ctx, conn, &ready); err != nil || ready.Type != "ready" {
		e.t.Fatalf("expected ready frame, got %+v %v", ready, err)
	}
	stream := &eventStream{events: make(chan realtime.Event, 32)}
	go func() {
		defer conn.CloseNow()
		for {
			var ev realtime.Event
			if err := wsjson.Read(ctx, conn, &ev); err != nil {
				return
			}
			stream.events <- ev
		}
	}()
	return stream
}

func (s *eventStream) expect(t *testing.T, eventType string) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case ev := <-s.events:
			if ev.Type == eventType {
				return
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %s", eventType)
		}
	}
}
