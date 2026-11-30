package main

// Integration tests run against a real PostgreSQL database. They are
// destructive (tables are truncated) so they only run when DATABASE_URL_TEST
// is set explicitly, never with DATABASE_URL.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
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
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testPassword = "Password123"

type captureMailer struct {
	mu       sync.Mutex
	messages []mailer.Message
}

func (m *captureMailer) Send(_ context.Context, msg mailer.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, msg)
	return nil
}

func (m *captureMailer) last() mailer.Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.messages) == 0 {
		return mailer.Message{}
	}
	return m.messages[len(m.messages)-1]
}

type env struct {
	t         *testing.T
	router    *gin.Engine
	pool      *pgxpool.Pool
	mail      *captureMailer
	uploadDir string
}

func setup(t *testing.T) *env {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if !testing.Verbose() {
		log.SetOutput(io.Discard)
		t.Cleanup(func() { log.SetOutput(os.Stderr) })
	}
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("skip integration tests: set DATABASE_URL_TEST to a disposable database")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, reports RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	uploadDir := t.TempDir()
	store, err := storage.NewLocalDisk(uploadDir)
	if err != nil {
		t.Fatal(err)
	}
	mail := &captureMailer{}
	a := &app{
		cfg: config.Config{
			Env:       config.EnvTest,
			JWTSecret: "integration-secret-0123456789abcdef",
		},
		dbPool:     pool,
		store:      store,
		mailer:     mail,
		hub:        realtime.NewHub(),
		tickets:    realtime.NewTickets(30 * time.Second),
		bcryptCost: 4,
	}
	r, err := setupRouter(a)
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, router: r, pool: pool, mail: mail, uploadDir: uploadDir}
}

type resp struct {
	Status int
	Body   []byte
}

func (r resp) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (e *env) do(method, path string, payload any, token string) resp {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatal(err)
		}
		body = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return resp{Status: rec.Code, Body: rec.Body.Bytes()}
}

func (e *env) expect(r resp, status int, context string) {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: expected %d, got %d body=%s", context, status, r.Status, string(r.Body))
	}
}

func pngImage(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 180, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (e *env) upload(method, path, token string, data []byte) resp {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("photo", "photo.png")
	if err != nil {
		e.t.Fatal(err)
	}
	fw.Write(data)
	mw.Close()
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return resp{Status: rec.Code, Body: rec.Body.Bytes()}
}

type session struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID                 string `json:"id"`
		Email              string `json:"email"`
		OnboardingComplete bool   `json:"onboardingComplete"`
	} `json:"user"`
}

func (e *env) register(email string) session {
	e.t.Helper()
	r := e.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": testPassword}, "")
	e.expect(r, http.StatusCreated, "register "+email)
	var s session
	r.decode(e.t, &s)
	return s
}

type member struct {
	session
	name string
}

func profilePayload(name, gender string, interestedIn []string, birthdate string) map[string]any {
	return map[string]any{
		"firstName":   name,
		"birthdate":   birthdate,
		"gender":      gender,
		"bio":         "Bonjour, je suis " + name,
		"city":        "Lyon",
		"interestIds": []int{1, 2, 3},
		"preferences": map[string]any{"interestedIn": interestedIn, "ageMin": 18, "ageMax": 60, "maxDistanceKm": 50},
	}
}

// onboard registers a member, creates the profile, sets a location and
// uploads one photo.
func (e *env) onboard(name, gender string, interestedIn []string) member {
	e.t.Helper()
	s := e.register(strings.ToLower(name) + "@test.local")
	r := e.do(http.MethodPut, "/profile", profilePayload(name, gender, interestedIn, "1995-05-20"), s.AccessToken)
	e.expect(r, http.StatusOK, "profile "+name)
	r = e.do(http.MethodPut, "/profile/location", map[string]any{"latitude": 45.764043, "longitude": 4.835659}, s.AccessToken)
	e.expect(r, http.StatusNoContent, "location "+name)
	r = e.upload(http.MethodPost, "/photos", s.AccessToken, pngImage(e.t, 320, 320))
	e.expect(r, http.StatusCreated, "photo "+name)
	return member{session: s, name: name}
}

type publicProfile struct {
	UserID     string `json:"userId"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	Photos     []struct {
		ID       string `json:"id"`
		URL      string `json:"url"`
		ThumbURL string `json:"thumbUrl"`
	} `json:"photos"`
	LikedYou bool `json:"likedYou"`
}

func (e *env) discover(token string) []publicProfile {
	e.t.Helper()
	r := e.do(http.MethodGet, "/discover", nil, token)
	e.expect(r, http.StatusOK, "discover")
	var body struct {
		Profiles []publicProfile `json:"profiles"`
	}
	r.decode(e.t, &body)
	return body.Profiles
}

func ids(list []publicProfile) map[string]bool {
	out := map[string]bool{}
	for _, p := range list {
		out[p.UserID] = true
	}
	return out
}

type swipeResult struct {
	Matched bool `json:"matched"`
	Match   *struct {
		ID string `json:"id"`
	} `json:"match"`
}

func (e *env) swipe(token, target, action string) (resp, swipeResult) {
	e.t.Helper()
	r := e.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": target, "action": action}, token)
	var out swipeResult
	if r.Status == http.StatusOK {
		r.decode(e.t, &out)
	}
	return r, out
}

func (e *env) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatalf("count: %v", err)
	}
	return n
}

func TestHealth(t *testing.T) {
	e := setup(t)
	e.expect(e.do(http.MethodGet, "/health", nil, ""), http.StatusOK, "health")
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	e := setup(t)
	for _, p := range []struct{ method, path string }{
		{"GET", "/me"}, {"GET", "/profile"}, {"GET", "/discover"}, {"POST", "/swipes"}, {"GET", "/likes"},
		{"GET", "/conversations"}, {"GET", "/notifications"}, {"POST", "/blocks"}, {"POST", "/reports"},
		{"POST", "/photos"}, {"DELETE", "/me"}, {"POST", "/realtime/ticket"},
	} {
		e.expect(e.do(p.method, p.path, nil, ""), http.StatusUnauthorized, p.method+" "+p.path)
		e.expect(e.do(p.method, p.path, nil, "not-a-jwt"), http.StatusUnauthorized, p.method+" "+p.path+" bad token")
	}
}

func TestAuthLifecycle(t *testing.T) {
	e := setup(t)

	weak := e.do(http.MethodPost, "/auth/register", map[string]string{"email": "weak@test.local", "password": "password"}, "")
	e.expect(weak, http.StatusBadRequest, "weak password")

	s := e.register("  Alice@Test.LOCAL ")
	if s.User.Email != "alice@test.local" || s.User.OnboardingComplete {
		t.Fatalf("unexpected user %+v", s.User)
	}
	e.expect(e.do(http.MethodPost, "/auth/register", map[string]string{"email": "alice@test.local", "password": testPassword}, ""), http.StatusConflict, "duplicate")
	e.expect(e.do(http.MethodPost, "/auth/login", map[string]string{"email": "alice@test.local", "password": "Wrong12345"}, ""), http.StatusUnauthorized, "wrong password")
	e.expect(e.do(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@test.local", "password": testPassword}, ""), http.StatusUnauthorized, "unknown email")

	login := e.do(http.MethodPost, "/auth/login", map[string]string{"email": "ALICE@test.local", "password": testPassword}, "")
	e.expect(login, http.StatusOK, "login")
	var ls session
	login.decode(t, &ls)
	e.expect(e.do(http.MethodGet, "/me", nil, ls.AccessToken), http.StatusOK, "me")

	// Refresh rotates the token: the old refresh token is single use.
	refreshed := e.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": ls.RefreshToken}, "")
	e.expect(refreshed, http.StatusOK, "refresh")
	var rs session
	refreshed.decode(t, &rs)
	e.expect(e.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": ls.RefreshToken}, ""), http.StatusUnauthorized, "refresh reuse")

	// Logout revokes the session immediately, including its access token.
	e.expect(e.do(http.MethodPost, "/auth/logout", map[string]string{"refreshToken": rs.RefreshToken}, ""), http.StatusNoContent, "logout")
	e.expect(e.do(http.MethodGet, "/me", nil, rs.AccessToken), http.StatusUnauthorized, "me after logout")

	// Account recovery: generic answer for unknown e-mails, working code for known ones.
	e.expect(e.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": "ghost@test.local"}, ""), http.StatusAccepted, "forgot unknown")
	if e.mail.last().To != "" {
		t.Fatal("no e-mail must be sent for unknown accounts")
	}
	e.expect(e.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": "alice@test.local"}, ""), http.StatusAccepted, "forgot")
	code := regexp.MustCompile(`[2-9A-Z]{8}`).FindString(e.mail.last().Body)
	if code == "" {
		t.Fatalf("no code in e-mail: %q", e.mail.last().Body)
	}
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": "alice@test.local", "code": "AAAAAAAA", "newPassword": "NewPassword9"}, ""), http.StatusBadRequest, "wrong code")
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": "alice@test.local", "code": strings.ToLower(code), "newPassword": "NewPassword9"}, ""), http.StatusNoContent, "reset")
	e.expect(e.do(http.MethodGet, "/me", nil, s.AccessToken), http.StatusUnauthorized, "sessions revoked after reset")
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": "alice@test.local", "code": code, "newPassword": "Another123"}, ""), http.StatusBadRequest, "code reuse")
	e.expect(e.do(http.MethodPost, "/auth/login", map[string]string{"email": "alice@test.local", "password": "NewPassword9"}, ""), http.StatusOK, "login new password")
}

func TestProfileValidationAndPrivacy(t *testing.T) {
	e := setup(t)
	s := e.register("bob@test.local")
	e.expect(e.do(http.MethodGet, "/profile", nil, s.AccessToken), http.StatusNotFound, "no profile yet")

	minor := profilePayload("Bob", "man", []string{"woman"}, time.Now().AddDate(-17, 0, 0).Format("2006-01-02"))
	r := e.do(http.MethodPut, "/profile", minor, s.AccessToken)
	e.expect(r, http.StatusBadRequest, "underage")
	if !strings.Contains(string(r.Body), "underage") {
		t.Fatalf("expected underage code, got %s", r.Body)
	}
	bad := profilePayload("Bob", "man", []string{"woman"}, "1990-01-01")
	bad["interestIds"] = []int{9999}
	e.expect(e.do(http.MethodPut, "/profile", bad, s.AccessToken), http.StatusBadRequest, "unknown interest")

	e.expect(e.do(http.MethodPut, "/profile", profilePayload("Bob", "man", []string{"woman"}, "1990-01-01"), s.AccessToken), http.StatusOK, "profile")
	e.expect(e.do(http.MethodPut, "/profile/location", map[string]any{"latitude": 48.856613, "longitude": 2.352222}, s.AccessToken), http.StatusNoContent, "location")
	e.expect(e.do(http.MethodPut, "/profile/location", map[string]any{"latitude": 123, "longitude": 2}, s.AccessToken), http.StatusBadRequest, "bad location")

	var lat, lng float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, s.User.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("coordinates must be stored rounded, got %v,%v", lat, lng)
	}

	r = e.do(http.MethodGet, "/profile", nil, s.AccessToken)
	e.expect(r, http.StatusOK, "get profile")
	if strings.Contains(string(r.Body), "48.86") || strings.Contains(string(r.Body), "latitude") {
		t.Fatalf("coordinates must never be returned: %s", r.Body)
	}
	var mine struct {
		Age       int  `json:"age"`
		HasLoc    bool `json:"hasLocation"`
		Interests []struct {
			ID int `json:"id"`
		} `json:"interests"`
	}
	r.decode(t, &mine)
	if mine.Age < 36 || !mine.HasLoc || len(mine.Interests) != 3 {
		t.Fatalf("unexpected profile %+v", mine)
	}

	r = e.do(http.MethodGet, "/interests", nil, s.AccessToken)
	e.expect(r, http.StatusOK, "interests")
	if !strings.Contains(string(r.Body), "Randonnée") {
		t.Fatal("interest catalogue should be seeded")
	}
}

func TestPhotosLifecycle(t *testing.T) {
	e := setup(t)
	s := e.register("carla@test.local")
	e.expect(e.do(http.MethodPut, "/profile", profilePayload("Carla", "woman", []string{"man"}, "1992-03-03"), s.AccessToken), http.StatusOK, "profile")

	e.expect(e.upload(http.MethodPost, "/photos", s.AccessToken, []byte("#!/bin/sh\nrm -rf /")), http.StatusBadRequest, "script upload")
	e.expect(e.upload(http.MethodPost, "/photos", s.AccessToken, pngImage(t, 64, 64)), http.StatusBadRequest, "tiny image")

	var photoIDs []string
	for i := 0; i < 6; i++ {
		r := e.upload(http.MethodPost, "/photos", s.AccessToken, pngImage(t, 400, 300))
		e.expect(r, http.StatusCreated, fmt.Sprintf("upload %d", i))
		var p struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		r.decode(t, &p)
		photoIDs = append(photoIDs, p.ID)
		if i == 0 {
			// Signed URL works, tampered or unsigned URLs do not.
			e.expect(e.do(http.MethodGet, p.URL, nil, ""), http.StatusOK, "media fetch")
			e.expect(e.do(http.MethodGet, strings.Replace(p.URL, "sig=", "sig=x", 1), nil, ""), http.StatusNotFound, "tampered media")
			e.expect(e.do(http.MethodGet, strings.Split(p.URL, "?")[0], nil, ""), http.StatusNotFound, "unsigned media")
		}
	}
	e.expect(e.upload(http.MethodPost, "/photos", s.AccessToken, pngImage(t, 400, 300)), http.StatusConflict, "7th photo")

	// Reorder: last photo becomes the main one.
	order := append([]string{photoIDs[5]}, photoIDs[:5]...)
	r := e.do(http.MethodPut, "/photos/order", map[string]any{"photoIds": order}, s.AccessToken)
	e.expect(r, http.StatusOK, "reorder")
	var list struct {
		Photos []struct {
			ID       string `json:"id"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	r.decode(t, &list)
	if list.Photos[0].ID != photoIDs[5] || list.Photos[0].Position != 0 {
		t.Fatalf("reorder failed: %+v", list.Photos)
	}
	e.expect(e.do(http.MethodPut, "/photos/order", map[string]any{"photoIds": photoIDs[:2]}, s.AccessToken), http.StatusBadRequest, "partial reorder")

	// Another member cannot touch these photos.
	other := e.register("intruder@test.local")
	e.expect(e.do(http.MethodDelete, "/photos/"+photoIDs[0], nil, other.AccessToken), http.StatusNotFound, "foreign delete")
	e.expect(e.upload(http.MethodPut, "/photos/"+photoIDs[0], other.AccessToken, pngImage(t, 300, 300)), http.StatusNotFound, "foreign replace")

	// Replace keeps position, delete compacts positions and removes files.
	e.expect(e.upload(http.MethodPut, "/photos/"+photoIDs[1], s.AccessToken, pngImage(t, 500, 500)), http.StatusOK, "replace")
	e.expect(e.do(http.MethodDelete, "/photos/"+photoIDs[5], nil, s.AccessToken), http.StatusNoContent, "delete main")
	if n := e.count(`SELECT COUNT(*) FROM photos WHERE user_id = $1 AND position = 0`, s.User.ID); n != 1 {
		t.Fatal("positions must be compacted after delete")
	}
	files, _ := filepath.Glob(filepath.Join(e.uploadDir, "*.jpg"))
	if len(files) != 10 { // 5 photos x (full + thumb)
		t.Fatalf("expected 10 stored files, found %d", len(files))
	}
}

func TestDiscoveryLikeMatchFlow(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", []string{"man"})
	bob := e.onboard("Bob", "man", []string{"woman"})
	carl := e.onboard("Carl", "man", []string{"man"})
	dan := e.onboard("Dan", "man", []string{"woman"})

	// Mutual preferences: Alice sees Bob and Dan, never Carl (interested in men only).
	feed := ids(e.discover(alice.AccessToken))
	if !feed[bob.User.ID] || !feed[dan.User.ID] || feed[carl.User.ID] || feed[alice.User.ID] {
		t.Fatalf("unexpected feed for Alice: %v", feed)
	}
	if ids(e.discover(carl.AccessToken))[alice.User.ID] {
		t.Fatal("Carl must not see Alice")
	}
	profiles := e.discover(alice.AccessToken)
	for _, p := range profiles {
		if p.DistanceKm == nil || *p.DistanceKm != 1 || len(p.Photos) != 1 {
			t.Fatalf("expected approximate distance and photos: %+v", p)
		}
	}

	// Incompatible like is refused server side.
	r, _ := e.swipe(alice.AccessToken, carl.User.ID, "like")
	e.expect(r, http.StatusNotFound, "incompatible like")
	r, _ = e.swipe(alice.AccessToken, alice.User.ID, "like")
	e.expect(r, http.StatusBadRequest, "self like")
	r, _ = e.swipe(alice.AccessToken, bob.User.ID, "superlike")
	e.expect(r, http.StatusBadRequest, "unknown action")

	// Alice likes Bob: no match yet, Bob is notified and sees Alice in likes.
	r, res := e.swipe(alice.AccessToken, bob.User.ID, "like")
	e.expect(r, http.StatusOK, "alice likes bob")
	if res.Matched {
		t.Fatal("one-sided like must not match")
	}
	r, _ = e.swipe(alice.AccessToken, bob.User.ID, "like")
	e.expect(r, http.StatusOK, "repeated like")
	if n := e.count(`SELECT COUNT(*) FROM swipes WHERE swiper_id = $1`, alice.User.ID); n != 1 {
		t.Fatalf("repeated like must not duplicate, got %d swipes", n)
	}
	if ids(e.discover(alice.AccessToken))[bob.User.ID] {
		t.Fatal("already liked profile must not reappear")
	}
	r = e.do(http.MethodGet, "/likes", nil, bob.AccessToken)
	e.expect(r, http.StatusOK, "likes")
	if !strings.Contains(string(r.Body), alice.User.ID) {
		t.Fatal("Bob should see Alice's like")
	}
	r = e.do(http.MethodGet, "/notifications", nil, bob.AccessToken)
	if !strings.Contains(string(r.Body), `"type":"like"`) {
		t.Fatalf("Bob should have a like notification: %s", r.Body)
	}
	bobFeed := e.discover(bob.AccessToken)
	for _, p := range bobFeed {
		if p.UserID == alice.User.ID && !p.LikedYou {
			t.Fatal("feed should flag that Alice liked Bob")
		}
	}

	// Bob likes back: match.
	r, res = e.swipe(bob.AccessToken, alice.User.ID, "like")
	e.expect(r, http.StatusOK, "bob likes alice")
	if !res.Matched || res.Match == nil {
		t.Fatal("reciprocal like must match")
	}
	r, res2 := e.swipe(bob.AccessToken, alice.User.ID, "like")
	e.expect(r, http.StatusOK, "repeat after match")
	if !res2.Matched || res2.Match.ID != res.Match.ID {
		t.Fatal("repeated like must return the same match")
	}
	if n := e.count(`SELECT COUNT(*) FROM matches`); n != 1 {
		t.Fatalf("expected exactly one match, got %d", n)
	}
	r = e.do(http.MethodGet, "/notifications", nil, alice.AccessToken)
	if !strings.Contains(string(r.Body), `"type":"match"`) {
		t.Fatalf("Alice should have a match notification: %s", r.Body)
	}
	r = e.do(http.MethodGet, "/conversations", nil, alice.AccessToken)
	if !strings.Contains(string(r.Body), res.Match.ID) {
		t.Fatal("match must appear in conversations")
	}
	r = e.do(http.MethodGet, "/me", nil, alice.AccessToken)
	if !strings.Contains(string(r.Body), `"onboardingComplete":true`) {
		t.Fatal("onboarding should be complete")
	}

	// Pass hides a profile; resetting passes shows it again.
	r, _ = e.swipe(alice.AccessToken, dan.User.ID, "pass")
	e.expect(r, http.StatusOK, "pass")
	if ids(e.discover(alice.AccessToken))[dan.User.ID] {
		t.Fatal("passed profile must not reappear")
	}
	e.expect(e.do(http.MethodDelete, "/swipes/passes", nil, alice.AccessToken), http.StatusOK, "reset passes")
	if !ids(e.discover(alice.AccessToken))[dan.User.ID] {
		t.Fatal("passed profile should come back after reset")
	}
}

func TestConcurrentLikesCreateSingleMatch(t *testing.T) {
	e := setup(t)
	for round := 0; round < 5; round++ {
		a := e.onboard(fmt.Sprintf("Anna%c", 'a'+round), "woman", []string{"man"})
		b := e.onboard(fmt.Sprintf("Bruno%c", 'a'+round), "man", []string{"woman"})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); e.swipe(a.AccessToken, b.User.ID, "like") }()
		go func() { defer wg.Done(); e.swipe(b.AccessToken, a.User.ID, "like") }()
		wg.Wait()
		if n := e.count(`SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)`, a.User.ID, b.User.ID); n != 1 {
			t.Fatalf("round %d: expected one match, got %d", round, n)
		}
	}
}

func (e *env) match(a, b member) string {
	e.t.Helper()
	e.swipe(a.AccessToken, b.User.ID, "like")
	_, res := e.swipe(b.AccessToken, a.User.ID, "like")
	if !res.Matched {
		e.t.Fatal("expected match")
	}
	return res.Match.ID
}

func TestChatPermissionsAndReadState(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", []string{"man"})
	bob := e.onboard("Bob", "man", []string{"woman"})
	eve := e.onboard("Eve", "woman", []string{"man"})
	matchID := e.match(alice, bob)
	base := "/conversations/" + matchID

	// Outsiders can neither read nor write, and get a 404 (no existence leak).
	e.expect(e.do(http.MethodGet, base+"/messages", nil, eve.AccessToken), http.StatusNotFound, "eve reads")
	e.expect(e.do(http.MethodPost, base+"/messages", map[string]string{"body": "hi"}, eve.AccessToken), http.StatusNotFound, "eve writes")
	e.expect(e.do(http.MethodGet, base, nil, eve.AccessToken), http.StatusNotFound, "eve opens")
	e.expect(e.do(http.MethodDelete, "/matches/"+matchID, nil, eve.AccessToken), http.StatusNotFound, "eve unmatches")
	e.expect(e.do(http.MethodGet, "/conversations/not-a-uuid/messages", nil, alice.AccessToken), http.StatusBadRequest, "bad id")

	e.expect(e.do(http.MethodPost, base+"/messages", map[string]string{"body": "   "}, alice.AccessToken), http.StatusBadRequest, "empty message")
	for i := 0; i < 18; i++ {
		e.expect(e.do(http.MethodPost, base+"/messages", map[string]string{"body": fmt.Sprintf("message %d", i)}, alice.AccessToken), http.StatusCreated, "send")
	}

	var conv struct {
		Conversations []struct {
			UnreadCount     int        `json:"unreadCount"`
			OtherLastReadAt *time.Time `json:"otherLastReadAt"`
			LastMessage     *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
		} `json:"conversations"`
	}
	e.do(http.MethodGet, "/conversations", nil, bob.AccessToken).decode(t, &conv)
	if len(conv.Conversations) != 1 || conv.Conversations[0].UnreadCount != 18 || conv.Conversations[0].LastMessage.Body != "message 17" {
		t.Fatalf("unexpected conversation state %+v", conv)
	}

	// Cursor pagination, newest first.
	var page struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
		NextCursor *string `json:"nextCursor"`
	}
	e.do(http.MethodGet, base+"/messages?limit=10", nil, bob.AccessToken).decode(t, &page)
	if len(page.Messages) != 10 || page.Messages[0].Body != "message 17" || page.NextCursor == nil {
		t.Fatalf("unexpected first page: %d messages", len(page.Messages))
	}
	var page2 struct {
		Messages   []struct{} `json:"messages"`
		NextCursor *string    `json:"nextCursor"`
	}
	e.do(http.MethodGet, base+"/messages?limit=10&before="+urlEscape(*page.NextCursor), nil, bob.AccessToken).decode(t, &page2)
	if len(page2.Messages) != 8 || page2.NextCursor != nil {
		t.Fatalf("unexpected second page: %d messages", len(page2.Messages))
	}

	e.expect(e.do(http.MethodPost, base+"/read", nil, bob.AccessToken), http.StatusNoContent, "read")
	e.do(http.MethodGet, "/conversations", nil, bob.AccessToken).decode(t, &conv)
	if conv.Conversations[0].UnreadCount != 0 {
		t.Fatal("unread count should reset after read")
	}
	e.do(http.MethodGet, "/conversations", nil, alice.AccessToken).decode(t, &conv)
	if conv.Conversations[0].OtherLastReadAt == nil {
		t.Fatal("Alice should see Bob's read receipt")
	}

	// Local clear only affects the caller.
	e.expect(e.do(http.MethodPost, base+"/clear", nil, alice.AccessToken), http.StatusNoContent, "clear")
	e.do(http.MethodGet, base+"/messages", nil, alice.AccessToken).decode(t, &page)
	if len(page.Messages) != 0 {
		t.Fatal("cleared history must be hidden for Alice")
	}
	e.do(http.MethodGet, base+"/messages", nil, bob.AccessToken).decode(t, &page)
	if len(page.Messages) == 0 {
		t.Fatal("Bob still sees the history")
	}

	// Unmatch removes the conversation for both.
	e.expect(e.do(http.MethodDelete, "/matches/"+matchID, nil, bob.AccessToken), http.StatusNoContent, "unmatch")
	e.expect(e.do(http.MethodGet, base+"/messages", nil, alice.AccessToken), http.StatusNotFound, "after unmatch")
	if ids(e.discover(alice.AccessToken))[bob.User.ID] {
		t.Fatal("unmatched member must not reappear in discovery")
	}
}

func urlEscape(v string) string {
	return strings.NewReplacer("+", "%2B", ":", "%3A").Replace(v)
}

func TestRealtimeMessageDelivery(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", []string{"man"})
	bob := e.onboard("Bob", "man", []string{"woman"})
	matchID := e.match(alice, bob)

	srv := httptest.NewServer(e.router)
	defer srv.Close()

	var ticket struct {
		Ticket string `json:"ticket"`
	}
	e.do(http.MethodPost, "/realtime/ticket", nil, bob.AccessToken).decode(t, &ticket)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/realtime?ticket=" + ticket.Ticket
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	// Tickets are single use.
	if _, _, err := websocket.Dial(ctx, wsURL, nil); err == nil {
		t.Fatal("ticket reuse must be rejected")
	}

	time.Sleep(50 * time.Millisecond) // let the server register the connection
	e.expect(e.do(http.MethodPost, "/conversations/"+matchID+"/messages", map[string]string{"body": "en direct"}, alice.AccessToken), http.StatusCreated, "send")

	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			Body    string `json:"body"`
			MatchID string `json:"matchId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatal(err)
	}
	if event.Type != "message.new" || event.Data.Body != "en direct" || event.Data.MatchID != matchID {
		t.Fatalf("unexpected event %s", data)
	}
}

func TestBlockAndReport(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", []string{"man"})
	bob := e.onboard("Bob", "man", []string{"woman"})
	dan := e.onboard("Dan", "man", []string{"woman"})
	matchID := e.match(alice, bob)

	e.expect(e.do(http.MethodGet, "/profiles/"+bob.User.ID, nil, alice.AccessToken), http.StatusOK, "view matched profile")
	e.expect(e.do(http.MethodPost, "/blocks", map[string]string{"userId": alice.User.ID}, alice.AccessToken), http.StatusBadRequest, "self block")
	e.expect(e.do(http.MethodPost, "/blocks", map[string]string{"userId": bob.User.ID}, alice.AccessToken), http.StatusNoContent, "block")
	e.expect(e.do(http.MethodPost, "/blocks", map[string]string{"userId": bob.User.ID}, alice.AccessToken), http.StatusNoContent, "block idempotent")

	e.expect(e.do(http.MethodGet, "/conversations/"+matchID+"/messages", nil, bob.AccessToken), http.StatusNotFound, "conversation gone")
	e.expect(e.do(http.MethodGet, "/profiles/"+alice.User.ID, nil, bob.AccessToken), http.StatusNotFound, "blocked profile hidden")
	e.expect(e.do(http.MethodGet, "/profiles/"+bob.User.ID, nil, alice.AccessToken), http.StatusNotFound, "blocked profile hidden both ways")
	r, _ := e.swipe(bob.AccessToken, alice.User.ID, "like")
	e.expect(r, http.StatusNotFound, "cannot like a member who blocked you")
	if ids(e.discover(bob.AccessToken))[alice.User.ID] {
		t.Fatal("blocked member must not appear in discovery")
	}

	r = e.do(http.MethodGet, "/blocks", nil, alice.AccessToken)
	if !strings.Contains(string(r.Body), "Bob") {
		t.Fatalf("block list should contain Bob: %s", r.Body)
	}
	e.expect(e.do(http.MethodDelete, "/blocks/"+bob.User.ID, nil, alice.AccessToken), http.StatusNoContent, "unblock")

	// Reports are validated, stored and block by default.
	e.expect(e.do(http.MethodPost, "/reports", map[string]any{"userId": dan.User.ID, "reason": "because"}, alice.AccessToken), http.StatusBadRequest, "bad reason")
	e.expect(e.do(http.MethodPost, "/reports", map[string]any{"userId": dan.User.ID, "reason": "harassment", "details": "messages insistants"}, alice.AccessToken), http.StatusCreated, "report")
	e.expect(e.do(http.MethodPost, "/reports", map[string]any{"userId": dan.User.ID, "reason": "scam"}, alice.AccessToken), http.StatusCreated, "report again (upsert)")
	if n := e.count(`SELECT COUNT(*) FROM reports WHERE reported_id = $1 AND status = 'open'`, dan.User.ID); n != 1 {
		t.Fatalf("expected one open report, got %d", n)
	}
	if n := e.count(`SELECT COUNT(*) FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, alice.User.ID, dan.User.ID); n != 1 {
		t.Fatal("report should block by default")
	}
	e.expect(e.do(http.MethodPost, "/reports", map[string]any{"userId": "00000000-0000-0000-0000-000000000000", "reason": "other"}, alice.AccessToken), http.StatusNotFound, "unknown user")
}

func TestAccountDeletionRemovesEverything(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", []string{"man"})
	bob := e.onboard("Bob", "man", []string{"woman"})
	matchID := e.match(alice, bob)
	e.do(http.MethodPost, "/conversations/"+matchID+"/messages", map[string]string{"body": "coucou"}, bob.AccessToken)
	e.expect(e.do(http.MethodPost, "/reports", map[string]any{"userId": alice.User.ID, "reason": "other", "block": false}, bob.AccessToken), http.StatusCreated, "report")

	e.expect(e.do(http.MethodDelete, "/me", map[string]string{"password": "WrongPass1"}, bob.AccessToken), http.StatusUnauthorized, "wrong password")
	e.expect(e.do(http.MethodDelete, "/me", map[string]string{"password": testPassword}, bob.AccessToken), http.StatusNoContent, "delete")

	e.expect(e.do(http.MethodGet, "/me", nil, bob.AccessToken), http.StatusUnauthorized, "token after deletion")
	e.expect(e.do(http.MethodPost, "/auth/login", map[string]string{"email": "bob@test.local", "password": testPassword}, ""), http.StatusUnauthorized, "login after deletion")
	for table, query := range map[string]string{
		"profiles": `SELECT COUNT(*) FROM profiles WHERE user_id = $1`,
		"photos":   `SELECT COUNT(*) FROM photos WHERE user_id = $1`,
		"swipes":   `SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1`,
		"matches":  `SELECT COUNT(*) FROM matches WHERE user_a_id = $1 OR user_b_id = $1`,
		"messages": `SELECT COUNT(*) FROM messages WHERE sender_id = $1`,
		"sessions": `SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
	} {
		if n := e.count(query, bob.User.ID); n != 0 {
			t.Fatalf("%s still holds %d rows for the deleted user", table, n)
		}
	}
	if n := e.count(`SELECT COUNT(*) FROM reports WHERE reporter_id IS NULL`); n != 1 {
		t.Fatal("reports are kept for moderation but detached from the deleted account")
	}
	files, _ := filepath.Glob(filepath.Join(e.uploadDir, "*.jpg"))
	if len(files) != 2 {
		t.Fatalf("only Alice's 2 files should remain, found %d", len(files))
	}
	var conv struct {
		Conversations []struct{} `json:"conversations"`
	}
	e.do(http.MethodGet, "/conversations", nil, alice.AccessToken).decode(t, &conv)
	if len(conv.Conversations) != 0 {
		t.Fatal("conversation with a deleted account must disappear")
	}
}

func TestNotificationsReadFlow(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", []string{"man"})
	bob := e.onboard("Bob", "man", []string{"woman"})
	e.match(alice, bob)

	var list struct {
		Notifications []struct {
			ID     string     `json:"id"`
			ReadAt *time.Time `json:"readAt"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	e.do(http.MethodGet, "/notifications", nil, bob.AccessToken).decode(t, &list)
	if list.UnreadCount != 2 { // like + match
		t.Fatalf("expected 2 unread notifications, got %d", list.UnreadCount)
	}
	e.expect(e.do(http.MethodPost, "/notifications/"+list.Notifications[0].ID+"/read", nil, alice.AccessToken), http.StatusNotFound, "foreign notification")
	e.expect(e.do(http.MethodPost, "/notifications/"+list.Notifications[0].ID+"/read", nil, bob.AccessToken), http.StatusNoContent, "read one")
	e.do(http.MethodGet, "/notifications", nil, bob.AccessToken).decode(t, &list)
	if list.UnreadCount != 1 {
		t.Fatalf("expected 1 unread, got %d", list.UnreadCount)
	}
	e.expect(e.do(http.MethodPost, "/notifications/read-all", nil, bob.AccessToken), http.StatusNoContent, "read all")
	r := e.do(http.MethodGet, "/notifications/unread-count", nil, bob.AccessToken)
	if !strings.Contains(string(r.Body), `"unreadCount":0`) {
		t.Fatalf("unexpected unread count %s", r.Body)
	}
}
