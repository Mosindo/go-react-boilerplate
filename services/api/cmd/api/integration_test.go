package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests exercise the whole HTTP API against a real PostgreSQL database.
// They need a dedicated, disposable database because they truncate it:
//
//	DATABASE_URL_TEST=postgres://postgres:postgres@localhost:5432/app_test?sslmode=disable go test ./...

const testSecret = "integration-k3J9xQ2mW7vR4tY8uP1sD6fG0hL5zC3b"

type captureMailer struct {
	mu   sync.Mutex
	sent map[string]string
}

func (m *captureMailer) Send(_ context.Context, to, _, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent[to] = body
	return nil
}

func (m *captureMailer) code(t *testing.T, to string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := regexp.MustCompile(`est : ([A-Z0-9]{8})`).FindStringSubmatch(m.sent[to])
	if match == nil {
		t.Fatalf("no recovery code sent to %s", to)
	}
	return match[1]
}

type testEnv struct {
	server  *httptest.Server
	mailer  *captureMailer
	pool    *pgxpool.Pool
	uploads string
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("set DATABASE_URL_TEST to a disposable database to run integration tests")
	}
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, reports CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	uploads := t.TempDir()
	storage, err := media.NewStorage(uploads)
	if err != nil {
		t.Fatal(err)
	}
	hub := realtime.NewHub()
	broker := realtime.NewPGBroker(pool, hub)
	go broker.Run(ctx)

	mailer := &captureMailer{sent: map[string]string{}}
	router, err := setupRouter(&app{
		cfg: config.Config{
			Env:            config.EnvTest,
			JWTSecret:      testSecret,
			MaxUploadBytes: 5 << 20,
		},
		pool:    pool,
		storage: storage,
		hub:     hub,
		broker:  broker,
		mailer:  mailer,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	time.Sleep(100 * time.Millisecond) // let the LISTEN connection start
	return &testEnv{server: server, mailer: mailer, pool: pool, uploads: uploads}
}

type resp struct {
	Status int
	Body   []byte
}

func (r resp) decode(t *testing.T, out any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, out); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
}

func (e *testEnv) do(t *testing.T, method, path, token string, body any) resp {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, e.server.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(res.Body)
	return resp{Status: res.StatusCode, Body: buf.Bytes()}
}

func (e *testEnv) expect(t *testing.T, want int, method, path, token string, body any) resp {
	t.Helper()
	r := e.do(t, method, path, token, body)
	if r.Status != want {
		t.Fatalf("%s %s: expected %d, got %d: %s", method, path, want, r.Status, r.Body)
	}
	return r
}

func pngBytes(t *testing.T, w, h int, tint uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.NRGBA{R: tint, G: uint8(x), B: uint8(y), A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func (e *testEnv) upload(t *testing.T, method, path, token string, data []byte) resp {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, _ := mw.CreateFormFile("photo", "photo.png")
	_, _ = part.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest(method, e.server.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := new(bytes.Buffer)
	_, _ = out.ReadFrom(res.Body)
	return resp{Status: res.StatusCode, Body: out.Bytes()}
}

type user struct {
	ID      string
	Email   string
	Token   string
	Refresh string
}

type authPayload struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID              string `json:"id"`
		ProfileComplete bool   `json:"profileComplete"`
	} `json:"user"`
}

func (e *testEnv) register(t *testing.T, name string) user {
	t.Helper()
	email := fmt.Sprintf("%s_%d@meetsme.test", name, time.Now().UnixNano())
	r := e.expect(t, http.StatusCreated, "POST", "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": "Password123"})
	var p authPayload
	r.decode(t, &p)
	return user{ID: p.User.ID, Email: email, Token: p.AccessToken, Refresh: p.RefreshToken}
}

func birthdateForAge(age int) string {
	return time.Now().AddDate(-age, 0, -10).Format("2006-01-02")
}

func (e *testEnv) createProfile(t *testing.T, u user, name, gender string, interestedIn []string, age int, lat, lon float64) {
	t.Helper()
	e.expect(t, http.StatusOK, "PUT", "/profile/me", u.Token, map[string]any{
		"firstName":        name,
		"birthdate":        birthdateForAge(age),
		"gender":           gender,
		"bio":              "Bonjour, je suis " + name,
		"relationshipGoal": "long_term",
		"interests":        []string{"hiking", "coffee", "cinema"},
		"interestedIn":     interestedIn,
	})
	e.expect(t, http.StatusOK, "PUT", "/profile/me/location", u.Token, map[string]any{"latitude": lat, "longitude": lon, "city": "Paris"})
}

type card struct {
	UserID          string   `json:"userId"`
	FirstName       string   `json:"firstName"`
	Age             int      `json:"age"`
	DistanceKm      *int     `json:"distanceKm"`
	SharedInterests []string `json:"sharedInterests"`
	Photos          []struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	} `json:"photos"`
}

func (e *testEnv) discover(t *testing.T, u user) []card {
	t.Helper()
	var feed struct {
		Profiles []card `json:"profiles"`
	}
	e.expect(t, http.StatusOK, "GET", "/discovery?limit=20", u.Token, nil).decode(t, &feed)
	return feed.Profiles
}

func containsCard(cards []card, userID string) bool {
	for _, c := range cards {
		if c.UserID == userID {
			return true
		}
	}
	return false
}

type swipeResult struct {
	Matched       bool `json:"matched"`
	AlreadySwiped bool `json:"alreadySwiped"`
	Match         *struct {
		ID      string `json:"id"`
		Partner struct {
			UserID string `json:"userId"`
		} `json:"partner"`
	} `json:"match"`
}

func TestDatingJourney(t *testing.T) {
	env := setupEnv(t)

	// --- Unauthenticated access is refused.
	env.expect(t, http.StatusUnauthorized, "GET", "/discovery", "", nil)
	env.expect(t, http.StatusUnauthorized, "GET", "/matches", "not-a-token", nil)

	// --- Accounts.
	alice := env.register(t, "alice")
	bob := env.register(t, "bob")
	carol := env.register(t, "carol")
	minor := env.register(t, "minor")
	env.expect(t, http.StatusConflict, "POST", "/auth/register", "", map[string]string{"email": alice.Email, "password": "Password123"})
	env.expect(t, http.StatusBadRequest, "POST", "/auth/register", "", map[string]string{"email": "weak@meetsme.test", "password": "password"})

	// --- Profiles: the 18+ rule is enforced server side.
	r := env.expect(t, http.StatusBadRequest, "PUT", "/profile/me", minor.Token, map[string]any{
		"firstName": "Minor", "birthdate": birthdateForAge(17), "gender": "man", "interestedIn": []string{"woman"},
	})
	if !strings.Contains(string(r.Body), "underage") {
		t.Fatalf("expected underage error, got %s", r.Body)
	}
	env.createProfile(t, alice, "Alice", "woman", []string{"man"}, 29, 48.856613, 2.352222)
	env.createProfile(t, bob, "Bob", "man", []string{"woman"}, 31, 48.87, 2.33)
	env.createProfile(t, carol, "Carol", "woman", []string{"man"}, 27, 48.85, 2.36)

	// Birthdate cannot be changed afterwards.
	env.expect(t, http.StatusBadRequest, "PUT", "/profile/me", alice.Token, map[string]any{
		"firstName": "Alice", "birthdate": birthdateForAge(22), "gender": "woman", "interestedIn": []string{"man"},
	})

	// --- Discovery requires at least one photo.
	env.expect(t, http.StatusConflict, "GET", "/discovery", alice.Token, nil)
	env.expect(t, http.StatusConflict, "POST", "/swipes", alice.Token, map[string]string{"targetUserId": bob.ID, "action": "like"})

	// --- Photos: validation, upload, reorder, last-photo protection.
	if res := env.upload(t, "POST", "/profile/me/photos", alice.Token, []byte("<?php echo 'pwned'; ?>")); res.Status != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 for non-image upload, got %d %s", res.Status, res.Body)
	}
	for i, u := range []user{alice, alice, bob, carol} {
		if res := env.upload(t, "POST", "/profile/me/photos", u.Token, pngBytes(t, 400, 500, uint8(40*i))); res.Status != http.StatusCreated {
			t.Fatalf("upload %d: %d %s", i, res.Status, res.Body)
		}
	}
	var own struct {
		Complete    bool `json:"complete"`
		HasLocation bool `json:"hasLocation"`
		Photos      []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"photos"`
	}
	r = env.expect(t, http.StatusOK, "GET", "/profile/me", alice.Token, nil)
	r.decode(t, &own)
	if !own.Complete || !own.HasLocation || len(own.Photos) != 2 {
		t.Fatalf("unexpected own profile %s", r.Body)
	}
	if strings.Contains(string(r.Body), "latitude") || strings.Contains(string(r.Body), "48.86") {
		t.Fatalf("own profile must not echo raw coordinates: %s", r.Body)
	}
	var reordered struct {
		Photos []struct {
			ID string `json:"id"`
		} `json:"photos"`
	}
	env.expect(t, http.StatusOK, "PUT", "/profile/me/photos/order", alice.Token, map[string][]string{"photoIds": {own.Photos[1].ID, own.Photos[0].ID}}).decode(t, &reordered)
	if reordered.Photos[0].ID != own.Photos[1].ID {
		t.Fatal("reorder did not change the main photo")
	}
	env.expect(t, http.StatusBadRequest, "PUT", "/profile/me/photos/order", alice.Token, map[string][]string{"photoIds": {own.Photos[0].ID}})

	var bobPhotos struct {
		Photos []struct {
			ID string `json:"id"`
		} `json:"photos"`
	}
	env.expect(t, http.StatusOK, "GET", "/profile/me/photos", bob.Token, nil).decode(t, &bobPhotos)
	env.expect(t, http.StatusConflict, "DELETE", "/profile/me/photos/"+bobPhotos.Photos[0].ID, bob.Token, nil)
	// Bob cannot touch Alice's photos.
	env.expect(t, http.StatusNotFound, "DELETE", "/profile/me/photos/"+own.Photos[0].ID, bob.Token, nil)
	if res := env.upload(t, "PUT", "/profile/me/photos/"+bobPhotos.Photos[0].ID, bob.Token, pngBytes(t, 300, 300, 200)); res.Status != http.StatusOK {
		t.Fatalf("replace photo: %d %s", res.Status, res.Body)
	}

	// --- Signed media URLs.
	photoURL := own.Photos[0].URL
	if res := env.do(t, "GET", photoURL, "", nil); res.Status != http.StatusOK || !bytes.HasPrefix(res.Body, []byte{0xFF, 0xD8}) {
		t.Fatalf("signed photo should be served as JPEG, got %d", res.Status)
	}
	env.expect(t, http.StatusNotFound, "GET", strings.Replace(photoURL, "sig=", "sig=x", 1), "", nil)

	// --- Discovery honours mutual preferences and never shows yourself.
	aliceFeed := env.discover(t, alice)
	if !containsCard(aliceFeed, bob.ID) || containsCard(aliceFeed, carol.ID) || containsCard(aliceFeed, alice.ID) {
		t.Fatalf("unexpected alice feed: %+v", aliceFeed)
	}
	for _, c := range aliceFeed {
		if c.UserID == bob.ID {
			if c.DistanceKm == nil || *c.DistanceKm < 1 || *c.DistanceKm > 10 {
				t.Fatalf("expected approximate distance for bob, got %v", c.DistanceKm)
			}
			if len(c.SharedInterests) != 3 || len(c.Photos) != 1 {
				t.Fatalf("unexpected bob card %+v", c)
			}
		}
	}

	// --- Likes and matching.
	var sr swipeResult
	env.expect(t, http.StatusCreated, "POST", "/swipes", alice.Token, map[string]string{"targetUserId": bob.ID, "action": "like"}).decode(t, &sr)
	if sr.Matched {
		t.Fatal("one-sided like must not match")
	}
	env.expect(t, http.StatusOK, "POST", "/swipes", alice.Token, map[string]string{"targetUserId": bob.ID, "action": "like"}).decode(t, &sr)
	if !sr.AlreadySwiped || sr.Matched {
		t.Fatalf("repeated like must be idempotent: %+v", sr)
	}
	env.expect(t, http.StatusBadRequest, "POST", "/swipes", alice.Token, map[string]string{"targetUserId": alice.ID, "action": "like"})
	env.expect(t, http.StatusBadRequest, "POST", "/swipes", alice.Token, map[string]string{"targetUserId": bob.ID, "action": "superlike"})
	if containsCard(env.discover(t, alice), bob.ID) {
		t.Fatal("already liked profile must not reappear")
	}

	bobFeed := env.discover(t, bob)
	if !containsCard(bobFeed, alice.ID) || !containsCard(bobFeed, carol.ID) {
		t.Fatalf("bob should discover alice and carol: %+v", bobFeed)
	}
	if bobFeed[0].UserID != alice.ID {
		t.Fatalf("people who already liked you should be ranked first, got %s", bobFeed[0].FirstName)
	}

	// Bob opens a realtime socket before matching.
	bobSocket := env.openSocket(t, bob)
	defer bobSocket.Close()

	env.expect(t, http.StatusCreated, "POST", "/swipes", bob.Token, map[string]string{"targetUserId": alice.ID, "action": "like"}).decode(t, &sr)
	if !sr.Matched || sr.Match == nil || sr.Match.Partner.UserID != alice.ID {
		t.Fatalf("mutual like must create a match: %+v", sr)
	}
	matchID := sr.Match.ID
	waitForEvent(t, bobSocket, "match.created")

	// Carol passes Bob; he never comes back.
	env.expect(t, http.StatusCreated, "POST", "/swipes", carol.Token, map[string]string{"targetUserId": bob.ID, "action": "pass"})
	if containsCard(env.discover(t, carol), bob.ID) {
		t.Fatal("passed profile must not reappear")
	}

	var count int
	if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected exactly one match, got %d (%v)", count, err)
	}

	// --- Chat with strict membership checks.
	env.expect(t, http.StatusCreated, "POST", "/matches/"+matchID+"/messages", alice.Token, map[string]string{"body": "  Salut Bob ! ", "clientId": "c-1"})
	event := waitForEvent(t, bobSocket, "message.created")
	if !strings.Contains(string(event), "Salut Bob !") {
		t.Fatalf("unexpected realtime payload %s", event)
	}
	env.expect(t, http.StatusBadRequest, "POST", "/matches/"+matchID+"/messages", alice.Token, map[string]string{"body": "   "})
	env.expect(t, http.StatusNotFound, "GET", "/matches/"+matchID+"/messages", carol.Token, nil)
	env.expect(t, http.StatusNotFound, "POST", "/matches/"+matchID+"/messages", carol.Token, map[string]string{"body": "intrusion"})
	env.expect(t, http.StatusNotFound, "POST", "/matches/"+matchID+"/read", carol.Token, nil)
	env.expect(t, http.StatusNotFound, "DELETE", "/matches/"+matchID, carol.Token, nil)

	var matches struct {
		Matches []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			LastMessage *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
		} `json:"matches"`
	}
	env.expect(t, http.StatusOK, "GET", "/matches", bob.Token, nil).decode(t, &matches)
	if len(matches.Matches) != 1 || matches.Matches[0].UnreadCount != 1 || matches.Matches[0].LastMessage.Body != "Salut Bob !" {
		t.Fatalf("unexpected matches %+v", matches)
	}

	for i := 0; i < 3; i++ {
		env.expect(t, http.StatusCreated, "POST", "/matches/"+matchID+"/messages", bob.Token, map[string]string{"body": fmt.Sprintf("message %d", i)})
	}
	var page struct {
		Messages []struct {
			ID     string     `json:"id"`
			Body   string     `json:"body"`
			ReadAt *time.Time `json:"readAt"`
		} `json:"messages"`
		HasMore bool `json:"hasMore"`
	}
	env.expect(t, http.StatusOK, "GET", "/matches/"+matchID+"/messages?limit=2", alice.Token, nil).decode(t, &page)
	if len(page.Messages) != 2 || !page.HasMore || page.Messages[0].Body != "message 2" {
		t.Fatalf("unexpected first page %+v", page)
	}
	env.expect(t, http.StatusOK, "GET", "/matches/"+matchID+"/messages?limit=2&before="+page.Messages[1].ID, alice.Token, nil).decode(t, &page)
	if len(page.Messages) != 2 || page.HasMore || page.Messages[1].Body != "Salut Bob !" {
		t.Fatalf("unexpected second page %+v", page)
	}

	var receipt struct {
		Count int `json:"count"`
	}
	env.expect(t, http.StatusOK, "POST", "/matches/"+matchID+"/read", bob.Token, nil).decode(t, &receipt)
	if receipt.Count != 1 {
		t.Fatalf("expected 1 message marked read, got %d", receipt.Count)
	}
	env.expect(t, http.StatusOK, "GET", "/matches/"+matchID+"/messages?limit=10", alice.Token, nil).decode(t, &page)
	if page.Messages[len(page.Messages)-1].ReadAt == nil {
		t.Fatal("alice's message should now be read")
	}

	// --- Notifications (server-generated only).
	var notifs struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	env.expect(t, http.StatusOK, "GET", "/notifications", alice.Token, nil).decode(t, &notifs)
	if notifs.UnreadCount != 2 || len(notifs.Notifications) != 2 {
		t.Fatalf("alice expects 1 match + 1 collapsed message notification: %+v", notifs)
	}
	env.expect(t, http.StatusNotFound, "POST", "/notifications", alice.Token, map[string]string{"type": "match"})
	env.expect(t, http.StatusNoContent, "POST", "/notifications/read-all", alice.Token, nil)
	env.expect(t, http.StatusOK, "GET", "/notifications/unread-count", alice.Token, nil).decode(t, &notifs)
	if notifs.UnreadCount != 0 {
		t.Fatal("notifications should be read")
	}

	// --- Profile visibility.
	env.expect(t, http.StatusOK, "GET", "/profiles/"+alice.ID, bob.Token, nil)
	env.expect(t, http.StatusOK, "GET", "/profiles/"+bob.ID, carol.Token, nil)

	// --- Privacy: hiding a profile removes it from discovery.
	env.expect(t, http.StatusOK, "PUT", "/profile/me/privacy", carol.Token, map[string]bool{"discoverable": false})
	if containsCard(env.discover(t, bob), carol.ID) {
		t.Fatal("hidden profile must not be discoverable")
	}
	env.expect(t, http.StatusOK, "PUT", "/profile/me/privacy", carol.Token, map[string]bool{"discoverable": true})

	// --- Reset passes brings passed profiles back.
	env.expect(t, http.StatusOK, "POST", "/swipes/passes/reset", carol.Token, nil)
	if !containsCard(env.discover(t, carol), bob.ID) {
		t.Fatal("passed profile should come back after reset")
	}

	// --- Blocking ends the match and hides both users from each other.
	env.expect(t, http.StatusNoContent, "POST", "/blocks", bob.Token, map[string]string{"userId": alice.ID})
	waitForEvent(t, bobSocket, "match.removed")
	env.expect(t, http.StatusNotFound, "GET", "/matches/"+matchID+"/messages", alice.Token, nil)
	env.expect(t, http.StatusNotFound, "GET", "/profiles/"+bob.ID, alice.Token, nil)
	env.expect(t, http.StatusNotFound, "POST", "/swipes", alice.Token, map[string]string{"targetUserId": bob.ID, "action": "like"})
	var blocks struct {
		Blocks []struct {
			UserID string `json:"userId"`
		} `json:"blocks"`
	}
	env.expect(t, http.StatusOK, "GET", "/blocks", bob.Token, nil).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != alice.ID {
		t.Fatalf("unexpected block list %+v", blocks)
	}
	env.expect(t, http.StatusNoContent, "DELETE", "/blocks/"+alice.ID, bob.Token, nil)
	env.expect(t, http.StatusBadRequest, "POST", "/blocks", bob.Token, map[string]string{"userId": bob.ID})

	// --- Reporting stores a report and blocks the reported user.
	env.expect(t, http.StatusBadRequest, "POST", "/reports", carol.Token, map[string]string{"userId": bob.ID, "reason": "boring"})
	env.expect(t, http.StatusCreated, "POST", "/reports", carol.Token, map[string]string{"userId": bob.ID, "reason": "harassment", "details": "messages insistants"})
	if containsCard(env.discover(t, carol), bob.ID) {
		t.Fatal("reported user must disappear from the reporter's discovery")
	}

	// --- Account recovery.
	env.expect(t, http.StatusAccepted, "POST", "/auth/password/forgot", "", map[string]string{"email": "nobody@meetsme.test"})
	env.expect(t, http.StatusAccepted, "POST", "/auth/password/forgot", "", map[string]string{"email": alice.Email})
	code := env.mailer.code(t, alice.Email)
	env.expect(t, http.StatusBadRequest, "POST", "/auth/password/reset", "", map[string]string{"email": alice.Email, "code": "WRONG000", "newPassword": "NewPassword456"})
	env.expect(t, http.StatusNoContent, "POST", "/auth/password/reset", "", map[string]string{"email": alice.Email, "code": code, "newPassword": "NewPassword456"})
	env.expect(t, http.StatusBadRequest, "POST", "/auth/password/reset", "", map[string]string{"email": alice.Email, "code": code, "newPassword": "OtherPassword789"})
	env.expect(t, http.StatusUnauthorized, "GET", "/me", alice.Token, nil) // sessions revoked
	env.expect(t, http.StatusUnauthorized, "POST", "/auth/refresh", "", map[string]string{"refreshToken": alice.Refresh})
	env.expect(t, http.StatusUnauthorized, "POST", "/auth/login", "", map[string]string{"email": alice.Email, "password": "Password123"})
	var relog authPayload
	env.expect(t, http.StatusOK, "POST", "/auth/login", "", map[string]string{"email": alice.Email, "password": "NewPassword456"}).decode(t, &relog)
	if !relog.User.ProfileComplete {
		t.Fatal("alice's profile should be complete")
	}

	// --- Refresh rotation and logout.
	var refreshed authPayload
	env.expect(t, http.StatusOK, "POST", "/auth/refresh", "", map[string]string{"refreshToken": relog.RefreshToken}).decode(t, &refreshed)
	env.expect(t, http.StatusUnauthorized, "POST", "/auth/refresh", "", map[string]string{"refreshToken": relog.RefreshToken})
	env.expect(t, http.StatusNoContent, "POST", "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken})
	env.expect(t, http.StatusUnauthorized, "GET", "/me", refreshed.AccessToken, nil)

	// --- Account deletion removes data and files.
	files, _ := filepath.Glob(filepath.Join(env.uploads, "*", "*.jpg"))
	before := len(files)
	env.expect(t, http.StatusForbidden, "DELETE", "/me", carol.Token, map[string]string{"password": "nope"})
	env.expect(t, http.StatusNoContent, "DELETE", "/me", carol.Token, map[string]string{"password": "Password123"})
	files, _ = filepath.Glob(filepath.Join(env.uploads, "*", "*.jpg"))
	if len(files) != before-1 {
		t.Fatalf("carol's photo file should be deleted (%d -> %d)", before, len(files))
	}
	env.expect(t, http.StatusUnauthorized, "GET", "/me", carol.Token, nil)
	env.expect(t, http.StatusUnauthorized, "POST", "/auth/login", "", map[string]string{"email": carol.Email, "password": "Password123"})
	var leftovers int
	_ = env.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM profiles WHERE user_id = $1) + (SELECT COUNT(*) FROM photos WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM blocks WHERE blocker_id = $1 OR blocked_id = $1)
	`, carol.ID).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("expected carol's data to be deleted, %d rows left", leftovers)
	}
}

func TestConcurrentMutualLikesCreateASingleMatch(t *testing.T) {
	env := setupEnv(t)
	for round := 0; round < 5; round++ {
		a := env.register(t, "conc_a")
		b := env.register(t, "conc_b")
		env.createProfile(t, a, "Anna", "woman", []string{"man"}, 30, 45.76, 4.83)
		env.createProfile(t, b, "Ben", "man", []string{"woman"}, 30, 45.76, 4.84)
		for _, u := range []user{a, b} {
			if res := env.upload(t, "POST", "/profile/me/photos", u.Token, pngBytes(t, 250, 250, 10)); res.Status != http.StatusCreated {
				t.Fatalf("upload: %d %s", res.Status, res.Body)
			}
		}

		var wg sync.WaitGroup
		results := make([]swipeResult, 2)
		for i, pair := range [][2]user{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to user) {
				defer wg.Done()
				res := env.do(t, "POST", "/swipes", from.Token, map[string]string{"targetUserId": to.ID, "action": "like"})
				_ = json.Unmarshal(res.Body, &results[i])
			}(i, pair[0], pair[1])
		}
		wg.Wait()

		if !results[0].Matched && !results[1].Matched {
			t.Fatalf("round %d: concurrent mutual likes missed the match", round)
		}
		var count int
		_ = env.pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		`, a.ID, b.ID).Scan(&count)
		if count != 1 {
			t.Fatalf("round %d: expected one match, got %d", round, count)
		}
	}
}

func (e *testEnv) openSocket(t *testing.T, u user) *websocket.Conn {
	t.Helper()
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	e.expect(t, http.StatusOK, "POST", "/realtime/ticket", u.Token, nil).decode(t, &ticket)
	// An access token is not accepted in place of a ticket.
	wsBase := "ws" + strings.TrimPrefix(e.server.URL, "http") + "/realtime?ticket="
	if _, res, err := websocket.DefaultDialer.Dial(wsBase+u.Token, nil); err == nil || res.StatusCode != http.StatusUnauthorized {
		t.Fatal("access token must not open a realtime socket")
	}
	conn, _, err := websocket.DefaultDialer.Dial(wsBase+ticket.Ticket, nil)
	if err != nil {
		t.Fatalf("dial realtime: %v", err)
	}
	waitForEvent(t, conn, "ready")
	return conn
}

func waitForEvent(t *testing.T, conn *websocket.Conn, eventType string) []byte {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		_ = conn.SetReadDeadline(deadline)
		_, frame, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("waiting for %s: %v", eventType, err)
		}
		var ev struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(frame, &ev) == nil && ev.Type == eventType {
			return frame
		}
	}
}
