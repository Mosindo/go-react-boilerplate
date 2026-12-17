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
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Integration tests run against a dedicated database given by
// DATABASE_URL_TEST. The database is TRUNCATED, so never point it at real data.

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

func (m *captureMailer) code(t *testing.T, email string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := regexp.MustCompile(`: ([A-Z0-9]{8})`).FindStringSubmatch(m.last[email])
	if match == nil {
		t.Fatalf("no reset code sent to %s", email)
	}
	return match[1]
}

type env struct {
	t      *testing.T
	router *gin.Engine
	pool   *pgxpool.Pool
	mailer *captureMailer
	store  *storage.LocalStore
	dir    string
}

var gate sync.Mutex

func setup(t *testing.T) *env {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("skip integration tests: DATABASE_URL_TEST is not set")
	}
	gate.Lock()
	t.Cleanup(gate.Unlock)
	gin.SetMode(gin.TestMode)

	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Skipf("skip integration tests: postgres unavailable (%v)", err)
	}
	t.Cleanup(pool.Close)
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, reports CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	dir := t.TempDir()
	store, err := storage.NewLocalStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := &captureMailer{}
	cfg := config.Config{
		Env:         config.EnvTest,
		JWTSecret:   "integration-jwt-key-0123456789abcdef",
		MediaSecret: "integration-media-key-0123456789abcd",
	}
	r, err := setupRouter(deps{cfg: cfg, pool: pool, store: store, mailer: m, hub: realtime.NewHub(), disableRateLimits: true})
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, router: r, pool: pool, mailer: m, store: store, dir: dir}
}

type resp struct {
	Status int
	Body   []byte
}

func (r resp) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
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
		e.t.Fatalf("%s: expected %d, got %d: %s", context, status, r.Status, r.Body)
	}
}

func (e *env) upload(method, path, token string, data []byte) resp {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", "photo.png")
	if err != nil {
		e.t.Fatal(err)
	}
	part.Write(data)
	w.Close()
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return resp{Status: rec.Code, Body: rec.Body.Bytes()}
}

func pngBytes(t *testing.T, w, h int, seed uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x) + seed, G: uint8(y), B: seed, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type session struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

var counter atomic.Int64

func email(prefix string) string {
	return fmt.Sprintf("%s-%d-%d@test.local", prefix, time.Now().UnixNano(), counter.Add(1))
}

func (e *env) register(prefix string) session {
	e.t.Helper()
	r := e.do("POST", "/auth/register", map[string]string{"email": email(prefix), "password": "Password123"}, "")
	e.expect(r, http.StatusCreated, "register")
	var s session
	r.decode(e.t, &s)
	return s
}

type member struct {
	session
	token string
	id    string
}

// onboard creates a complete, discoverable member.
func (e *env) onboard(name, gender, birthdate string, interestedIn []string, lat, lng float64, interests []string) member {
	e.t.Helper()
	s := e.register(strings.ToLower(name))
	tok := s.AccessToken
	e.expect(e.do("PUT", "/me/profile", map[string]any{
		"firstName": name, "birthdate": birthdate, "gender": gender, "bio": "Bonjour",
		"relationshipGoal": "long_term", "city": "Paris", "interests": interests,
	}, tok), http.StatusOK, "profile "+name)
	e.expect(e.do("PUT", "/me/location", map[string]any{"latitude": lat, "longitude": lng}, tok), http.StatusOK, "location "+name)
	e.expect(e.do("PUT", "/me/preferences", map[string]any{
		"interestedIn": interestedIn, "ageMin": 18, "ageMax": 60, "maxDistanceKm": 50,
	}, tok), http.StatusOK, "preferences "+name)
	e.expect(e.upload("POST", "/me/photos", tok, pngBytes(e.t, 300, 300, uint8(len(name)))), http.StatusCreated, "photo "+name)
	return member{session: s, token: tok, id: s.User.ID}
}

type discoveryResp struct {
	Profiles []struct {
		ID         string `json:"id"`
		FirstName  string `json:"firstName"`
		Age        int    `json:"age"`
		DistanceKm *int   `json:"distanceKm"`
		Photos     []struct {
			URL string `json:"url"`
		} `json:"photos"`
		Interests []struct {
			Slug string `json:"slug"`
		} `json:"interests"`
	} `json:"profiles"`
}

func (e *env) discover(m member) discoveryResp {
	e.t.Helper()
	r := e.do("GET", "/discovery?limit=20", nil, m.token)
	e.expect(r, http.StatusOK, "discovery")
	var d discoveryResp
	r.decode(e.t, &d)
	return d
}

func (d discoveryResp) has(id string) bool {
	for _, p := range d.Profiles {
		if p.ID == id {
			return true
		}
	}
	return false
}

type swipeResp struct {
	Matched bool `json:"matched"`
	Match   *struct {
		ID             string `json:"id"`
		ConversationID string `json:"conversationId"`
		User           struct {
			ID        string `json:"id"`
			FirstName string `json:"firstName"`
		} `json:"user"`
	} `json:"match"`
}

func (e *env) swipe(m member, target, action string) swipeResp {
	e.t.Helper()
	r := e.do("POST", "/swipes", map[string]string{"targetUserId": target, "action": action}, m.token)
	if r.Status != http.StatusOK && r.Status != http.StatusCreated {
		e.t.Fatalf("swipe: unexpected %d %s", r.Status, r.Body)
	}
	var s swipeResp
	r.decode(e.t, &s)
	return s
}

func (e *env) match(a, b member) swipeResp {
	e.t.Helper()
	e.swipe(a, b.id, "like")
	res := e.swipe(b, a.id, "like")
	if !res.Matched || res.Match == nil {
		e.t.Fatalf("expected a match, got %+v", res)
	}
	return res
}

// ---------------------------------------------------------------------------

func TestHealth(t *testing.T) {
	e := setup(t)
	e.expect(e.do("GET", "/health", nil, ""), http.StatusOK, "health")
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	e := setup(t)
	paths := [][2]string{
		{"GET", "/me"}, {"GET", "/me/profile"}, {"PUT", "/me/profile"}, {"GET", "/discovery"},
		{"POST", "/swipes"}, {"GET", "/conversations"}, {"GET", "/notifications"},
		{"POST", "/blocks"}, {"POST", "/reports"}, {"POST", "/me/photos"}, {"DELETE", "/me"},
		{"POST", "/realtime/ticket"}, {"GET", "/profiles/00000000-0000-0000-0000-000000000000"},
	}
	for _, p := range paths {
		e.expect(e.do(p[0], p[1], nil, ""), http.StatusUnauthorized, p[0]+" "+p[1])
		e.expect(e.do(p[0], p[1], nil, "not-a-jwt"), http.StatusUnauthorized, p[0]+" "+p[1]+" bad token")
	}
}

func TestAuthLifecycle(t *testing.T) {
	e := setup(t)
	addr := email("auth")

	e.expect(e.do("POST", "/auth/register", map[string]string{"email": addr, "password": "password"}, ""), http.StatusBadRequest, "weak password")
	e.expect(e.do("POST", "/auth/register", map[string]string{"email": "not-an-email", "password": "Password123"}, ""), http.StatusBadRequest, "bad email")

	r := e.do("POST", "/auth/register", map[string]string{"email": "  " + strings.ToUpper(addr) + " ", "password": "Password123"}, "")
	e.expect(r, http.StatusCreated, "register")
	var s session
	r.decode(t, &s)
	if s.User.Email != addr {
		t.Fatalf("email not normalized: %q", s.User.Email)
	}
	e.expect(e.do("POST", "/auth/register", map[string]string{"email": addr, "password": "Password123"}, ""), http.StatusConflict, "duplicate")
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": addr, "password": "Wrong12345"}, ""), http.StatusUnauthorized, "wrong password")
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": "nobody@test.local", "password": "Wrong12345"}, ""), http.StatusUnauthorized, "unknown")

	r = e.do("POST", "/auth/login", map[string]string{"email": addr, "password": "Password123"}, "")
	e.expect(r, http.StatusOK, "login")
	var login session
	r.decode(t, &login)
	e.expect(e.do("GET", "/me", nil, login.AccessToken), http.StatusOK, "me")

	r = e.do("POST", "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, "")
	e.expect(r, http.StatusOK, "refresh")
	var refreshed session
	r.decode(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	e.expect(e.do("POST", "/auth/refresh", map[string]string{"refreshToken": login.RefreshToken}, ""), http.StatusUnauthorized, "reuse old refresh token")

	e.expect(e.do("POST", "/auth/logout", map[string]string{"refreshToken": refreshed.RefreshToken}, ""), http.StatusNoContent, "logout")
	e.expect(e.do("GET", "/me", nil, refreshed.AccessToken), http.StatusUnauthorized, "access token revoked with session")
	e.expect(e.do("GET", "/me", nil, s.AccessToken), http.StatusOK, "other session still valid")

	// Change password signs out other devices but keeps the current one.
	e.expect(e.do("POST", "/me/password", map[string]string{"currentPassword": "nope", "newPassword": "NewPassword1"}, s.AccessToken), http.StatusForbidden, "change with wrong password")
	other := e.do("POST", "/auth/login", map[string]string{"email": addr, "password": "Password123"}, "")
	var otherSession session
	other.decode(t, &otherSession)
	e.expect(e.do("POST", "/me/password", map[string]string{"currentPassword": "Password123", "newPassword": "NewPassword1"}, s.AccessToken), http.StatusNoContent, "change password")
	e.expect(e.do("GET", "/me", nil, s.AccessToken), http.StatusOK, "current session kept")
	e.expect(e.do("GET", "/me", nil, otherSession.AccessToken), http.StatusUnauthorized, "other session revoked")
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": addr, "password": "NewPassword1"}, ""), http.StatusOK, "login with new password")
}

func TestPasswordReset(t *testing.T) {
	e := setup(t)
	s := e.register("reset")

	e.expect(e.do("POST", "/auth/password/forgot", map[string]string{"email": "ghost@test.local"}, ""), http.StatusAccepted, "unknown email is not revealed")
	e.expect(e.do("POST", "/auth/password/forgot", map[string]string{"email": s.User.Email}, ""), http.StatusAccepted, "forgot")
	code := e.mailer.code(t, s.User.Email)

	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": s.User.Email, "code": "WRONGCOD", "newPassword": "Brandnew123"}, ""), http.StatusBadRequest, "wrong code")
	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": s.User.Email, "code": strings.ToLower(code), "newPassword": "Brandnew123"}, ""), http.StatusNoContent, "reset")
	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": s.User.Email, "code": code, "newPassword": "Again12345"}, ""), http.StatusBadRequest, "code is single-use")
	e.expect(e.do("GET", "/me", nil, s.AccessToken), http.StatusUnauthorized, "sessions revoked after reset")
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": s.User.Email, "password": "Brandnew123"}, ""), http.StatusOK, "login with reset password")

	// Brute force protection: the code dies after 5 wrong attempts.
	e.expect(e.do("POST", "/auth/password/forgot", map[string]string{"email": s.User.Email}, ""), http.StatusAccepted, "forgot again")
	code = e.mailer.code(t, s.User.Email)
	for i := 0; i < 5; i++ {
		e.do("POST", "/auth/password/reset", map[string]string{"email": s.User.Email, "code": "ZZZZZZZZ", "newPassword": "Brandnew123"}, "")
	}
	e.expect(e.do("POST", "/auth/password/reset", map[string]string{"email": s.User.Email, "code": code, "newPassword": "Brandnew123"}, ""), http.StatusBadRequest, "locked after attempts")
}

func TestOnboardingProfileAndPhotos(t *testing.T) {
	e := setup(t)
	s := e.register("onboard")
	tok := s.AccessToken

	var me struct {
		Profile    *struct{ Age int } `json:"profile"`
		Completion struct {
			IsComplete bool `json:"isComplete"`
			HasPhoto   bool `json:"hasPhoto"`
		} `json:"completion"`
		Photos []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"photos"`
	}
	r := e.do("GET", "/me/profile", nil, tok)
	e.expect(r, http.StatusOK, "empty profile")
	r.decode(t, &me)
	if me.Profile != nil || me.Completion.IsComplete {
		t.Fatalf("new account must have no profile: %s", r.Body)
	}

	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	e.expect(e.do("PUT", "/me/profile", map[string]any{"firstName": "Kid", "birthdate": minor, "gender": "man"}, tok), http.StatusUnprocessableEntity, "underage")
	e.expect(e.do("PUT", "/me/location", map[string]any{"latitude": 48.8, "longitude": 2.3}, tok), http.StatusConflict, "location before profile")
	e.expect(e.do("PUT", "/me/profile", map[string]any{"firstName": "Zoé", "birthdate": "1994-05-12", "gender": "woman", "interests": []string{"unknown-slug"}}, tok), http.StatusBadRequest, "unknown interest")
	e.expect(e.do("PUT", "/me/profile", map[string]any{"firstName": "Zoé", "birthdate": "1994-05-12", "gender": "woman", "interests": []string{"hiking", "cinema"}}, tok), http.StatusOK, "profile")
	e.expect(e.do("PUT", "/me/profile", map[string]any{"firstName": "Zoé", "birthdate": "1990-01-01", "gender": "woman"}, tok), http.StatusConflict, "birthdate is immutable")
	e.expect(e.do("PUT", "/me/location", map[string]any{"latitude": 48.856614, "longitude": 2.3522219, "city": "Paris"}, tok), http.StatusOK, "location")
	e.expect(e.do("PUT", "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "ageMin": 30, "ageMax": 20, "maxDistanceKm": 10}, tok), http.StatusBadRequest, "bad age range")
	e.expect(e.do("PUT", "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "ageMin": 25, "ageMax": 40, "maxDistanceKm": 10}, tok), http.StatusOK, "preferences")

	var stored [2]float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, s.User.ID).Scan(&stored[0], &stored[1]); err != nil {
		t.Fatal(err)
	}
	if stored[0] != 48.86 || stored[1] != 2.35 {
		t.Fatalf("coordinates must be coarsened before storage, got %v", stored)
	}

	e.expect(e.do("GET", "/discovery", nil, tok), http.StatusConflict, "discovery requires photo")

	e.expect(e.upload("POST", "/me/photos", tok, []byte("#!/bin/sh\nrm -rf /")), http.StatusUnsupportedMediaType, "script upload")
	e.expect(e.upload("POST", "/me/photos", tok, pngBytes(t, 50, 50, 1)), http.StatusBadRequest, "too small")
	for i := 0; i < 6; i++ {
		e.expect(e.upload("POST", "/me/photos", tok, pngBytes(t, 300, 400, uint8(i))), http.StatusCreated, fmt.Sprintf("photo %d", i))
	}
	e.expect(e.upload("POST", "/me/photos", tok, pngBytes(t, 300, 300, 9)), http.StatusConflict, "photo limit")

	r = e.do("GET", "/me/profile", nil, tok)
	r.decode(t, &me)
	if !me.Completion.IsComplete || len(me.Photos) != 6 || me.Profile.Age < 30 {
		t.Fatalf("expected complete profile with 6 photos: %s", r.Body)
	}

	// Signed media URL works; tampering does not.
	media := e.do("GET", me.Photos[0].URL, nil, "")
	e.expect(media, http.StatusOK, "media")
	if !bytes.HasPrefix(media.Body, []byte{0xFF, 0xD8}) {
		t.Fatal("media must be served as re-encoded JPEG")
	}
	e.expect(e.do("GET", me.Photos[0].URL+"x", nil, ""), http.StatusNotFound, "tampered media url")
	e.expect(e.do("GET", "/media/../../etc/passwd", nil, ""), http.StatusNotFound, "traversal")

	// Reorder: last becomes first.
	ids := make([]string, len(me.Photos))
	for i, p := range me.Photos {
		ids[(i+1)%len(ids)] = p.ID
	}
	e.expect(e.do("PUT", "/me/photos/order", map[string]any{"photoIds": ids[:2]}, tok), http.StatusBadRequest, "partial order")
	e.expect(e.do("PUT", "/me/photos/order", map[string]any{"photoIds": ids}, tok), http.StatusOK, "reorder")
	r = e.do("GET", "/me/photos", nil, tok)
	var photos struct {
		Photos []struct {
			ID       string `json:"id"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	r.decode(t, &photos)
	if photos.Photos[0].ID != ids[0] {
		t.Fatalf("reorder not applied: %s", r.Body)
	}

	// Replace keeps the position and deletes the old file.
	oldFiles := countFiles(t, e.dir)
	e.expect(e.upload("PUT", "/me/photos/"+ids[0], tok, pngBytes(t, 320, 320, 42)), http.StatusOK, "replace")
	if countFiles(t, e.dir) != oldFiles {
		t.Fatal("replace must not leak files")
	}

	// Another member cannot delete my photos.
	other := e.register("intruder")
	e.expect(e.do("DELETE", "/me/photos/"+ids[1], nil, other.AccessToken), http.StatusNotFound, "foreign photo")

	for i := 1; i < len(ids); i++ {
		e.expect(e.do("DELETE", "/me/photos/"+ids[i], nil, tok), http.StatusOK, "delete photo")
	}
	e.expect(e.do("DELETE", "/me/photos/"+ids[0], nil, tok), http.StatusConflict, "cannot delete last photo")
	if countFiles(t, e.dir) != 1 {
		t.Fatalf("expected exactly one stored file, got %d", countFiles(t, e.dir))
	}
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	entries, _ := os.ReadDir(dir)
	for _, sub := range entries {
		if !sub.IsDir() {
			continue
		}
		files, _ := os.ReadDir(dir + "/" + sub.Name())
		for _, f := range files {
			if !strings.HasPrefix(f.Name(), ".") {
				n++
			}
		}
	}
	return n
}

func TestDiscoveryFiltersAndMatchingFlow(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", "1995-01-01", []string{"man"}, 48.8566, 2.3522, []string{"hiking", "cinema"})
	bob := e.onboard("Bob", "man", "1992-01-01", []string{"woman"}, 48.87, 2.36, []string{"hiking"})
	carl := e.onboard("Carl", "man", "1990-01-01", []string{"man"}, 48.86, 2.35, nil)     // not interested in women
	dave := e.onboard("Dave", "man", "1991-01-01", []string{"woman"}, 45.76, 4.83, nil)   // Lyon, too far
	eric := e.onboard("Eric", "man", "1960-01-01", []string{"woman"}, 48.86, 2.35, nil)   // outside Alice's age range
	hidden := e.onboard("Hugo", "man", "1993-01-01", []string{"woman"}, 48.86, 2.35, nil) // will hide himself
	e.expect(e.do("PATCH", "/me/privacy", map[string]any{"discoverable": false}, hidden.token), http.StatusOK, "hide")

	d := e.discover(alice)
	if !d.has(bob.id) {
		t.Fatalf("Alice should discover Bob: %+v", d)
	}
	for _, m := range []member{carl, dave, eric, hidden, alice} {
		if d.has(m.id) {
			t.Fatalf("Alice must not discover %s", m.id)
		}
	}
	for _, p := range d.Profiles {
		if p.ID == bob.id {
			if p.DistanceKm == nil || *p.DistanceKm < 1 || len(p.Photos) == 0 || len(p.Interests) != 1 {
				t.Fatalf("unexpected Bob card: %+v", p)
			}
		}
	}
	if raw := e.do("GET", "/discovery", nil, alice.token).Body; bytes.Contains(raw, []byte("latitude")) || bytes.Contains(raw, []byte("birthdate")) || bytes.Contains(raw, []byte("email")) {
		t.Fatalf("discovery leaks private data: %s", raw)
	}

	// Hiding distance removes it for viewers.
	e.expect(e.do("PATCH", "/me/privacy", map[string]any{"showDistance": false}, bob.token), http.StatusOK, "hide distance")
	for _, p := range e.discover(alice).Profiles {
		if p.ID == bob.id && p.DistanceKm != nil {
			t.Fatal("distance must be hidden")
		}
	}

	e.expect(e.do("POST", "/swipes", map[string]string{"targetUserId": alice.id, "action": "like"}, alice.token), http.StatusBadRequest, "self swipe")
	e.expect(e.do("POST", "/swipes", map[string]string{"targetUserId": hidden.id, "action": "like"}, alice.token), http.StatusNotFound, "hidden target")

	first := e.swipe(alice, bob.id, "like")
	if first.Matched {
		t.Fatal("one-sided like must not match")
	}
	e.expect(e.do("POST", "/swipes", map[string]string{"targetUserId": bob.id, "action": "like"}, alice.token), http.StatusConflict, "duplicate like")
	e.expect(e.do("POST", "/swipes", map[string]string{"targetUserId": bob.id, "action": "pass"}, alice.token), http.StatusConflict, "cannot change answer")
	if e.discover(alice).has(bob.id) {
		t.Fatal("already-swiped profile must not reappear")
	}

	matched := e.swipe(bob, alice.id, "like")
	if !matched.Matched || matched.Match.User.ID != alice.id || matched.Match.ConversationID == "" {
		t.Fatalf("expected match with conversation: %+v", matched)
	}
	var matchCount int
	e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches`).Scan(&matchCount)
	if matchCount != 1 {
		t.Fatalf("expected exactly one match row, got %d", matchCount)
	}
	conv := matched.Match.ConversationID

	// Chat permissions: participants only.
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, carl.token), http.StatusNotFound, "outsider read")
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "hi"}, carl.token), http.StatusNotFound, "outsider send")
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "   "}, bob.token), http.StatusBadRequest, "empty message")
	e.expect(e.do("POST", "/conversations/not-a-uuid/messages", map[string]string{"body": "x"}, bob.token), http.StatusNotFound, "bad id")

	r := e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": " Salut Alice ! ", "clientId": "tmp-1"}, bob.token)
	e.expect(r, http.StatusCreated, "send")
	var sent struct {
		ID       string `json:"id"`
		Body     string `json:"body"`
		ClientID string `json:"clientId"`
	}
	r.decode(t, &sent)
	if sent.Body != "Salut Alice !" || sent.ClientID != "tmp-1" {
		t.Fatalf("unexpected message %+v", sent)
	}

	var convs struct {
		Conversations []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			User        struct {
				FirstName string `json:"firstName"`
			} `json:"user"`
			LastMessage *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
		} `json:"conversations"`
		UnreadConversations int `json:"unreadConversations"`
	}
	r = e.do("GET", "/conversations", nil, alice.token)
	e.expect(r, http.StatusOK, "list conversations")
	r.decode(t, &convs)
	if len(convs.Conversations) != 1 || convs.Conversations[0].UnreadCount != 1 || convs.UnreadConversations != 1 ||
		convs.Conversations[0].User.FirstName != "Bob" || convs.Conversations[0].LastMessage.Body != "Salut Alice !" {
		t.Fatalf("unexpected conversations: %s", r.Body)
	}

	var notifs struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	r = e.do("GET", "/notifications", nil, alice.token)
	r.decode(t, &notifs)
	types := map[string]bool{}
	for _, n := range notifs.Notifications {
		types[n.Type] = true
	}
	if !types["match"] || !types["message"] {
		t.Fatalf("expected match and message notifications: %s", r.Body)
	}

	// A second message does not stack another unread message notification.
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "Ça va ?"}, bob.token), http.StatusCreated, "send 2")
	var messageNotifs int
	e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND type = 'message'`, alice.id).Scan(&messageNotifs)
	if messageNotifs != 1 {
		t.Fatalf("expected deduplicated message notifications, got %d", messageNotifs)
	}

	e.expect(e.do("POST", "/conversations/"+conv+"/read", nil, alice.token), http.StatusNoContent, "mark read")
	var msgs struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	r = e.do("GET", "/conversations/"+conv+"/messages", nil, bob.token)
	r.decode(t, &msgs)
	if len(msgs.Messages) != 2 || msgs.Messages[0].Body != "Ça va ?" || msgs.OtherLastReadAt == nil {
		t.Fatalf("expected newest-first messages with read receipt: %s", r.Body)
	}
	r = e.do("GET", "/conversations", nil, alice.token)
	r.decode(t, &convs)
	if convs.UnreadConversations != 0 {
		t.Fatal("conversation should be read")
	}
	r = e.do("GET", "/notifications", nil, alice.token)
	r.decode(t, &notifs)
	for _, n := range notifs.Notifications {
		_ = n
	}
	e.expect(e.do("POST", "/notifications/read-all", nil, alice.token), http.StatusNoContent, "read all")
	r = e.do("GET", "/notifications", nil, alice.token)
	r.decode(t, &notifs)
	if notifs.UnreadCount != 0 {
		t.Fatal("expected all notifications read")
	}

	// Pagination of messages.
	r = e.do("GET", "/conversations/"+conv+"/messages?limit=1", nil, alice.token)
	var page struct {
		Messages   []struct{ Body string } `json:"messages"`
		NextCursor *string                 `json:"nextCursor"`
	}
	r.decode(t, &page)
	if len(page.Messages) != 1 || page.NextCursor == nil {
		t.Fatalf("expected first page with cursor: %s", r.Body)
	}
	r = e.do("GET", "/conversations/"+conv+"/messages?limit=1&cursor="+strings.ReplaceAll(*page.NextCursor, "+", "%2B"), nil, alice.token)
	r.decode(t, &page)
	if len(page.Messages) != 1 || page.Messages[0].Body != "Salut Alice !" {
		t.Fatalf("expected second page: %s", r.Body)
	}

	// Local deletion hides history for Alice only.
	e.expect(e.do("DELETE", "/conversations/"+conv, nil, alice.token), http.StatusNoContent, "clear")
	r = e.do("GET", "/conversations", nil, alice.token)
	r.decode(t, &convs)
	if len(convs.Conversations) != 0 {
		t.Fatalf("cleared conversation must be hidden: %s", r.Body)
	}
	r = e.do("GET", "/conversations/"+conv+"/messages", nil, bob.token)
	r.decode(t, &msgs)
	if len(msgs.Messages) != 2 {
		t.Fatal("clearing must not affect the other participant")
	}
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "Tu es là ?"}, bob.token), http.StatusCreated, "new message after clear")
	r = e.do("GET", "/conversations/"+conv+"/messages", nil, alice.token)
	r.decode(t, &msgs)
	if len(msgs.Messages) != 1 {
		t.Fatalf("only messages after clear must be visible: %s", r.Body)
	}

	// Profile view permissions.
	e.expect(e.do("GET", "/profiles/"+bob.id, nil, alice.token), http.StatusOK, "view match")
	e.expect(e.do("GET", "/profiles/"+hidden.id, nil, alice.token), http.StatusNotFound, "hidden profile")

	// Unmatch removes the conversation for both and they never reappear.
	e.expect(e.do("DELETE", "/matches/"+matched.Match.ID, nil, carl.token), http.StatusNotFound, "outsider unmatch")
	e.expect(e.do("DELETE", "/matches/"+matched.Match.ID, nil, alice.token), http.StatusNoContent, "unmatch")
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, bob.token), http.StatusNotFound, "conversation gone")
	if e.discover(bob).has(alice.id) || e.discover(alice).has(bob.id) {
		t.Fatal("unmatched members must not see each other again")
	}
}

func TestConcurrentMutualLikesCreateExactlyOneMatch(t *testing.T) {
	e := setup(t)
	for i := 0; i < 8; i++ {
		a := e.onboard("Anna", "woman", "1995-01-01", []string{"man"}, 48.85, 2.35, nil)
		b := e.onboard("Ben", "man", "1994-01-01", []string{"woman"}, 48.85, 2.35, nil)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			e.do("POST", "/swipes", map[string]string{"targetUserId": b.id, "action": "like"}, a.token)
		}()
		go func() {
			defer wg.Done()
			e.do("POST", "/swipes", map[string]string{"targetUserId": a.id, "action": "like"}, b.token)
		}()
		wg.Wait()
		var n int
		e.pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM matches WHERE user_low_id = LEAST($1::uuid, $2::uuid) AND user_high_id = GREATEST($1::uuid, $2::uuid)
		`, a.id, b.id).Scan(&n)
		if n != 1 {
			t.Fatalf("iteration %d: expected exactly one match, got %d", i, n)
		}
	}
}

func TestRealtimeDelivery(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", "1995-01-01", []string{"man"}, 48.85, 2.35, nil)
	bob := e.onboard("Bob", "man", "1994-01-01", []string{"woman"}, 48.85, 2.35, nil)

	server := httptest.NewServer(e.router)
	defer server.Close()

	r := e.do("POST", "/realtime/ticket", nil, alice.token)
	e.expect(r, http.StatusCreated, "ticket")
	var tk struct {
		Ticket string `json:"ticket"`
	}
	r.decode(t, &tk)

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/realtime?ticket="
	if _, res, err := websocket.DefaultDialer.Dial(wsURL+"forged", nil); err == nil || res.StatusCode != http.StatusUnauthorized {
		t.Fatal("forged ticket must be rejected")
	}
	conn, _, err := websocket.DefaultDialer.Dial(wsURL+tk.Ticket, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	if _, _, err := websocket.DefaultDialer.Dial(wsURL+tk.Ticket, nil); err == nil {
		t.Fatal("ticket must be single-use")
	}

	next := func(want string) map[string]any {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			conn.SetReadDeadline(deadline)
			var ev struct {
				Type string         `json:"type"`
				Data map[string]any `json:"data"`
			}
			if err := conn.ReadJSON(&ev); err != nil {
				t.Fatalf("waiting for %s: %v", want, err)
			}
			if ev.Type == want {
				return ev.Data
			}
		}
	}
	next("ready")

	match := e.match(alice, bob)
	data := next("match.new")
	if data["conversationId"] != match.Match.ConversationID {
		t.Fatalf("unexpected match event %v", data)
	}
	e.expect(e.do("POST", "/conversations/"+match.Match.ConversationID+"/messages", map[string]string{"body": "Coucou"}, bob.token), http.StatusCreated, "send")
	data = next("message.new")
	if data["body"] != "Coucou" || data["senderId"] != bob.id {
		t.Fatalf("unexpected message event %v", data)
	}
	next("notification.new")
}

func TestBlockAndReport(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", "1995-01-01", []string{"man"}, 48.85, 2.35, nil)
	bob := e.onboard("Bob", "man", "1994-01-01", []string{"woman"}, 48.85, 2.35, nil)
	m := e.match(alice, bob)
	conv := m.Match.ConversationID

	e.expect(e.do("POST", "/blocks", map[string]string{"userId": alice.id}, alice.token), http.StatusBadRequest, "self block")
	e.expect(e.do("POST", "/blocks", map[string]string{"userId": bob.id}, alice.token), http.StatusNoContent, "block")
	e.expect(e.do("POST", "/blocks", map[string]string{"userId": bob.id}, alice.token), http.StatusNoContent, "block is idempotent")
	e.expect(e.do("GET", "/conversations/"+conv+"/messages", nil, bob.token), http.StatusNotFound, "blocked conversation")
	e.expect(e.do("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "??"}, bob.token), http.StatusNotFound, "blocked send")
	e.expect(e.do("GET", "/profiles/"+alice.id, nil, bob.token), http.StatusNotFound, "blocked profile")
	e.expect(e.do("POST", "/swipes", map[string]string{"targetUserId": alice.id, "action": "like"}, e.onboard("Bobby", "man", "1990-01-01", []string{"woman"}, 48.85, 2.35, nil).token), http.StatusOK, "others unaffected")

	var notifCount int
	e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND data ->> 'userId' = $2`, alice.id, bob.id).Scan(&notifCount)
	if notifCount != 0 {
		t.Fatal("notifications about a blocked member must be removed")
	}

	r := e.do("GET", "/blocks", nil, alice.token)
	e.expect(r, http.StatusOK, "list blocks")
	if !bytes.Contains(r.Body, []byte(bob.id)) {
		t.Fatalf("expected Bob in block list: %s", r.Body)
	}
	e.expect(e.do("DELETE", "/blocks/"+bob.id, nil, alice.token), http.StatusNoContent, "unblock")
	e.expect(e.do("DELETE", "/blocks/"+bob.id, nil, alice.token), http.StatusNotFound, "unblock twice")

	// Reports: invalid reason, then three distinct reporters hide the profile.
	spammer := e.onboard("Sam", "man", "1990-01-01", []string{"woman"}, 48.85, 2.35, nil)
	e.expect(e.do("POST", "/reports", map[string]string{"userId": spammer.id, "reason": "ugly"}, alice.token), http.StatusBadRequest, "bad reason")
	e.expect(e.do("POST", "/reports", map[string]string{"userId": spammer.id, "reason": "spam", "details": "liens suspects"}, alice.token), http.StatusCreated, "report")
	e.expect(e.do("POST", "/reports", map[string]string{"userId": spammer.id, "reason": "spam"}, alice.token), http.StatusConflict, "duplicate report")
	if e.discover(alice).has(spammer.id) {
		t.Fatal("reporting implies blocking")
	}
	witness := e.onboard("Wanda", "woman", "1990-01-01", []string{"man"}, 48.85, 2.35, nil)
	if !e.discover(witness).has(spammer.id) {
		t.Fatal("one report must not hide the profile for everyone")
	}
	for i := 0; i < 2; i++ {
		reporter := e.onboard("Rita", "woman", "1990-01-01", []string{"man"}, 48.85, 2.35, nil)
		e.expect(e.do("POST", "/reports", map[string]string{"userId": spammer.id, "reason": "harassment"}, reporter.token), http.StatusCreated, "report")
	}
	if e.discover(witness).has(spammer.id) {
		t.Fatal("profile must be hidden after 3 distinct reports")
	}
}

func TestAccountDeletion(t *testing.T) {
	e := setup(t)
	alice := e.onboard("Alice", "woman", "1995-01-01", []string{"man"}, 48.85, 2.35, nil)
	bob := e.onboard("Bob", "man", "1994-01-01", []string{"woman"}, 48.85, 2.35, nil)
	m := e.match(alice, bob)
	e.expect(e.do("POST", "/conversations/"+m.Match.ConversationID+"/messages", map[string]string{"body": "Hello"}, alice.token), http.StatusCreated, "send")
	filesBefore := countFiles(t, e.dir)

	e.expect(e.do("DELETE", "/me", map[string]string{"password": "wrong"}, alice.token), http.StatusForbidden, "wrong password")
	e.expect(e.do("DELETE", "/me", map[string]string{"password": "Password123"}, alice.token), http.StatusNoContent, "delete")
	e.expect(e.do("GET", "/me", nil, alice.token), http.StatusUnauthorized, "token dead")
	e.expect(e.do("POST", "/auth/login", map[string]string{"email": alice.User.Email, "password": "Password123"}, ""), http.StatusUnauthorized, "login after delete")
	e.expect(e.do("GET", "/conversations/"+m.Match.ConversationID+"/messages", nil, bob.token), http.StatusNotFound, "conversation removed")
	if countFiles(t, e.dir) != filesBefore-1 {
		t.Fatal("photos must be deleted from storage")
	}
	for _, table := range []string{"profiles", "photos", "swipes", "messages", "notifications", "sessions"} {
		var n int
		col := "user_id"
		switch table {
		case "swipes":
			col = "actor_id"
		case "messages":
			col = "sender_id"
		}
		e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM `+table+` WHERE `+col+` = $1`, alice.id).Scan(&n)
		if n != 0 {
			t.Fatalf("%s still has %d rows for deleted user", table, n)
		}
	}
}
