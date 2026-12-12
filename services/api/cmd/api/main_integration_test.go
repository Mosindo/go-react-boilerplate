package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const testSecret = "integration-0123456789abcdef-0123456789"

type testEnv struct {
	t         *testing.T
	server    *httptest.Server
	uploadDir string
}

func setupEnv(t *testing.T, l limits) *testEnv {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("integration tests need DATABASE_URL_TEST (a disposable PostgreSQL database)")
	}
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithCancel(context.Background())
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		cancel()
		t.Fatalf("connect: %v", err)
	}
	if err := db.RunMigrations(ctx, pool); err != nil {
		cancel()
		t.Fatalf("migrations: %v", err)
	}
	uploadDir := t.TempDir()
	store, err := storage.NewLocalStore(uploadDir)
	if err != nil {
		t.Fatal(err)
	}
	broker := realtime.NewBroker(pool)
	go broker.Run(ctx)

	router, err := setupRouter(deps{
		cfg:    config.Config{Env: "development", JWTSecret: testSecret, UploadDir: uploadDir},
		pool:   pool,
		store:  store,
		broker: broker,
		mailer: mailer.New(mailer.SMTPConfig{}),
		limits: l,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	t.Cleanup(func() {
		server.Close()
		cancel()
		pool.Close()
	})
	// Give the LISTEN connection a moment to subscribe.
	time.Sleep(100 * time.Millisecond)
	return &testEnv{t: t, server: server, uploadDir: uploadDir}
}

func generousLimits() limits {
	big := rateLimit{100000, 100000}
	return limits{auth: big, upload: big, swipe: big, message: big, report: big}
}

type response struct {
	status int
	body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (e *testEnv) do(method, path, token string, body any) response {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.server.URL+path, reader)
	if err != nil {
		e.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.send(req)
}

func (e *testEnv) send(req *http.Request) response {
	e.t.Helper()
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return response{status: res.StatusCode, body: raw}
}

func (e *testEnv) expect(r response, status int, context string) {
	e.t.Helper()
	if r.status != status {
		e.t.Fatalf("%s: expected %d, got %d: %s", context, status, r.status, r.body)
	}
}

func (e *testEnv) upload(method, path, token string, data []byte, filename string) response {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", filename)
	if err != nil {
		e.t.Fatal(err)
	}
	part.Write(data)
	w.Close()
	req, _ := http.NewRequest(method, e.server.URL+path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	return e.send(req)
}

func pngBytes(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 320; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type authResp struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID               string `json:"id"`
		ProfileCompleted bool   `json:"profileCompleted"`
	} `json:"user"`
}

type user struct {
	id, email, token, refresh string
}

var emailSeq int

func uniqueEmail(prefix string) string {
	emailSeq++
	return fmt.Sprintf("%s.%d.%d@lueur-tests.invalid", prefix, time.Now().UnixNano(), emailSeq)
}

func (e *testEnv) register(prefix string) user {
	e.t.Helper()
	email := uniqueEmail(prefix)
	r := e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": "Sunlight42"})
	e.expect(r, http.StatusCreated, "register "+prefix)
	var a authResp
	r.decode(e.t, &a)
	return user{id: a.User.ID, email: email, token: a.AccessToken, refresh: a.RefreshToken}
}

// onboard creates a complete profile with one photo and preferences.
func (e *testEnv) onboard(u user, name, gender, birthdate string, interestedIn []string, interestIDs []int, lat, lng float64) {
	e.t.Helper()
	e.expect(e.do(http.MethodPut, "/me/profile", u.token, map[string]any{
		"firstName": name, "birthdate": birthdate, "gender": gender, "bio": "Hello, I'm " + name, "city": "Paris", "interestIds": interestIDs,
	}), http.StatusOK, "profile "+name)
	e.expect(e.do(http.MethodPut, "/me/preferences", u.token, map[string]any{
		"interestedIn": interestedIn, "minAge": 18, "maxAge": 60, "maxDistanceKm": 50,
	}), http.StatusOK, "preferences "+name)
	e.expect(e.do(http.MethodPut, "/me/location", u.token, map[string]float64{"latitude": lat, "longitude": lng}), http.StatusOK, "location "+name)
	e.expect(e.upload(http.MethodPost, "/me/photos", u.token, pngBytes(e.t, color.RGBA{200, 100, 80, 255}), "me.png"), http.StatusCreated, "photo "+name)
}

type publicProfile struct {
	UserID            string  `json:"userId"`
	FirstName         string  `json:"firstName"`
	DistanceKm        *int    `json:"distanceKm"`
	SharedInterestIDs []int   `json:"sharedInterestIds"`
	Photos            []photo `json:"photos"`
}

type photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type message struct {
	ID           string `json:"id"`
	SenderUserID string `json:"senderUserId"`
	Body         string `json:"body"`
	Read         bool   `json:"read"`
}

type matchSummary struct {
	ID   string `json:"id"`
	User struct {
		UserID    string `json:"userId"`
		FirstName string `json:"firstName"`
		Photo     *photo `json:"photo"`
	} `json:"user"`
	LastMessage *message `json:"lastMessage"`
	UnreadCount int      `json:"unreadCount"`
}

func (e *testEnv) feed(u user) []publicProfile {
	e.t.Helper()
	r := e.do(http.MethodGet, "/discovery?limit=20", u.token, nil)
	e.expect(r, http.StatusOK, "discovery")
	var payload struct {
		Profiles []publicProfile `json:"profiles"`
	}
	r.decode(e.t, &payload)
	return payload.Profiles
}

func containsProfile(list []publicProfile, id string) bool {
	for _, p := range list {
		if p.UserID == id {
			return true
		}
	}
	return false
}

func (e *testEnv) matches(u user) []matchSummary {
	e.t.Helper()
	r := e.do(http.MethodGet, "/matches", u.token, nil)
	e.expect(r, http.StatusOK, "matches")
	var payload struct {
		Matches []matchSummary `json:"matches"`
	}
	r.decode(e.t, &payload)
	return payload.Matches
}

type wsEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func (e *testEnv) connectWS(u user) (*websocket.Conn, <-chan wsEvent) {
	e.t.Helper()
	r := e.do(http.MethodPost, "/realtime/ticket", u.token, nil)
	e.expect(r, http.StatusOK, "ticket")
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	r.decode(e.t, &ticket)
	wsURL := "ws" + strings.TrimPrefix(e.server.URL, "http") + "/realtime?ticket=" + ticket.Ticket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		e.t.Fatalf("dial websocket: %v", err)
	}
	events := make(chan wsEvent, 32)
	go func() {
		defer close(events)
		for {
			var ev wsEvent
			if err := conn.ReadJSON(&ev); err != nil {
				return
			}
			events <- ev
		}
	}()
	e.t.Cleanup(func() { conn.Close() })
	// A reused ticket must be refused.
	if _, res, err := websocket.DefaultDialer.Dial(wsURL, nil); err == nil || res.StatusCode != http.StatusUnauthorized {
		e.t.Fatalf("reused ticket should be rejected")
	}
	time.Sleep(50 * time.Millisecond)
	return conn, events
}

func waitEvent(t *testing.T, events <-chan wsEvent, eventType string) wsEvent {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				t.Fatalf("websocket closed while waiting for %s", eventType)
			}
			if ev.Type == eventType {
				return ev
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s", eventType)
		}
	}
}

func TestHealth(t *testing.T) {
	env := setupEnv(t, generousLimits())
	env.expect(env.do(http.MethodGet, "/health", "", nil), http.StatusOK, "health")
}

func TestAuthFlow(t *testing.T) {
	env := setupEnv(t, generousLimits())

	env.expect(env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "not-an-email", "password": "Sunlight42"}), http.StatusBadRequest, "invalid email")
	env.expect(env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": uniqueEmail("weak"), "password": "password"}), http.StatusBadRequest, "weak password")

	u := env.register("auth")
	env.expect(env.do(http.MethodPost, "/auth/register", "", map[string]string{"email": u.email, "password": "Sunlight42"}), http.StatusConflict, "duplicate email")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": u.email, "password": "wrong-password1"}), http.StatusUnauthorized, "wrong password")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": "nobody@lueur-tests.invalid", "password": "Sunlight42"}), http.StatusUnauthorized, "unknown email")

	r := env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": strings.ToUpper(u.email), "password": "Sunlight42"})
	env.expect(r, http.StatusOK, "login")
	var login authResp
	r.decode(t, &login)

	r = env.do(http.MethodGet, "/me", login.AccessToken, nil)
	env.expect(r, http.StatusOK, "me")
	var me struct {
		Email            string `json:"email"`
		ProfileCompleted bool   `json:"profileCompleted"`
	}
	r.decode(t, &me)
	if me.Email != u.email || me.ProfileCompleted {
		t.Fatalf("unexpected me payload %s", r.body)
	}
	env.expect(env.do(http.MethodGet, "/me", "", nil), http.StatusUnauthorized, "me without token")

	// Refresh rotates the token; the old one cannot be replayed.
	r = env.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken})
	env.expect(r, http.StatusOK, "refresh")
	var refreshed authResp
	r.decode(t, &refreshed)
	env.expect(env.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}), http.StatusUnauthorized, "refresh replay")

	// Logout revokes the session immediately, including its access token.
	env.expect(env.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}), http.StatusNoContent, "logout")
	env.expect(env.do(http.MethodGet, "/me", refreshed.AccessToken, nil), http.StatusUnauthorized, "me after logout")
	env.expect(env.do(http.MethodGet, "/me", u.token, nil), http.StatusOK, "other session still valid")

	// Password reset (development mode exposes the code because SMTP is not configured).
	r = env.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": u.email})
	env.expect(r, http.StatusAccepted, "forgot")
	var forgot struct {
		DevResetCode string `json:"devResetCode"`
	}
	r.decode(t, &forgot)
	if len(forgot.DevResetCode) != 8 {
		t.Fatalf("expected a dev reset code, got %s", r.body)
	}
	unknown := env.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": "nobody@lueur-tests.invalid"})
	env.expect(unknown, http.StatusAccepted, "forgot unknown email")
	if strings.Contains(string(unknown.body), "devResetCode") {
		t.Fatal("unknown emails must not receive a code")
	}
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": u.email, "code": "AAAAAAAA", "password": "Moonlight77"}), http.StatusBadRequest, "wrong code")
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": u.email, "code": strings.ToLower(forgot.DevResetCode), "password": "Moonlight77"}), http.StatusNoContent, "reset")
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": u.email, "code": forgot.DevResetCode, "password": "Moonlight78"}), http.StatusBadRequest, "code reuse")
	env.expect(env.do(http.MethodGet, "/me", u.token, nil), http.StatusUnauthorized, "sessions revoked after reset")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": u.email, "password": "Sunlight42"}), http.StatusUnauthorized, "old password")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": u.email, "password": "Moonlight77"}), http.StatusOK, "new password")
}

func TestAuthRateLimit(t *testing.T) {
	env := setupEnv(t, defaultLimits())
	limited := false
	for i := 0; i < 15; i++ {
		r := env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": "nobody@lueur-tests.invalid", "password": "Sunlight42"})
		if r.status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("expected brute-force login attempts to be rate limited")
	}
}

func TestDatingFlow(t *testing.T) {
	env := setupEnv(t, generousLimits())

	var interests struct {
		Interests []struct {
			ID   int    `json:"id"`
			Slug string `json:"slug"`
		} `json:"interests"`
	}
	alice := env.register("alice")
	r := env.do(http.MethodGet, "/interests", alice.token, nil)
	env.expect(r, http.StatusOK, "interests")
	r.decode(t, &interests)
	if len(interests.Interests) < 10 {
		t.Fatalf("expected the interest catalog, got %d", len(interests.Interests))
	}
	i1, i2, i3 := interests.Interests[0].ID, interests.Interests[1].ID, interests.Interests[2].ID

	// Before onboarding.
	env.expect(env.do(http.MethodGet, "/me/profile", alice.token, nil), http.StatusNotFound, "profile before onboarding")
	env.expect(env.do(http.MethodGet, "/discovery", alice.token, nil), http.StatusConflict, "discovery before onboarding")
	env.expect(env.do(http.MethodPut, "/me/preferences", alice.token, map[string]any{"interestedIn": []string{"man"}, "minAge": 18, "maxAge": 40, "maxDistanceKm": 10}), http.StatusConflict, "preferences before profile")
	underage := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	env.expect(env.do(http.MethodPut, "/me/profile", alice.token, map[string]any{"firstName": "Alice", "birthdate": underage, "gender": "woman"}), http.StatusBadRequest, "underage")
	env.expect(env.do(http.MethodPut, "/me/profile", alice.token, map[string]any{"firstName": "Alice", "birthdate": "1995-04-02", "gender": "robot"}), http.StatusBadRequest, "invalid gender")
	env.expect(env.do(http.MethodPut, "/me/profile", alice.token, map[string]any{"firstName": "Alice", "birthdate": "1995-04-02", "gender": "woman", "interestIds": []int{32000}}), http.StatusBadRequest, "unknown interest")

	bob := env.register("bob")
	carol := env.register("carol")
	env.onboard(alice, "Alice", "woman", "1995-04-02", []string{"man"}, []int{i1, i2}, 48.8566, 2.3522)
	env.onboard(bob, "Bob", "man", "1993-09-12", []string{"woman"}, []int{i1, i3}, 48.8766, 2.3622)
	env.onboard(carol, "Carol", "woman", "1990-01-20", []string{"man"}, []int{i2}, 48.85, 2.35)

	r = env.do(http.MethodGet, "/me/profile", alice.token, nil)
	env.expect(r, http.StatusOK, "my profile")
	var mine struct {
		Completed   bool    `json:"completed"`
		HasLocation bool    `json:"hasLocation"`
		Photos      []photo `json:"photos"`
		Latitude    *float64
	}
	r.decode(t, &mine)
	if !mine.Completed || !mine.HasLocation || len(mine.Photos) != 1 {
		t.Fatalf("unexpected profile %s", r.body)
	}
	if strings.Contains(string(r.body), "48.8") || strings.Contains(string(r.body), "latitude") {
		t.Fatalf("exact coordinates must never be returned: %s", r.body)
	}

	// Photos: validation, reorder, replace, delete, signed media URLs.
	env.expect(env.upload(http.MethodPost, "/me/photos", alice.token, []byte("<?php echo 'x'; ?>"), "evil.jpg"), http.StatusUnsupportedMediaType, "script upload")
	r = env.upload(http.MethodPost, "/me/photos", alice.token, pngBytes(t, color.RGBA{20, 120, 200, 255}), "second.png")
	env.expect(r, http.StatusCreated, "second photo")
	var second photo
	r.decode(t, &second)
	if second.Position != 1 {
		t.Fatalf("expected position 1, got %d", second.Position)
	}
	first := mine.Photos[0]
	r = env.do(http.MethodPut, "/me/photos/order", alice.token, map[string]any{"photoIds": []string{second.ID, first.ID}})
	env.expect(r, http.StatusOK, "reorder")
	env.expect(env.do(http.MethodPut, "/me/photos/order", alice.token, map[string]any{"photoIds": []string{second.ID}}), http.StatusBadRequest, "partial reorder")
	env.expect(env.do(http.MethodPut, "/me/photos/order", bob.token, map[string]any{"photoIds": []string{second.ID}}), http.StatusBadRequest, "reorder someone else's photo")
	env.expect(env.do(http.MethodDelete, "/me/photos/"+second.ID, bob.token, nil), http.StatusNotFound, "delete someone else's photo")
	r = env.upload(http.MethodPut, "/me/photos/"+first.ID, alice.token, pngBytes(t, color.RGBA{10, 200, 10, 255}), "replace.png")
	env.expect(r, http.StatusOK, "replace photo")
	var replaced photo
	r.decode(t, &replaced)
	if replaced.Position != 1 {
		t.Fatalf("replace must keep the position, got %d", replaced.Position)
	}
	res, err := http.Get(env.server.URL + replaced.URL)
	if err != nil || res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("signed media URL should serve the image: %v %v", err, res)
	}
	res.Body.Close()
	res, _ = http.Get(env.server.URL + replaced.URL[:len(replaced.URL)-3] + "abc")
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("tampered media URL should be rejected, got %d", res.StatusCode)
	}
	res.Body.Close()
	env.expect(env.do(http.MethodDelete, "/me/photos/"+second.ID, alice.token, nil), http.StatusNoContent, "delete photo")
	r = env.do(http.MethodGet, "/me/profile", alice.token, nil)
	r.decode(t, &mine)
	if len(mine.Photos) != 1 || mine.Photos[0].Position != 0 {
		t.Fatalf("remaining photo should be re-packed to position 0: %s", r.body)
	}

	// Discovery respects mutual preferences.
	aliceFeed := env.feed(alice)
	if !containsProfile(aliceFeed, bob.id) || containsProfile(aliceFeed, carol.id) || containsProfile(aliceFeed, alice.id) {
		t.Fatalf("alice feed should contain Bob only among test users: %+v", aliceFeed)
	}
	for _, p := range aliceFeed {
		if p.UserID == bob.id {
			if p.DistanceKm == nil || *p.DistanceKm < 1 || *p.DistanceKm > 5 {
				t.Fatalf("expected an approximate distance, got %v", p.DistanceKm)
			}
			if len(p.SharedInterestIDs) != 1 || p.SharedInterestIDs[0] != i1 {
				t.Fatalf("expected one shared interest, got %v", p.SharedInterestIDs)
			}
			if len(p.Photos) != 1 {
				t.Fatalf("expected photos in feed")
			}
		}
	}

	_, aliceEvents := env.connectWS(alice)
	_, bobEvents := env.connectWS(bob)

	// Like → like = match, no duplicates.
	r = env.do(http.MethodPost, "/discovery/swipes", alice.token, map[string]string{"targetUserId": bob.id, "action": "like"})
	env.expect(r, http.StatusOK, "alice likes bob")
	var swipe struct {
		Matched bool          `json:"matched"`
		Match   *matchSummary `json:"match"`
	}
	r.decode(t, &swipe)
	if swipe.Matched {
		t.Fatal("a one-sided like must not match")
	}
	env.expect(env.do(http.MethodPost, "/discovery/swipes", alice.token, map[string]string{"targetUserId": bob.id, "action": "like"}), http.StatusConflict, "repeated like")
	env.expect(env.do(http.MethodPost, "/discovery/swipes", alice.token, map[string]string{"targetUserId": alice.id, "action": "like"}), http.StatusNotFound, "self like")
	env.expect(env.do(http.MethodPost, "/discovery/swipes", alice.token, map[string]string{"targetUserId": carol.id, "action": "like"}), http.StatusNotFound, "like outside preferences")
	if containsProfile(env.feed(alice), bob.id) {
		t.Fatal("a swiped profile must not reappear")
	}

	bobFeed := env.feed(bob)
	if !containsProfile(bobFeed, alice.id) || !containsProfile(bobFeed, carol.id) {
		t.Fatalf("bob should see alice and carol: %+v", bobFeed)
	}
	env.expect(env.do(http.MethodPost, "/discovery/swipes", bob.token, map[string]string{"targetUserId": carol.id, "action": "pass"}), http.StatusOK, "bob passes carol")
	r = env.do(http.MethodPost, "/discovery/swipes", bob.token, map[string]string{"targetUserId": alice.id, "action": "like"})
	env.expect(r, http.StatusOK, "bob likes alice")
	r.decode(t, &swipe)
	if !swipe.Matched || swipe.Match == nil || swipe.Match.User.UserID != alice.id || swipe.Match.User.Photo == nil {
		t.Fatalf("expected a match with alice: %s", r.body)
	}
	matchID := swipe.Match.ID
	ev := waitEvent(t, aliceEvents, "match.created")
	var createdMatch matchSummary
	json.Unmarshal(ev.Data, &createdMatch)
	if createdMatch.ID != matchID || createdMatch.User.UserID != bob.id {
		t.Fatalf("alice should receive the match from her point of view: %s", ev.Data)
	}
	waitEvent(t, aliceEvents, "notification.created")

	if list := env.matches(alice); len(list) != 1 || list[0].ID != matchID {
		t.Fatalf("alice should have one match: %+v", list)
	}

	// Chat permissions: only members can read or write.
	env.expect(env.do(http.MethodGet, "/matches/"+matchID+"/messages", carol.token, nil), http.StatusNotFound, "outsider reads")
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", carol.token, map[string]string{"body": "hi"}), http.StatusNotFound, "outsider writes")
	env.expect(env.do(http.MethodGet, "/matches/"+matchID, carol.token, nil), http.StatusNotFound, "outsider gets match")
	env.expect(env.do(http.MethodDelete, "/matches/"+matchID, carol.token, nil), http.StatusNotFound, "outsider unmatches")
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": "   "}), http.StatusBadRequest, "empty message")

	r = env.do(http.MethodPost, "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": "Hi Alice! Coffee this week?"})
	env.expect(r, http.StatusCreated, "bob sends")
	var sent message
	r.decode(t, &sent)
	ev = waitEvent(t, aliceEvents, "message.created")
	var received message
	json.Unmarshal(ev.Data, &received)
	if received.ID != sent.ID || received.Body != "Hi Alice! Coffee this week?" {
		t.Fatalf("alice should receive the message in real time: %s", ev.Data)
	}
	waitEvent(t, bobEvents, "message.created") // sender's other devices stay in sync

	list := env.matches(alice)
	if list[0].UnreadCount != 1 || list[0].LastMessage == nil || list[0].LastMessage.ID != sent.ID {
		t.Fatalf("expected one unread message: %+v", list[0])
	}

	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/read", alice.token, nil), http.StatusNoContent, "mark read")
	waitEvent(t, bobEvents, "messages.read")
	r = env.do(http.MethodGet, "/matches/"+matchID+"/messages", bob.token, nil)
	env.expect(r, http.StatusOK, "bob lists messages")
	var msgs struct {
		Messages []message `json:"messages"`
		HasMore  bool      `json:"hasMore"`
	}
	r.decode(t, &msgs)
	if len(msgs.Messages) != 1 || !msgs.Messages[0].Read {
		t.Fatalf("bob should see his message as read: %s", r.body)
	}
	if env.matches(alice)[0].UnreadCount != 0 {
		t.Fatal("unread count should reset after reading")
	}

	// Notifications: a match and a message notification for alice.
	r = env.do(http.MethodGet, "/notifications", alice.token, nil)
	env.expect(r, http.StatusOK, "notifications")
	var notifs struct {
		Notifications []struct {
			ID     string `json:"id"`
			Type   string `json:"type"`
			IsRead bool   `json:"isRead"`
			Data   struct {
				MatchID string `json:"matchId"`
			} `json:"data"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	r.decode(t, &notifs)
	if len(notifs.Notifications) != 2 {
		t.Fatalf("expected 2 notifications: %s", r.body)
	}
	if notifs.UnreadCount != 0 { // opening the conversation acknowledges its notifications
		t.Fatalf("expected notifications of the opened conversation to be read, got %d: %s", notifs.UnreadCount, r.body)
	}
	env.expect(env.do(http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", bob.token, nil), http.StatusNotFound, "read someone else's notification")
	env.expect(env.do(http.MethodPost, "/notifications/read-all", alice.token, nil), http.StatusNoContent, "read all")

	// Pagination: keyset cursor over 35 more messages.
	for i := 0; i < 35; i++ {
		env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", alice.token, map[string]string{"body": fmt.Sprintf("message %02d", i)}), http.StatusCreated, "bulk send")
	}
	r = env.do(http.MethodGet, "/matches/"+matchID+"/messages?limit=30", bob.token, nil)
	r.decode(t, &msgs)
	if len(msgs.Messages) != 30 || !msgs.HasMore || msgs.Messages[29].Body != "message 34" {
		t.Fatalf("unexpected first page: %d hasMore=%v", len(msgs.Messages), msgs.HasMore)
	}
	r = env.do(http.MethodGet, "/matches/"+matchID+"/messages?limit=30&before="+msgs.Messages[0].ID, bob.token, nil)
	r.decode(t, &msgs)
	if len(msgs.Messages) != 6 || msgs.HasMore || msgs.Messages[0].ID != sent.ID {
		t.Fatalf("unexpected second page: %d hasMore=%v", len(msgs.Messages), msgs.HasMore)
	}

	// Local deletion hides the conversation until a new message arrives.
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/hide", alice.token, nil), http.StatusNoContent, "hide")
	if len(env.matches(alice)) != 0 {
		t.Fatal("hidden conversation should leave alice's list")
	}
	if len(env.matches(bob)) != 1 {
		t.Fatal("hiding is local: bob keeps the conversation")
	}
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": "Still there?"}), http.StatusCreated, "new message")
	if l := env.matches(alice); len(l) != 1 || l[0].UnreadCount != 1 {
		t.Fatalf("conversation should come back with one unread message: %+v", l)
	}
	r = env.do(http.MethodGet, "/matches/"+matchID+"/messages", alice.token, nil)
	r.decode(t, &msgs)
	if len(msgs.Messages) != 1 || msgs.Messages[0].Body != "Still there?" {
		t.Fatalf("history before hiding stays hidden for alice: %s", r.body)
	}

	// Privacy: hidden profiles disappear from discovery and public view, except for matches.
	env.expect(env.do(http.MethodGet, "/profiles/"+alice.id, carol.token, nil), http.StatusOK, "carol views alice")
	env.expect(env.do(http.MethodPut, "/me/privacy", alice.token, map[string]bool{"isVisible": false, "showDistance": false}), http.StatusOK, "hide profile")
	env.expect(env.do(http.MethodGet, "/profiles/"+alice.id, carol.token, nil), http.StatusNotFound, "hidden profile")
	r = env.do(http.MethodGet, "/profiles/"+alice.id, bob.token, nil)
	env.expect(r, http.StatusOK, "match still sees hidden profile")
	var view publicProfile
	r.decode(t, &view)
	if view.DistanceKm != nil {
		t.Fatal("distance must be hidden when showDistance is false")
	}
	env.expect(env.do(http.MethodPut, "/me/privacy", alice.token, map[string]bool{"isVisible": true, "showDistance": true}), http.StatusOK, "show profile")

	// Blocking removes the match and every access path.
	env.expect(env.do(http.MethodPost, "/blocks", alice.token, map[string]string{"userId": bob.id}), http.StatusNoContent, "block")
	waitEvent(t, bobEvents, "match.removed")
	env.expect(env.do(http.MethodPost, "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": "hello?"}), http.StatusNotFound, "message after block")
	env.expect(env.do(http.MethodGet, "/profiles/"+alice.id, bob.token, nil), http.StatusNotFound, "profile after block")
	env.expect(env.do(http.MethodGet, "/profiles/"+bob.id, alice.token, nil), http.StatusNotFound, "blocker cannot view either")
	r = env.do(http.MethodGet, "/blocks", alice.token, nil)
	env.expect(r, http.StatusOK, "list blocks")
	if !strings.Contains(string(r.body), bob.id) {
		t.Fatalf("block list should contain bob: %s", r.body)
	}
	env.expect(env.do(http.MethodDelete, "/blocks/"+bob.id, alice.token, nil), http.StatusNoContent, "unblock")
	env.expect(env.do(http.MethodDelete, "/blocks/"+bob.id, alice.token, nil), http.StatusNotFound, "unblock twice")
	if containsProfile(env.feed(bob), alice.id) {
		t.Fatal("unmatched/blocked profiles must not come back after unblocking (swipes are kept)")
	}

	// Reporting also blocks.
	dave := env.register("dave")
	env.onboard(dave, "Dave", "man", "1991-03-03", []string{"woman"}, nil, 48.86, 2.34)
	if !containsProfile(env.feed(carol), dave.id) {
		t.Fatal("carol should see dave before reporting")
	}
	env.expect(env.do(http.MethodPost, "/reports", carol.token, map[string]string{"userId": dave.id, "reason": "nonsense"}), http.StatusBadRequest, "invalid reason")
	env.expect(env.do(http.MethodPost, "/reports", carol.token, map[string]string{"userId": dave.id, "reason": "fake_profile", "details": "Stock photos"}), http.StatusCreated, "report")
	if containsProfile(env.feed(carol), dave.id) {
		t.Fatal("reported user must disappear from discovery")
	}

	// Unmatch.
	erin := env.register("erin")
	env.onboard(erin, "Erin", "woman", "1996-07-07", []string{"man"}, nil, 48.86, 2.35)
	env.expect(env.do(http.MethodPost, "/discovery/swipes", erin.token, map[string]string{"targetUserId": dave.id, "action": "like"}), http.StatusOK, "erin likes dave")
	r = env.do(http.MethodPost, "/discovery/swipes", dave.token, map[string]string{"targetUserId": erin.id, "action": "like"})
	r.decode(t, &swipe)
	if !swipe.Matched {
		t.Fatal("expected erin and dave to match")
	}
	env.expect(env.do(http.MethodDelete, "/matches/"+swipe.Match.ID, erin.token, nil), http.StatusNoContent, "unmatch")
	if len(env.matches(dave)) != 0 {
		t.Fatal("unmatch removes the conversation for both users")
	}

	// Account deletion removes data and files and revokes access immediately.
	photoFiles := countFiles(t, env.uploadDir)
	env.expect(env.do(http.MethodDelete, "/me", alice.token, map[string]string{"password": "nope-nope-1"}), http.StatusUnauthorized, "delete with wrong password")
	env.expect(env.do(http.MethodDelete, "/me", alice.token, map[string]string{"password": "Sunlight42"}), http.StatusNoContent, "delete account")
	env.expect(env.do(http.MethodGet, "/me", alice.token, nil), http.StatusUnauthorized, "token after deletion")
	env.expect(env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": alice.email, "password": "Sunlight42"}), http.StatusUnauthorized, "login after deletion")
	if after := countFiles(t, env.uploadDir); after != photoFiles-1 {
		t.Fatalf("expected alice's photo file to be deleted (%d -> %d)", photoFiles, after)
	}
	res, _ = http.Get(env.server.URL + replaced.URL)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted user's photo must be gone, got %d", res.StatusCode)
	}
	res.Body.Close()
	env.expect(env.do(http.MethodGet, "/profiles/"+alice.id, bob.token, nil), http.StatusNotFound, "deleted profile")
}

func TestConcurrentLikesCreateSingleMatch(t *testing.T) {
	env := setupEnv(t, generousLimits())
	for round := 0; round < 5; round++ {
		a := env.register("race-a")
		b := env.register("race-b")
		env.onboard(a, "Ana", "woman", "1994-01-01", []string{"man"}, nil, 45.76, 4.83)
		env.onboard(b, "Ben", "man", "1994-01-01", []string{"woman"}, nil, 45.76, 4.84)

		var wg sync.WaitGroup
		results := make([]bool, 2)
		for i, pair := range [][2]user{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to user) {
				defer wg.Done()
				r := env.do(http.MethodPost, "/discovery/swipes", from.token, map[string]string{"targetUserId": to.id, "action": "like"})
				var s struct {
					Matched bool `json:"matched"`
				}
				json.Unmarshal(r.body, &s)
				results[i] = s.Matched
			}(i, pair[0], pair[1])
		}
		wg.Wait()
		if results[0] == results[1] {
			t.Fatalf("round %d: exactly one of the concurrent likes must report the match, got %v", round, results)
		}
		if len(env.matches(a)) != 1 || len(env.matches(b)) != 1 {
			t.Fatalf("round %d: expected exactly one match", round)
		}
	}
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return nil
	})
	return n
}
