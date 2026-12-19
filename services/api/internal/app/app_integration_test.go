package app_test

// End-to-end integration tests: a real PostgreSQL database, the real Gin
// router built by app.New, and real HTTP/WebSocket calls through
// httptest.NewServer.
//
// They are skipped unless DATABASE_URL_TEST (preferred) or DATABASE_URL is
// set. Every test registers users with a unique e-mail prefix and deletes
// them at the end, so the suite can be re-run against the same database.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	mrand "math/rand"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/app"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testPassword = "Password123"

// ---------------------------------------------------------------------------
// Test environment
// ---------------------------------------------------------------------------

type sentMail struct {
	To, Subject, Body string
}

// captureMailer implements mailer.Mailer and records every message.
type captureMailer struct {
	mu   sync.Mutex
	sent []sentMail
}

func (m *captureMailer) Send(_ context.Context, to, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentMail{To: to, Subject: subject, Body: body})
	return nil
}

func (m *captureMailer) last(to string) (sentMail, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.sent) - 1; i >= 0; i-- {
		if m.sent[i].To == to {
			return m.sent[i], true
		}
	}
	return sentMail{}, false
}

type testEnv struct {
	t      *testing.T
	srv    *httptest.Server
	pool   *pgxpool.Pool
	mail   *captureMailer
	prefix string
	// Every test lives around its own random coordinates so that users left
	// behind by other runs never show up in its discovery feed.
	baseLat, baseLng float64
	counter          int
}

type session struct {
	ID      string
	Email   string
	Access  string
	Refresh string
	Name    string
}

func databaseURL() string {
	if v := strings.TrimSpace(os.Getenv("DATABASE_URL_TEST")); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("DATABASE_URL"))
}

func randomHex(t *testing.T, n int) string {
	t.Helper()
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("random: %v", err)
	}
	return hex.EncodeToString(buf)
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	dsn := databaseURL()
	if dsn == "" {
		t.Skip("integration test: set DATABASE_URL_TEST (or DATABASE_URL) to run")
	}
	gin.SetMode(gin.TestMode)

	ctx := context.Background()
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	hubCtx, cancelHub := context.WithCancel(context.Background())
	hub := realtime.NewHub(pool)
	hubDone := make(chan struct{})
	go func() {
		defer close(hubDone)
		hub.Run(hubCtx)
	}()
	t.Cleanup(func() {
		cancelHub()
		<-hubDone
	})

	mail := &captureMailer{}
	router, err := app.New(app.Options{
		Pool:             pool,
		JWTSecret:        []byte(randomHex(t, 32)), // 64 chars
		Storage:          store,
		Mailer:           mail,
		Hub:              hub,
		RateLimitScale:   1000,
		ShowDemoProfiles: false,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)

	rng := mrand.New(mrand.NewSource(time.Now().UnixNano()))
	e := &testEnv{
		t:       t,
		srv:     srv,
		pool:    pool,
		mail:    mail,
		prefix:  fmt.Sprintf("it%d%s-", time.Now().UnixNano(), randomHex(t, 2)),
		baseLat: math.Round((rng.Float64()*100-50)*100) / 100,
		baseLng: math.Round((rng.Float64()*340-170)*100) / 100,
	}
	t.Cleanup(e.cleanup)
	return e
}

func (e *testEnv) cleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pattern := e.prefix + "%"
	if _, err := e.pool.Exec(ctx, `
		DELETE FROM reports
		WHERE reporter_id IN (SELECT id FROM users WHERE email LIKE $1)
		   OR reported_id IN (SELECT id FROM users WHERE email LIKE $1)
	`, pattern); err != nil {
		e.t.Errorf("cleanup reports: %v", err)
	}
	if _, err := e.pool.Exec(ctx, `DELETE FROM users WHERE email LIKE $1`, pattern); err != nil {
		e.t.Errorf("cleanup users: %v", err)
	}
}

func (e *testEnv) email(name string) string {
	e.counter++
	return fmt.Sprintf("%s%s-%d@example.com", e.prefix, strings.ToLower(name), e.counter)
}

// ---------------------------------------------------------------------------
// HTTP helpers
// ---------------------------------------------------------------------------

type response struct {
	Status int
	Header http.Header
	Body   []byte
}

func (r response) String() string {
	return fmt.Sprintf("HTTP %d: %s", r.Status, strings.TrimSpace(string(r.Body)))
}

func (e *testEnv) send(method, path, token, contentType string, body io.Reader) response {
	e.t.Helper()
	req, err := http.NewRequest(method, e.srv.URL+path, body)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := e.srv.Client().Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	return response{Status: res.StatusCode, Header: res.Header, Body: raw}
}

func (e *testEnv) do(method, path, token string, payload any) response {
	e.t.Helper()
	var body io.Reader
	contentType := ""
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal: %v", err)
		}
		body = bytes.NewReader(raw)
		contentType = "application/json"
	}
	return e.send(method, path, token, contentType, body)
}

func expectStatus(t *testing.T, r response, want int, what string) {
	t.Helper()
	if r.Status != want {
		t.Fatalf("%s: expected status %d, got %s", what, want, r)
	}
}

func expectError(t *testing.T, r response, wantStatus int, wantCode, what string) {
	t.Helper()
	expectStatus(t, r, wantStatus, what)
	var body struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.Unmarshal(r.Body, &body); err != nil {
		t.Fatalf("%s: error body is not JSON: %s", what, r)
	}
	if body.Code != wantCode {
		t.Fatalf("%s: expected code %q, got %q (%s)", what, wantCode, body.Code, r)
	}
	if body.Error == "" {
		t.Fatalf("%s: error message is empty (%s)", what, r)
	}
}

func decode[T any](t *testing.T, r response) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.Body, &v); err != nil {
		t.Fatalf("decode %T: %v (%s)", v, err, r)
	}
	return v
}

// ---------------------------------------------------------------------------
// API shapes used by the tests
// ---------------------------------------------------------------------------

type authResp struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type photoResp struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type photosResp struct {
	Photos []photoResp `json:"photos"`
}

type ownProfile struct {
	UserID    string      `json:"userId"`
	FirstName string      `json:"firstName"`
	Birthdate *string     `json:"birthdate"`
	Gender    *string     `json:"gender"`
	Complete  bool        `json:"complete"`
	Missing   []string    `json:"missing"`
	Photos    []photoResp `json:"photos"`
	Interests []struct {
		ID int `json:"id"`
	} `json:"interests"`
	Preferences struct {
		InterestedIn []string `json:"interestedIn"`
	} `json:"preferences"`
	HasLocation bool `json:"hasLocation"`
}

type card struct {
	UserID    string      `json:"userId"`
	FirstName string      `json:"firstName"`
	Age       int         `json:"age"`
	Photos    []photoResp `json:"photos"`
}

type feedResp struct {
	Profiles []card `json:"profiles"`
}

type swipeResp struct {
	Matched bool `json:"matched"`
	Match   *struct {
		ID      string `json:"id"`
		Profile card   `json:"profile"`
	} `json:"match"`
}

type matchSummary struct {
	ID   string `json:"id"`
	Peer struct {
		UserID    string  `json:"userId"`
		FirstName string  `json:"firstName"`
		PhotoURL  *string `json:"photoUrl"`
	} `json:"peer"`
	LastMessage *struct {
		Body     string `json:"body"`
		SenderID string `json:"senderId"`
	} `json:"lastMessage"`
	UnreadCount int `json:"unreadCount"`
}

type matchesResp struct {
	Matches []matchSummary `json:"matches"`
	HasMore bool           `json:"hasMore"`
}

type message struct {
	ID       string `json:"id"`
	MatchID  string `json:"matchId"`
	SenderID string `json:"senderId"`
	Body     string `json:"body"`
	Read     bool   `json:"read"`
}

type messagesResp struct {
	Messages []message `json:"messages"`
}

type badges struct {
	UnreadNotifications int `json:"unreadNotifications"`
	UnreadConversations int `json:"unreadConversations"`
}

type notification struct {
	ID      string  `json:"id"`
	Type    string  `json:"type"`
	Title   string  `json:"title"`
	Body    string  `json:"body"`
	MatchID *string `json:"matchId"`
	IsRead  bool    `json:"isRead"`
}

type notificationsResp struct {
	Notifications []notification `json:"notifications"`
}

// ---------------------------------------------------------------------------
// Domain helpers
// ---------------------------------------------------------------------------

func pngBytes(t *testing.T, w, h int, seed uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x) + seed, G: uint8(y), B: seed * 3, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func (e *testEnv) upload(token string, data []byte, filename string) response {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("photo", filename)
	if err != nil {
		e.t.Fatalf("multipart: %v", err)
	}
	if _, err := fw.Write(data); err != nil {
		e.t.Fatalf("multipart write: %v", err)
	}
	if err := mw.Close(); err != nil {
		e.t.Fatalf("multipart close: %v", err)
	}
	return e.send(http.MethodPost, "/profile/me/photos", token, mw.FormDataContentType(), &buf)
}

func (e *testEnv) register(name string) session {
	e.t.Helper()
	email := e.email(name)
	r := e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword})
	expectStatus(e.t, r, http.StatusCreated, "register "+name)
	a := decode[authResp](e.t, r)
	if a.AccessToken == "" || a.RefreshToken == "" || a.User.ID == "" {
		e.t.Fatalf("register %s: missing tokens/user in %s", name, r)
	}
	return session{ID: a.User.ID, Email: email, Access: a.AccessToken, Refresh: a.RefreshToken}
}

type profileSpec struct {
	gender       string
	interestedIn []string
	offset       float64 // added to the env base latitude
}

// completeUser registers a user and fills a complete, discoverable profile.
func (e *testEnv) completeUser(name string, spec profileSpec) session {
	e.t.Helper()
	s := e.register(name)
	s.Name = name
	r := e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{
		"firstName": name,
		"birthdate": "1995-06-15",
		"gender":    spec.gender,
		"bio":       "integration test user",
	})
	expectStatus(e.t, r, http.StatusOK, "patch profile "+name)
	r = e.do(http.MethodPut, "/profile/me/location", s.Access, map[string]any{
		"latitude":  e.baseLat + spec.offset,
		"longitude": e.baseLng,
	})
	expectStatus(e.t, r, http.StatusOK, "set location "+name)
	r = e.do(http.MethodPut, "/profile/me/preferences", s.Access, map[string]any{
		"interestedIn":  spec.interestedIn,
		"ageMin":        18,
		"ageMax":        60,
		"maxDistanceKm": 10,
	})
	expectStatus(e.t, r, http.StatusOK, "set preferences "+name)
	r = e.upload(s.Access, pngBytes(e.t, 240, 240, uint8(e.counter)), "photo.png")
	expectStatus(e.t, r, http.StatusCreated, "upload photo "+name)
	p := decode[ownProfile](e.t, e.do(http.MethodGet, "/profile/me", s.Access, nil))
	if !p.Complete {
		e.t.Fatalf("profile %s should be complete, missing=%v", name, p.Missing)
	}
	return s
}

func woman(offset float64) profileSpec {
	return profileSpec{gender: "woman", interestedIn: []string{"man"}, offset: offset}
}

func man(offset float64) profileSpec {
	return profileSpec{gender: "man", interestedIn: []string{"woman"}, offset: offset}
}

func (e *testEnv) feed(s session) []string {
	e.t.Helper()
	r := e.do(http.MethodGet, "/discovery?limit=30", s.Access, nil)
	expectStatus(e.t, r, http.StatusOK, "discovery for "+s.Name)
	f := decode[feedResp](e.t, r)
	ids := make([]string, 0, len(f.Profiles))
	for _, c := range f.Profiles {
		ids = append(ids, c.UserID)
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

func (e *testEnv) swipe(s session, target, direction string) response {
	e.t.Helper()
	return e.do(http.MethodPost, "/swipes", s.Access, map[string]string{"targetUserId": target, "direction": direction})
}

// match makes a and b like each other and returns the match id.
func (e *testEnv) match(a, b session) string {
	e.t.Helper()
	r := e.swipe(a, b.ID, "like")
	expectStatus(e.t, r, http.StatusOK, "first like")
	if decode[swipeResp](e.t, r).Matched {
		e.t.Fatalf("first like must not match: %s", r)
	}
	r = e.swipe(b, a.ID, "like")
	expectStatus(e.t, r, http.StatusOK, "second like")
	sr := decode[swipeResp](e.t, r)
	if !sr.Matched || sr.Match == nil || sr.Match.ID == "" {
		e.t.Fatalf("reciprocal like must match: %s", r)
	}
	return sr.Match.ID
}

func (e *testEnv) matches(s session) matchesResp {
	e.t.Helper()
	r := e.do(http.MethodGet, "/matches", s.Access, nil)
	expectStatus(e.t, r, http.StatusOK, "list matches")
	return decode[matchesResp](e.t, r)
}

func findMatch(list matchesResp, id string) (matchSummary, bool) {
	for _, m := range list.Matches {
		if m.ID == id {
			return m, true
		}
	}
	return matchSummary{}, false
}

func (e *testEnv) badges(s session) badges {
	e.t.Helper()
	r := e.do(http.MethodGet, "/badges", s.Access, nil)
	expectStatus(e.t, r, http.StatusOK, "badges")
	return decode[badges](e.t, r)
}

func (e *testEnv) messages(s session, matchID string) response {
	e.t.Helper()
	return e.do(http.MethodGet, "/matches/"+matchID+"/messages", s.Access, nil)
}

func (e *testEnv) sendMessage(s session, matchID, body string) response {
	e.t.Helper()
	return e.do(http.MethodPost, "/matches/"+matchID+"/messages", s.Access, map[string]string{"body": body})
}

func (e *testEnv) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatalf("count query failed: %v", err)
	}
	return n
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestIntegrationHealth(t *testing.T) {
	e := newEnv(t)
	r := e.do(http.MethodGet, "/health", "", nil)
	expectStatus(t, r, http.StatusOK, "health")
	if got := decode[map[string]string](t, r)["status"]; got != "ok" {
		t.Fatalf("expected status ok, got %q", got)
	}
	expectError(t, e.do(http.MethodGet, "/does-not-exist", "", nil), http.StatusNotFound, "not_found", "unknown route")
}

func TestIntegrationAuth(t *testing.T) {
	e := newEnv(t)

	t.Run("register, duplicate, weak password, normalisation", func(t *testing.T) {
		email := e.email("reg")
		r := e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword})
		expectStatus(t, r, http.StatusCreated, "register")
		a := decode[authResp](t, r)
		if a.AccessToken == "" || a.RefreshToken == "" || a.User.Email != email {
			t.Fatalf("unexpected register body: %s", r)
		}
		if cc := r.Header.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("auth response should not be cached, Cache-Control=%q", cc)
		}

		r = e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword})
		expectError(t, r, http.StatusConflict, "email_exists", "duplicate email")

		r = e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": e.email("weak"), "password": "short"})
		expectError(t, r, http.StatusBadRequest, "weak_password", "weak password")
		r = e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": e.email("weak"), "password": "onlyletters"})
		expectError(t, r, http.StatusBadRequest, "weak_password", "password without digit")

		r = e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "not-an-email", "password": testPassword})
		expectError(t, r, http.StatusBadRequest, "invalid_email", "invalid email")

		mixed := e.email("norm")
		r = e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(mixed) + "  ", "password": testPassword})
		expectStatus(t, r, http.StatusCreated, "register with uppercase/spaces")
		if got := decode[authResp](t, r).User.Email; got != mixed {
			t.Fatalf("email not normalised: got %q want %q", got, mixed)
		}
		// Duplicate detection also applies to the normalised form.
		r = e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": mixed, "password": testPassword})
		expectError(t, r, http.StatusConflict, "email_exists", "duplicate of normalised email")
		// Login with a differently-cased address works.
		r = e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": " " + strings.ToUpper(mixed), "password": testPassword})
		expectStatus(t, r, http.StatusOK, "login with uppercase email")
	})

	t.Run("login, me, wrong password", func(t *testing.T) {
		s := e.register("login")
		r := e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": testPassword})
		expectStatus(t, r, http.StatusOK, "login")
		a := decode[authResp](t, r)
		if a.User.ID != s.ID || a.AccessToken == "" {
			t.Fatalf("unexpected login body: %s", r)
		}

		r = e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": "WrongPassword1"})
		expectError(t, r, http.StatusUnauthorized, "invalid_credentials", "wrong password")
		r = e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": e.email("ghost"), "password": testPassword})
		expectError(t, r, http.StatusUnauthorized, "invalid_credentials", "unknown email")

		r = e.do(http.MethodGet, "/me", a.AccessToken, nil)
		expectStatus(t, r, http.StatusOK, "/me")
		me := decode[map[string]any](t, r)
		if me["id"] != s.ID || me["email"] != s.Email {
			t.Fatalf("unexpected /me body: %s", r)
		}
		if _, leaked := me["passwordHash"]; leaked {
			t.Fatalf("/me leaks password hash: %s", r)
		}

		expectError(t, e.do(http.MethodGet, "/me", "", nil), http.StatusUnauthorized, "unauthorized", "/me without token")
		expectError(t, e.do(http.MethodGet, "/me", "garbage.token.value", nil), http.StatusUnauthorized, "unauthorized", "/me with garbage token")
	})

	t.Run("refresh rotation", func(t *testing.T) {
		s := e.register("refresh")
		r := e.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": s.Refresh})
		expectStatus(t, r, http.StatusOK, "refresh")
		next := decode[authResp](t, r)
		if next.RefreshToken == "" || next.RefreshToken == s.Refresh || next.AccessToken == "" {
			t.Fatalf("refresh did not rotate tokens: %s", r)
		}
		expectStatus(t, e.do(http.MethodGet, "/me", next.AccessToken, nil), http.StatusOK, "/me with refreshed access")

		r = e.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": s.Refresh})
		expectError(t, r, http.StatusUnauthorized, "invalid_refresh_token", "reuse of rotated refresh token")

		r = e.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": next.RefreshToken})
		expectStatus(t, r, http.StatusOK, "refresh with rotated token")
	})

	t.Run("logout revokes access token immediately", func(t *testing.T) {
		s := e.register("logout")
		expectStatus(t, e.do(http.MethodGet, "/me", s.Access, nil), http.StatusOK, "/me before logout")
		r := e.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": s.Refresh})
		expectStatus(t, r, http.StatusNoContent, "logout")
		expectError(t, e.do(http.MethodGet, "/me", s.Access, nil), http.StatusUnauthorized, "unauthorized", "/me after logout")
		r = e.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": s.Refresh})
		expectError(t, r, http.StatusUnauthorized, "invalid_refresh_token", "refresh after logout")
		r = e.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": s.Refresh})
		expectError(t, r, http.StatusUnauthorized, "invalid_refresh_token", "double logout")
	})

	t.Run("password reset", func(t *testing.T) {
		s := e.register("reset")
		second := e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": testPassword})
		expectStatus(t, second, http.StatusOK, "second session")
		secondSession := decode[authResp](t, second)

		// Unknown addresses get the same answer and no mail.
		r := e.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": e.email("nobody")})
		expectStatus(t, r, http.StatusAccepted, "forgot unknown email")

		r = e.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": strings.ToUpper(s.Email)})
		expectStatus(t, r, http.StatusAccepted, "forgot")
		mail, ok := e.mail.last(s.Email)
		if !ok {
			t.Fatalf("no reset mail captured for %s", s.Email)
		}
		m := regexp.MustCompile(`Lueur : ([ABCDEFGHJKLMNPQRSTUVWXYZ23456789]{8})\b`).FindStringSubmatch(mail.Body)
		if m == nil {
			t.Fatalf("reset code not found in mail body: %q", mail.Body)
		}
		code := m[1]
		wrong := "ZZZZZZZZ"
		if code == wrong {
			wrong = "YYYYYYYY"
		}
		const newPassword = "NewPassword456"

		r = e.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": wrong, "password": newPassword})
		expectError(t, r, http.StatusBadRequest, "invalid_reset_code", "wrong reset code")
		r = e.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": code, "password": "weak"})
		expectError(t, r, http.StatusBadRequest, "weak_password", "weak new password")

		// Codes are case-insensitive and tolerate spaces.
		r = e.do(http.MethodPost, "/auth/password/reset", "", map[string]string{
			"email": s.Email, "code": strings.ToLower(code[:4]) + " " + code[4:], "password": newPassword,
		})
		expectStatus(t, r, http.StatusNoContent, "reset with captured code")

		// The code is single-use.
		r = e.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": s.Email, "code": code, "password": "Another789x"})
		expectError(t, r, http.StatusBadRequest, "invalid_reset_code", "reused reset code")

		expectError(t, e.do(http.MethodGet, "/me", s.Access, nil), http.StatusUnauthorized, "unauthorized", "old session 1 after reset")
		expectError(t, e.do(http.MethodGet, "/me", secondSession.AccessToken, nil), http.StatusUnauthorized, "unauthorized", "old session 2 after reset")
		r = e.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": s.Refresh})
		expectError(t, r, http.StatusUnauthorized, "invalid_refresh_token", "old refresh after reset")

		r = e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": testPassword})
		expectError(t, r, http.StatusUnauthorized, "invalid_credentials", "login with old password")
		r = e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": s.Email, "password": newPassword})
		expectStatus(t, r, http.StatusOK, "login with new password")
	})
}

func TestIntegrationProfileAndPhotos(t *testing.T) {
	e := newEnv(t)
	s := e.register("profile")

	r := e.do(http.MethodGet, "/profile/me", s.Access, nil)
	expectStatus(t, r, http.StatusOK, "own profile")
	p := decode[ownProfile](t, r)
	if p.Complete {
		t.Fatalf("new profile must be incomplete: %s", r)
	}
	for _, field := range []string{"firstName", "birthdate", "gender", "photos"} {
		if !contains(p.Missing, field) {
			t.Errorf("missing list %v should contain %q", p.Missing, field)
		}
	}

	underage := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	expectError(t, e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{"birthdate": underage}),
		http.StatusBadRequest, "underage", "underage birthdate")
	expectError(t, e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{"birthdate": "15/06/1995"}),
		http.StatusBadRequest, "invalid_birthdate", "malformed birthdate")
	expectError(t, e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{"gender": "robot"}),
		http.StatusBadRequest, "invalid_gender", "bad gender")
	expectError(t, e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{"interestIds": []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}}),
		http.StatusBadRequest, "too_many_interests", "11 interests")
	expectError(t, e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{"firstName": "R2D2"}),
		http.StatusBadRequest, "invalid_first_name", "first name with digits")
	expectError(t, e.do(http.MethodPut, "/profile/me/preferences", s.Access, map[string]any{
		"interestedIn": []string{"robots"}, "ageMin": 18, "ageMax": 40, "maxDistanceKm": 10,
	}), http.StatusBadRequest, "invalid_preferences", "bad preferences")
	expectError(t, e.do(http.MethodPut, "/profile/me/location", s.Access, map[string]any{"latitude": 91, "longitude": 0}),
		http.StatusBadRequest, "invalid_location", "bad latitude")

	r = e.do(http.MethodGet, "/interests", s.Access, nil)
	expectStatus(t, r, http.StatusOK, "interests catalog")
	catalog := decode[struct {
		Interests []struct {
			ID int `json:"id"`
		} `json:"interests"`
	}](t, r)
	if len(catalog.Interests) < 3 {
		t.Fatalf("interest catalog too small: %s", r)
	}
	chosen := []int{catalog.Interests[0].ID, catalog.Interests[1].ID, catalog.Interests[2].ID}

	r = e.do(http.MethodPatch, "/profile/me", s.Access, map[string]any{
		"firstName": "  Zoé  ", "birthdate": "1995-06-15", "gender": "woman", "interestIds": chosen,
	})
	expectStatus(t, r, http.StatusOK, "valid patch")
	p = decode[ownProfile](t, r)
	if p.FirstName != "Zoé" || p.Birthdate == nil || *p.Birthdate != "1995-06-15" || p.Gender == nil || *p.Gender != "woman" {
		t.Fatalf("patch not applied: %s", r)
	}
	if len(p.Interests) != 3 {
		t.Fatalf("expected 3 interests, got %d", len(p.Interests))
	}
	if p.Complete || len(p.Missing) != 1 || p.Missing[0] != "photos" {
		t.Fatalf("only photos should be missing, got complete=%v missing=%v", p.Complete, p.Missing)
	}

	expectError(t, e.do(http.MethodGet, "/discovery", s.Access, nil), http.StatusConflict, "profile_incomplete", "discovery before completion")
	expectError(t, e.swipe(s, "00000000-0000-0000-0000-000000000001", "like"), http.StatusConflict, "profile_incomplete", "swipe before completion")

	// Photos.
	expectError(t, e.upload(s.Access, []byte("hello, I am definitely not an image"), "notes.txt"),
		http.StatusUnsupportedMediaType, "unsupported_image", "non-image upload")
	expectError(t, e.upload(s.Access, pngBytes(t, 100, 100, 1), "tiny.png"),
		http.StatusBadRequest, "image_too_small", "too small image")
	expectError(t, e.send(http.MethodPost, "/profile/me/photos", s.Access, "application/json", strings.NewReader("{}")),
		http.StatusBadRequest, "missing_file", "upload without file")

	r = e.upload(s.Access, pngBytes(t, 300, 240, 2), "first.png")
	expectStatus(t, r, http.StatusCreated, "first upload")
	ph := decode[photosResp](t, r)
	if len(ph.Photos) != 1 || ph.Photos[0].Position != 0 || ph.Photos[0].Width != 300 || ph.Photos[0].Height != 240 {
		t.Fatalf("unexpected photos after first upload: %s", r)
	}
	if !strings.HasPrefix(ph.Photos[0].URL, "/media/photos/"+ph.Photos[0].ID+"?") {
		t.Fatalf("photo URL is not a signed media URL: %q", ph.Photos[0].URL)
	}
	p = decode[ownProfile](t, e.do(http.MethodGet, "/profile/me", s.Access, nil))
	if !p.Complete || len(p.Missing) != 0 {
		t.Fatalf("profile should be complete after first photo: missing=%v", p.Missing)
	}
	expectStatus(t, e.do(http.MethodGet, "/discovery", s.Access, nil), http.StatusOK, "discovery after completion")

	expectError(t, e.do(http.MethodDelete, "/profile/me/photos/"+ph.Photos[0].ID, s.Access, nil),
		http.StatusConflict, "last_photo", "delete last photo")
	if n := e.count(`SELECT count(*) FROM photos WHERE user_id = $1`, s.ID); n != 1 {
		t.Fatalf("last photo must still exist, count=%d", n)
	}

	for i := 0; i < 5; i++ {
		r = e.upload(s.Access, pngBytes(t, 220, 220, uint8(10+i)), fmt.Sprintf("p%d.png", i))
		expectStatus(t, r, http.StatusCreated, fmt.Sprintf("upload #%d", i+2))
	}
	ph = decode[photosResp](t, r)
	if len(ph.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(ph.Photos))
	}
	expectError(t, e.upload(s.Access, pngBytes(t, 220, 220, 99), "seventh.png"),
		http.StatusConflict, "too_many_photos", "7th photo")

	// Reorder: reverse the list.
	ids := make([]string, len(ph.Photos))
	for i, photo := range ph.Photos {
		ids[len(ph.Photos)-1-i] = photo.ID
	}
	r = e.do(http.MethodPut, "/profile/me/photos/order", s.Access, map[string]any{"photoIds": ids})
	expectStatus(t, r, http.StatusOK, "reorder")
	reordered := decode[photosResp](t, r)
	for i, photo := range reordered.Photos {
		if photo.ID != ids[i] || photo.Position != i {
			t.Fatalf("reorder mismatch at %d: got %s@%d want %s", i, photo.ID, photo.Position, ids[i])
		}
	}
	expectError(t, e.do(http.MethodPut, "/profile/me/photos/order", s.Access, map[string]any{"photoIds": ids[:5]}),
		http.StatusBadRequest, "invalid_order", "reorder with missing photo")
	dup := append([]string{}, ids[:5]...)
	dup = append(dup, ids[0])
	expectError(t, e.do(http.MethodPut, "/profile/me/photos/order", s.Access, map[string]any{"photoIds": dup}),
		http.StatusBadRequest, "invalid_order", "reorder with duplicate")

	// Delete keeps positions contiguous.
	r = e.do(http.MethodDelete, "/profile/me/photos/"+ids[2], s.Access, nil)
	expectStatus(t, r, http.StatusOK, "delete photo")
	after := decode[photosResp](t, r)
	if len(after.Photos) != 5 {
		t.Fatalf("expected 5 photos after delete, got %d", len(after.Photos))
	}
	for i, photo := range after.Photos {
		if photo.Position != i || photo.ID == ids[2] {
			t.Fatalf("positions not compacted after delete: %+v", after.Photos)
		}
	}

	// Another user's photo cannot be deleted.
	other := e.register("other")
	expectError(t, e.do(http.MethodDelete, "/profile/me/photos/"+ids[0], other.Access, nil),
		http.StatusNotFound, "photo_not_found", "delete someone else's photo")
}

func TestIntegrationDiscoveryAndMatching(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))
	c := e.completeUser("Cyril", profileSpec{gender: "man", interestedIn: []string{"nonbinary"}, offset: 0.02})
	far := e.completeUser("Farid", man(3)) // ~330 km away

	feedA := e.feed(a)
	if !contains(feedA, b.ID) {
		t.Fatalf("A should see B in discovery, got %v", feedA)
	}
	if contains(feedA, c.ID) {
		t.Fatalf("A must not see C (C is only interested in nonbinary), got %v", feedA)
	}
	if contains(feedA, far.ID) {
		t.Fatalf("A must not see a user beyond max distance, got %v", feedA)
	}
	if contains(feedA, a.ID) {
		t.Fatalf("A must not see themself")
	}
	if contains(e.feed(c), a.ID) {
		t.Fatalf("C must not see A (A is a woman, C wants nonbinary)")
	}

	expectError(t, e.swipe(a, a.ID, "like"), http.StatusBadRequest, "self_swipe", "self swipe")
	expectError(t, e.swipe(a, b.ID, "superlike"), http.StatusBadRequest, "invalid_request", "bad direction")

	r := e.swipe(a, b.ID, "like")
	expectStatus(t, r, http.StatusOK, "A likes B")
	if sr := decode[swipeResp](t, r); sr.Matched || sr.Match != nil {
		t.Fatalf("one-sided like must not match: %s", r)
	}
	expectError(t, e.swipe(a, b.ID, "like"), http.StatusConflict, "already_swiped", "A likes B again")
	expectError(t, e.swipe(a, b.ID, "pass"), http.StatusConflict, "already_swiped", "A passes B after like")

	if contains(e.feed(a), b.ID) {
		t.Fatalf("A must no longer see B after swiping")
	}
	if !contains(e.feed(b), a.ID) {
		t.Fatalf("B should still see A before answering")
	}

	r = e.swipe(b, a.ID, "like")
	expectStatus(t, r, http.StatusOK, "B likes A")
	sr := decode[swipeResp](t, r)
	if !sr.Matched || sr.Match == nil || sr.Match.ID == "" {
		t.Fatalf("mutual like must match: %s", r)
	}
	if sr.Match.Profile.UserID != a.ID || sr.Match.Profile.FirstName != "Alice" {
		t.Fatalf("match profile should be A's card: %s", r)
	}
	if contains(e.feed(b), a.ID) {
		t.Fatalf("B must no longer see A after matching")
	}
	if n := e.count(`SELECT count(*) FROM matches WHERE id = $1 AND ended_at IS NULL`, sr.Match.ID); n != 1 {
		t.Fatalf("match row missing")
	}

	// Pass hides a profile.
	d := e.completeUser("Damien", man(0.03))
	if !contains(e.feed(a), d.ID) {
		t.Fatalf("A should see D")
	}
	r = e.swipe(a, d.ID, "pass")
	expectStatus(t, r, http.StatusOK, "A passes D")
	if decode[swipeResp](t, r).Matched {
		t.Fatalf("pass must not match")
	}
	if contains(e.feed(a), d.ID) {
		t.Fatalf("A must not see D after passing")
	}
	// D liking A after A passed does not create a match.
	r = e.swipe(d, a.ID, "like")
	expectStatus(t, r, http.StatusOK, "D likes A")
	if decode[swipeResp](t, r).Matched {
		t.Fatalf("like after a pass must not match")
	}

	// Concurrent mutual likes create exactly one match.
	for round := 0; round < 3; round++ {
		f := e.completeUser(fmt.Sprintf("Fanny%c", 'a'+round), woman(0.04))
		g := e.completeUser(fmt.Sprintf("Gael%c", 'a'+round), man(0.05))
		type result struct {
			status  int
			matched bool
			body    string
		}
		results := make([]result, 2)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i, pair := range [][2]session{{f, g}, {g, f}} {
			wg.Add(1)
			go func(i int, from, to session) {
				defer wg.Done()
				<-start
				payload, _ := json.Marshal(map[string]string{"targetUserId": to.ID, "direction": "like"})
				req, _ := http.NewRequest(http.MethodPost, e.srv.URL+"/swipes", bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+from.Access)
				res, err := e.srv.Client().Do(req)
				if err != nil {
					results[i] = result{body: err.Error()}
					return
				}
				defer res.Body.Close()
				raw, _ := io.ReadAll(res.Body)
				var sr swipeResp
				_ = json.Unmarshal(raw, &sr)
				results[i] = result{status: res.StatusCode, matched: sr.Matched, body: string(raw)}
			}(i, pair[0], pair[1])
		}
		close(start)
		wg.Wait()
		matchedCount := 0
		for _, res := range results {
			if res.status != http.StatusOK {
				t.Fatalf("concurrent swipe failed: %d %s", res.status, res.body)
			}
			if res.matched {
				matchedCount++
			}
		}
		if matchedCount != 1 {
			t.Fatalf("round %d: exactly one concurrent swipe should report matched=true, got %d (%+v)", round, matchedCount, results)
		}
		n := e.count(`SELECT count(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)`, f.ID, g.ID)
		if n != 1 {
			t.Fatalf("round %d: expected exactly 1 match row, got %d", round, n)
		}
		if n := e.count(`SELECT count(*) FROM conversation_participants cp JOIN matches m ON m.id = cp.conversation_id
			WHERE m.user_a_id = LEAST($1::uuid, $2::uuid) AND m.user_b_id = GREATEST($1::uuid, $2::uuid)`, f.ID, g.ID); n != 2 {
			t.Fatalf("round %d: expected 2 conversation participants, got %d", round, n)
		}
	}
}

func TestIntegrationChatAndPermissions(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))
	c := e.completeUser("Cyril", man(0.02))
	matchID := e.match(a, b)

	ms := e.matches(a)
	sum, ok := findMatch(ms, matchID)
	if !ok {
		t.Fatalf("A's matches should contain %s: %+v", matchID, ms)
	}
	if sum.Peer.UserID != b.ID || sum.Peer.FirstName != "Bruno" || sum.LastMessage != nil || sum.UnreadCount != 0 {
		t.Fatalf("unexpected summary for A: %+v", sum)
	}
	if sum.Peer.PhotoURL == nil || !strings.HasPrefix(*sum.Peer.PhotoURL, "/media/photos/") {
		t.Fatalf("peer photo URL missing: %+v", sum.Peer)
	}
	if sum, _ := findMatch(e.matches(b), matchID); sum.Peer.FirstName != "Alice" {
		t.Fatalf("B should see Alice as peer, got %+v", sum)
	}
	r := e.do(http.MethodGet, "/matches/"+matchID, a.Access, nil)
	expectStatus(t, r, http.StatusOK, "match detail")
	if got := decode[struct {
		Profile card `json:"profile"`
	}](t, r).Profile.UserID; got != b.ID {
		t.Fatalf("match detail should show B, got %q", got)
	}

	r = e.sendMessage(a, matchID, "  Bonjour Bruno !  ")
	expectStatus(t, r, http.StatusCreated, "A sends message")
	msg := decode[message](t, r)
	if msg.Body != "Bonjour Bruno !" || msg.SenderID != a.ID || msg.MatchID != matchID || msg.ID == "" {
		t.Fatalf("unexpected message: %s", r)
	}

	if bg := e.badges(b); bg.UnreadConversations != 1 {
		t.Fatalf("B should have 1 unread conversation, got %+v", bg)
	}
	if bg := e.badges(a); bg.UnreadConversations != 0 {
		t.Fatalf("the sender must not have unread conversations, got %+v", bg)
	}
	sumB, _ := findMatch(e.matches(b), matchID)
	if sumB.UnreadCount != 1 || sumB.LastMessage == nil || sumB.LastMessage.Body != "Bonjour Bruno !" || sumB.LastMessage.SenderID != a.ID {
		t.Fatalf("B's summary should show 1 unread + last message: %+v", sumB)
	}

	r = e.messages(a, matchID)
	expectStatus(t, r, http.StatusOK, "A reads messages")
	list := decode[messagesResp](t, r)
	if len(list.Messages) != 1 || list.Messages[0].Read {
		t.Fatalf("message should exist and be unread by B: %s", r)
	}

	r = e.do(http.MethodPost, "/matches/"+matchID+"/read", b.Access, nil)
	expectStatus(t, r, http.StatusOK, "B marks read")
	if rr := decode[map[string]any](t, r); rr["readerId"] != b.ID || rr["matchId"] != matchID {
		t.Fatalf("unexpected read receipt: %s", r)
	}
	list = decode[messagesResp](t, e.messages(a, matchID))
	if len(list.Messages) != 1 || !list.Messages[0].Read {
		t.Fatalf("sender should now see read=true: %+v", list)
	}
	if bg := e.badges(b); bg.UnreadConversations != 0 {
		t.Fatalf("B should have no unread conversation after reading, got %+v", bg)
	}
	if sumB, _ := findMatch(e.matches(b), matchID); sumB.UnreadCount != 0 {
		t.Fatalf("B unread count should be 0, got %d", sumB.UnreadCount)
	}

	// A third user cannot access the conversation.
	expectError(t, e.messages(c, matchID), http.StatusNotFound, "match_not_found", "third user reads")
	expectError(t, e.sendMessage(c, matchID, "intrusion"), http.StatusNotFound, "match_not_found", "third user sends")
	expectError(t, e.do(http.MethodGet, "/matches/"+matchID, c.Access, nil), http.StatusNotFound, "match_not_found", "third user match detail")
	expectError(t, e.do(http.MethodPost, "/matches/"+matchID+"/read", c.Access, nil), http.StatusNotFound, "match_not_found", "third user marks read")
	expectError(t, e.do(http.MethodDelete, "/matches/"+matchID+"/messages", c.Access, nil), http.StatusNotFound, "match_not_found", "third user clears")
	expectError(t, e.do(http.MethodDelete, "/matches/"+matchID, c.Access, nil), http.StatusNotFound, "match_not_found", "third user unmatches")
	if n := e.count(`SELECT count(*) FROM messages WHERE conversation_id = $1`, matchID); n != 1 {
		t.Fatalf("third user must not have inserted messages, count=%d", n)
	}
	expectError(t, e.messages(a, "not-a-uuid"), http.StatusBadRequest, "invalid_id", "malformed match id")

	expectError(t, e.sendMessage(a, matchID, "   \n\t "), http.StatusBadRequest, "empty_message", "empty message")
	expectError(t, e.sendMessage(a, matchID, strings.Repeat("a", 2001)), http.StatusBadRequest, "message_too_long", "too long message")

	r = e.sendMessage(b, matchID, "Salut Alice")
	expectStatus(t, r, http.StatusCreated, "B replies")

	// Clearing hides history for the clearer only.
	expectStatus(t, e.do(http.MethodDelete, "/matches/"+matchID+"/messages", a.Access, nil), http.StatusNoContent, "A clears")
	if list := decode[messagesResp](t, e.messages(a, matchID)); len(list.Messages) != 0 {
		t.Fatalf("A should see an empty history after clearing, got %+v", list.Messages)
	}
	if list := decode[messagesResp](t, e.messages(b, matchID)); len(list.Messages) != 2 {
		t.Fatalf("B should still see 2 messages, got %+v", list.Messages)
	}
	if sum, _ := findMatch(e.matches(a), matchID); sum.LastMessage != nil || sum.UnreadCount != 0 {
		t.Fatalf("A's summary should be empty after clearing: %+v", sum)
	}
	expectStatus(t, e.sendMessage(b, matchID, "Toujours là ?"), http.StatusCreated, "B sends after clear")
	if list := decode[messagesResp](t, e.messages(a, matchID)); len(list.Messages) != 1 || list.Messages[0].Body != "Toujours là ?" {
		t.Fatalf("A should only see messages after the clear, got %+v", list.Messages)
	}

	// Unmatch closes the conversation for both.
	expectStatus(t, e.do(http.MethodDelete, "/matches/"+matchID, a.Access, nil), http.StatusNoContent, "unmatch")
	expectError(t, e.messages(a, matchID), http.StatusNotFound, "match_not_found", "A reads after unmatch")
	expectError(t, e.messages(b, matchID), http.StatusNotFound, "match_not_found", "B reads after unmatch")
	expectError(t, e.sendMessage(b, matchID, "hello?"), http.StatusNotFound, "match_not_found", "B sends after unmatch")
	if _, ok := findMatch(e.matches(b), matchID); ok {
		t.Fatalf("unmatched conversation must disappear from B's list")
	}
	if bg := e.badges(a); bg.UnreadConversations != 0 {
		t.Fatalf("ended conversations must not count as unread: %+v", bg)
	}
	if contains(e.feed(a), b.ID) || contains(e.feed(b), a.ID) {
		t.Fatalf("unmatched users must not reappear in discovery")
	}
}

func dialRealtime(e *testEnv, ticket string) (*websocket.Conn, *http.Response, error) {
	wsURL := "ws" + strings.TrimPrefix(e.srv.URL, "http") + "/realtime?ticket=" + url.QueryEscape(ticket)
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	return dialer.Dial(wsURL, nil)
}

func TestIntegrationRealtime(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))
	matchID := e.match(a, b)

	r := e.do(http.MethodPost, "/realtime/ticket", a.Access, nil)
	expectStatus(t, r, http.StatusOK, "ticket")
	tk := decode[struct {
		Ticket    string `json:"ticket"`
		ExpiresIn int    `json:"expiresIn"`
	}](t, r)
	if tk.Ticket == "" || tk.ExpiresIn <= 0 || tk.ExpiresIn > 300 {
		t.Fatalf("unexpected ticket response: %s", r)
	}
	expectError(t, e.do(http.MethodPost, "/realtime/ticket", "", nil), http.StatusUnauthorized, "unauthorized", "ticket without auth")

	t.Run("ticket is not an access token", func(t *testing.T) {
		expectError(t, e.do(http.MethodGet, "/me", tk.Ticket, nil), http.StatusUnauthorized, "unauthorized", "ticket used as bearer")
	})

	t.Run("access token is not a ticket", func(t *testing.T) {
		conn, res, err := dialRealtime(e, a.Access)
		if err == nil {
			conn.Close()
			t.Fatalf("dial with an access token must fail")
		}
		if res == nil || res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 on dial with access token, got res=%v err=%v", res, err)
		}
		conn, res, err = dialRealtime(e, "")
		if err == nil {
			conn.Close()
			t.Fatalf("dial without ticket must fail")
		}
		if res == nil || res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 on dial without ticket, got res=%v", res)
		}
	})

	t.Run("message.new is pushed", func(t *testing.T) {
		conn, res, err := dialRealtime(e, tk.Ticket)
		if err != nil {
			status := 0
			if res != nil {
				status = res.StatusCode
			}
			t.Fatalf("dial realtime: %v (status %d)", err, status)
		}
		defer conn.Close()

		events := make(chan map[string]any, 32)
		go func() {
			defer close(events)
			for {
				_, raw, err := conn.ReadMessage()
				if err != nil {
					return
				}
				var ev map[string]any
				if json.Unmarshal(raw, &ev) == nil {
					events <- ev
				}
			}
		}()

		// The socket registers with the hub right after the upgrade; resend a
		// few times so a registration race cannot make the test flaky.
		deadline := time.After(8 * time.Second)
		ticker := time.NewTicker(1500 * time.Millisecond)
		defer ticker.Stop()
		sent := 0
		sendOne := func() {
			sent++
			body := fmt.Sprintf("ping realtime %d", sent)
			expectStatus(t, e.sendMessage(b, matchID, body), http.StatusCreated, "B sends message")
		}
		time.Sleep(100 * time.Millisecond)
		sendOne()
		for {
			select {
			case ev, ok := <-events:
				if !ok {
					t.Fatalf("websocket closed before receiving message.new")
				}
				if ev["type"] != "message.new" {
					continue
				}
				data, _ := ev["data"].(map[string]any)
				if data["matchId"] != matchID || data["senderId"] != b.ID || !strings.HasPrefix(fmt.Sprint(data["body"]), "ping realtime") {
					t.Fatalf("unexpected message.new payload: %+v", ev)
				}
				return
			case <-ticker.C:
				if sent < 4 {
					sendOne()
				}
			case <-deadline:
				t.Fatalf("no message.new event received within timeout")
			}
		}
	})

	t.Run("revoked session cannot connect", func(t *testing.T) {
		r := e.do(http.MethodPost, "/realtime/ticket", b.Access, nil)
		expectStatus(t, r, http.StatusOK, "B ticket")
		ticket := decode[map[string]any](t, r)["ticket"].(string)
		expectStatus(t, e.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": b.Refresh}), http.StatusNoContent, "B logout")
		conn, res, err := dialRealtime(e, ticket)
		if err == nil {
			conn.Close()
			t.Fatalf("ticket of a revoked session must be rejected")
		}
		if res == nil || res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got res=%v err=%v", res, err)
		}
	})
}

func TestIntegrationSafety(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))
	d := e.completeUser("Damien", man(0.02))
	rep := e.completeUser("Remi", man(0.03))
	matchID := e.match(a, b)

	t.Run("block ends the match", func(t *testing.T) {
		expectStatus(t, e.messages(b, matchID), http.StatusOK, "messages before block")
		expectStatus(t, e.do(http.MethodPost, "/blocks", a.Access, map[string]string{"userId": b.ID}), http.StatusNoContent, "A blocks B")
		expectError(t, e.messages(a, matchID), http.StatusNotFound, "match_not_found", "A messages after block")
		expectError(t, e.messages(b, matchID), http.StatusNotFound, "match_not_found", "B messages after block")
		expectError(t, e.sendMessage(b, matchID, "hey"), http.StatusNotFound, "match_not_found", "B sends after block")
		if _, ok := findMatch(e.matches(b), matchID); ok {
			t.Fatalf("blocked match must disappear from B's list")
		}
		expectError(t, e.do(http.MethodGet, "/profiles/"+b.ID, a.Access, nil), http.StatusNotFound, "profile_not_found", "A views blocked B")
		expectError(t, e.do(http.MethodGet, "/profiles/"+a.ID, b.Access, nil), http.StatusNotFound, "profile_not_found", "B views blocker A")
		// Blocking twice is idempotent.
		expectStatus(t, e.do(http.MethodPost, "/blocks", a.Access, map[string]string{"userId": b.ID}), http.StatusNoContent, "block twice")
	})

	t.Run("block hides both ways in discovery", func(t *testing.T) {
		if !contains(e.feed(a), d.ID) || !contains(e.feed(d), a.ID) {
			t.Fatalf("A and D should see each other before blocking")
		}
		expectStatus(t, e.do(http.MethodGet, "/profiles/"+d.ID, a.Access, nil), http.StatusOK, "A views D before block")
		expectStatus(t, e.do(http.MethodPost, "/blocks", d.Access, map[string]string{"userId": a.ID}), http.StatusNoContent, "D blocks A")
		if contains(e.feed(a), d.ID) {
			t.Fatalf("A must not see D after D blocked A")
		}
		if contains(e.feed(d), a.ID) {
			t.Fatalf("D must not see A after blocking A")
		}
		expectError(t, e.do(http.MethodGet, "/profiles/"+d.ID, a.Access, nil), http.StatusNotFound, "profile_not_found", "A views D after block")
		expectError(t, e.do(http.MethodGet, "/profiles/"+a.ID, d.Access, nil), http.StatusNotFound, "profile_not_found", "D views A after block")
		expectError(t, e.swipe(a, d.ID, "like"), http.StatusNotFound, "profile_not_found", "A swipes blocker D")
	})

	t.Run("list and unblock", func(t *testing.T) {
		r := e.do(http.MethodGet, "/blocks", a.Access, nil)
		expectStatus(t, r, http.StatusOK, "list blocks")
		blocks := decode[struct {
			Blocks []struct {
				UserID    string `json:"userId"`
				FirstName string `json:"firstName"`
			} `json:"blocks"`
		}](t, r)
		if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != b.ID || blocks.Blocks[0].FirstName != "Bruno" {
			t.Fatalf("A should have exactly B blocked: %s", r)
		}
		expectStatus(t, e.do(http.MethodDelete, "/blocks/"+b.ID, a.Access, nil), http.StatusNoContent, "unblock B")
		expectStatus(t, e.do(http.MethodDelete, "/blocks/"+a.ID, d.Access, nil), http.StatusNoContent, "D unblocks A")
		r = e.do(http.MethodGet, "/blocks", a.Access, nil)
		expectStatus(t, r, http.StatusOK, "list blocks after unblock")
		if !strings.Contains(string(r.Body), `"blocks":[]`) {
			t.Fatalf("block list should be an empty array: %s", r)
		}
		// Unblocking does not resurrect the ended match.
		expectError(t, e.messages(a, matchID), http.StatusNotFound, "match_not_found", "messages after unblock")
		expectError(t, e.do(http.MethodPost, "/blocks", a.Access, map[string]string{"userId": a.ID}), http.StatusBadRequest, "self_action", "self block")
		expectError(t, e.do(http.MethodPost, "/blocks", a.Access, map[string]string{"userId": "00000000-0000-0000-0000-000000000000"}),
			http.StatusNotFound, "user_not_found", "block unknown user")
	})

	t.Run("report", func(t *testing.T) {
		expectError(t, e.do(http.MethodPost, "/reports", a.Access, map[string]string{"userId": rep.ID, "reason": "boring"}),
			http.StatusBadRequest, "invalid_reason", "invalid reason")
		expectError(t, e.do(http.MethodPost, "/reports", a.Access, map[string]string{"userId": a.ID, "reason": "spam"}),
			http.StatusBadRequest, "self_action", "self report")
		if !contains(e.feed(a), rep.ID) {
			t.Fatalf("A should see the reported user before reporting")
		}
		r := e.do(http.MethodPost, "/reports", a.Access, map[string]string{"userId": rep.ID, "reason": "fake_profile", "details": "photos volées"})
		expectStatus(t, r, http.StatusAccepted, "valid report")
		if n := e.count(`SELECT count(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2 AND reason = 'fake_profile' AND status = 'open'`, a.ID, rep.ID); n != 1 {
			t.Fatalf("expected 1 open report, got %d", n)
		}
		r = e.do(http.MethodGet, "/blocks", a.Access, nil)
		if !strings.Contains(string(r.Body), rep.ID) {
			t.Fatalf("reporting should also block the reported user: %s", r)
		}
		if contains(e.feed(a), rep.ID) || contains(e.feed(rep), a.ID) {
			t.Fatalf("reported user must disappear from discovery both ways")
		}
		// Reporting again updates the open report instead of duplicating it.
		expectStatus(t, e.do(http.MethodPost, "/reports", a.Access, map[string]string{"userId": rep.ID, "reason": "spam"}), http.StatusAccepted, "second report")
		if n := e.count(`SELECT count(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2`, a.ID, rep.ID); n != 1 {
			t.Fatalf("expected a single report row, got %d", n)
		}
	})
}

func TestIntegrationNotifications(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))
	matchID := e.match(a, b)

	expectStatus(t, e.sendMessage(b, matchID, "Premier message"), http.StatusCreated, "B message 1")
	expectStatus(t, e.sendMessage(b, matchID, "Second message"), http.StatusCreated, "B message 2")

	r := e.do(http.MethodGet, "/notifications", a.Access, nil)
	expectStatus(t, r, http.StatusOK, "list notifications")
	list := decode[notificationsResp](t, r)
	var matchNotif, msgNotif *notification
	for i := range list.Notifications {
		n := &list.Notifications[i]
		switch n.Type {
		case "match":
			matchNotif = n
		case "message":
			if msgNotif != nil {
				t.Fatalf("unread message notifications must be coalesced per conversation: %s", r)
			}
			msgNotif = n
		}
	}
	if matchNotif == nil || msgNotif == nil || len(list.Notifications) != 2 {
		t.Fatalf("expected one match + one message notification, got %s", r)
	}
	if matchNotif.MatchID == nil || *matchNotif.MatchID != matchID || !strings.Contains(matchNotif.Body, "Bruno") || matchNotif.IsRead {
		t.Fatalf("unexpected match notification: %+v", matchNotif)
	}
	if msgNotif.MatchID == nil || *msgNotif.MatchID != matchID || msgNotif.Body != "Second message" || !strings.Contains(msgNotif.Title, "Bruno") {
		t.Fatalf("unexpected message notification: %+v", msgNotif)
	}
	if bg := e.badges(a); bg.UnreadNotifications != 2 || bg.UnreadConversations != 1 {
		t.Fatalf("expected 2 unread notifications / 1 conversation, got %+v", bg)
	}
	// B got a match notification too (and none for its own messages).
	bl := decode[notificationsResp](t, e.do(http.MethodGet, "/notifications", b.Access, nil))
	if len(bl.Notifications) != 1 || bl.Notifications[0].Type != "match" || !strings.Contains(bl.Notifications[0].Body, "Alice") {
		t.Fatalf("B should only have the match notification: %+v", bl.Notifications)
	}

	// Another user cannot mark A's notification.
	expectError(t, e.do(http.MethodPost, "/notifications/"+matchNotif.ID+"/read", b.Access, nil),
		http.StatusNotFound, "notification_not_found", "mark someone else's notification")

	r = e.do(http.MethodPost, "/notifications/"+matchNotif.ID+"/read", a.Access, nil)
	expectStatus(t, r, http.StatusOK, "mark one read")
	if n := decode[notification](t, r); !n.IsRead || n.ID != matchNotif.ID {
		t.Fatalf("notification should be read: %s", r)
	}
	if bg := e.badges(a); bg.UnreadNotifications != 1 {
		t.Fatalf("expected 1 unread notification, got %+v", bg)
	}

	expectStatus(t, e.do(http.MethodPost, "/notifications/read-all", a.Access, nil), http.StatusNoContent, "read all")
	if bg := e.badges(a); bg.UnreadNotifications != 0 {
		t.Fatalf("expected 0 unread notifications after read-all, got %+v", bg)
	}
	for _, n := range decode[notificationsResp](t, e.do(http.MethodGet, "/notifications", a.Access, nil)).Notifications {
		if !n.IsRead {
			t.Fatalf("all notifications should be read: %+v", n)
		}
	}

	// Reading the conversation clears the conversation badge, and a new
	// message after that creates a fresh unread notification.
	expectStatus(t, e.do(http.MethodPost, "/matches/"+matchID+"/read", a.Access, nil), http.StatusOK, "A reads conversation")
	if bg := e.badges(a); bg.UnreadNotifications != 0 || bg.UnreadConversations != 0 {
		t.Fatalf("expected badges back to 0, got %+v", bg)
	}
	expectStatus(t, e.sendMessage(b, matchID, "Encore moi"), http.StatusCreated, "B message 3")
	if bg := e.badges(a); bg.UnreadNotifications != 1 || bg.UnreadConversations != 1 {
		t.Fatalf("new message should raise badges to 1/1, got %+v", bg)
	}
	expectStatus(t, e.do(http.MethodPost, "/matches/"+matchID+"/read", a.Access, nil), http.StatusOK, "A reads conversation again")
	if bg := e.badges(a); bg.UnreadNotifications != 0 || bg.UnreadConversations != 0 {
		t.Fatalf("reading the conversation should clear its message notification, got %+v", bg)
	}
}

func TestIntegrationAccountDeletion(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))
	matchID := e.match(a, b)
	expectStatus(t, e.sendMessage(a, matchID, "Bientôt partie"), http.StatusCreated, "A message")
	expectStatus(t, e.do(http.MethodPost, "/blocks", a.Access, map[string]string{"userId": e.register("x").ID}), http.StatusNoContent, "A blocks someone")

	expectError(t, e.do(http.MethodDelete, "/me", a.Access, map[string]string{"password": "WrongPassword9"}),
		http.StatusUnauthorized, "invalid_credentials", "delete with wrong password")
	expectStatus(t, e.do(http.MethodGet, "/me", a.Access, nil), http.StatusOK, "still alive after wrong password")

	expectStatus(t, e.do(http.MethodDelete, "/me", a.Access, map[string]string{"password": testPassword}), http.StatusNoContent, "delete account")
	expectError(t, e.do(http.MethodGet, "/me", a.Access, nil), http.StatusUnauthorized, "unauthorized", "/me after deletion")
	expectError(t, e.do(http.MethodPost, "/auth/login", "", map[string]string{"email": a.Email, "password": testPassword}),
		http.StatusUnauthorized, "invalid_credentials", "login after deletion")
	expectError(t, e.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": a.Refresh}),
		http.StatusUnauthorized, "invalid_refresh_token", "refresh after deletion")

	for table, query := range map[string]string{
		"users":                     `SELECT count(*) FROM users WHERE id = $1`,
		"sessions":                  `SELECT count(*) FROM sessions WHERE user_id = $1`,
		"profiles":                  `SELECT count(*) FROM profiles WHERE user_id = $1`,
		"preferences":               `SELECT count(*) FROM preferences WHERE user_id = $1`,
		"photos":                    `SELECT count(*) FROM photos WHERE user_id = $1`,
		"swipes":                    `SELECT count(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1`,
		"matches":                   `SELECT count(*) FROM matches WHERE user_a_id = $1 OR user_b_id = $1`,
		"messages":                  `SELECT count(*) FROM messages WHERE sender_id = $1`,
		"conversation_participants": `SELECT count(*) FROM conversation_participants WHERE user_id = $1`,
		"blocks":                    `SELECT count(*) FROM blocks WHERE blocker_id = $1 OR blocked_id = $1`,
		"notifications":             `SELECT count(*) FROM notifications WHERE user_id = $1`,
	} {
		if n := e.count(query, a.ID); n != 0 {
			t.Errorf("%s still has %d row(s) for the deleted user", table, n)
		}
	}
	if n := e.count(`SELECT count(*) FROM messages WHERE conversation_id = $1`, matchID); n != 0 {
		t.Errorf("conversation messages should be gone, got %d", n)
	}
	if _, ok := findMatch(e.matches(b), matchID); ok {
		t.Fatalf("B must no longer see the deleted user's match")
	}
	expectError(t, e.messages(b, matchID), http.StatusNotFound, "match_not_found", "B reads deleted conversation")
	// The address can be reused.
	r := e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": a.Email, "password": testPassword})
	expectStatus(t, r, http.StatusCreated, "re-register deleted email")
}

func TestIntegrationPhotoAccess(t *testing.T) {
	e := newEnv(t)
	a := e.completeUser("Alice", woman(0))
	b := e.completeUser("Bruno", man(0.01))

	own := decode[ownProfile](t, e.do(http.MethodGet, "/profile/me", a.Access, nil))
	if len(own.Photos) != 1 {
		t.Fatalf("expected one photo, got %d", len(own.Photos))
	}
	signed := own.Photos[0].URL

	r := e.do(http.MethodGet, signed, "", nil)
	expectStatus(t, r, http.StatusOK, "signed media URL")
	if ct := r.Header.Get("Content-Type"); ct != "image/jpeg" {
		t.Fatalf("expected image/jpeg, got %q", ct)
	}
	if !bytes.HasPrefix(r.Body, []byte{0xFF, 0xD8, 0xFF}) {
		t.Fatalf("media body is not a JPEG")
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(r.Body)); err != nil {
		t.Fatalf("media body cannot be decoded: %v", err)
	}

	// B sees A's photo through the public card.
	r = e.do(http.MethodGet, "/profiles/"+a.ID, b.Access, nil)
	expectStatus(t, r, http.StatusOK, "B views A")
	cd := decode[card](t, r)
	if len(cd.Photos) != 1 || cd.Photos[0].ID != own.Photos[0].ID || cd.Age < 18 {
		t.Fatalf("unexpected public card: %s", r)
	}
	for _, leaked := range []string{"email", "birthdate", "latitude", "longitude"} {
		if strings.Contains(string(r.Body), `"`+leaked+`"`) {
			t.Fatalf("public card leaks %q: %s", leaked, r)
		}
	}
	expectStatus(t, e.do(http.MethodGet, cd.Photos[0].URL, "", nil), http.StatusOK, "card photo URL")

	u, err := url.Parse(signed)
	if err != nil {
		t.Fatalf("parse signed URL: %v", err)
	}
	q := u.Query()
	sig := q.Get("sig")
	flipped := []byte(sig)
	if flipped[0] == 'A' {
		flipped[0] = 'B'
	} else {
		flipped[0] = 'A'
	}
	q.Set("sig", string(flipped))
	expectError(t, e.do(http.MethodGet, u.Path+"?"+q.Encode(), "", nil), http.StatusNotFound, "photo_not_found", "tampered signature")

	q = u.Query()
	q.Del("sig")
	expectError(t, e.do(http.MethodGet, u.Path+"?"+q.Encode(), "", nil), http.StatusNotFound, "photo_not_found", "missing signature")

	q = u.Query()
	q.Set("exp", fmt.Sprint(time.Now().Add(240*time.Hour).Unix()))
	expectError(t, e.do(http.MethodGet, u.Path+"?"+q.Encode(), "", nil), http.StatusNotFound, "photo_not_found", "extended expiry")

	q = u.Query()
	expectError(t, e.do(http.MethodGet, "/media/photos/00000000-0000-0000-0000-000000000000?"+q.Encode(), "", nil),
		http.StatusNotFound, "photo_not_found", "signature for another photo id")

	// After deletion of the photo (replaced first so it is not the last one),
	// the old signed URL no longer serves anything.
	expectStatus(t, e.upload(a.Access, pngBytes(t, 210, 210, 77), "second.png"), http.StatusCreated, "second photo")
	expectStatus(t, e.do(http.MethodDelete, "/profile/me/photos/"+own.Photos[0].ID, a.Access, nil), http.StatusOK, "delete first photo")
	expectError(t, e.do(http.MethodGet, signed, "", nil), http.StatusNotFound, "photo_not_found", "signed URL of deleted photo")
}

// Regression: eligibility is mutual (distance included) and enforced on swipes,
// not only on the discovery feed.
func TestIntegrationEligibilityIsMutualAndEnforcedOnSwipe(t *testing.T) {
	e := newEnv(t)
	defer e.cleanup()

	a := e.completeUser("Eliga", woman(0))
	b := e.completeUser("Eligb", man(0.05)) // ~5.5 km away
	r := e.do(http.MethodPut, "/profile/me/preferences", b.Access, map[string]any{
		"interestedIn": []string{"woman"}, "ageMin": 18, "ageMax": 60, "maxDistanceKm": 1,
	})
	expectStatus(t, r, http.StatusOK, "narrow b distance")
	if contains(e.feed(a), b.ID) || contains(e.feed(b), a.ID) {
		t.Fatal("distance preference must be mutual")
	}
	expectError(t, e.swipe(a, b.ID, "like"), http.StatusNotFound, "profile_not_found", "like outside peer distance")

	c := e.completeUser("Eligc", profileSpec{gender: "man", interestedIn: []string{"nonbinary"}, offset: 0.01})
	expectError(t, e.swipe(a, c.ID, "like"), http.StatusNotFound, "profile_not_found", "like incompatible gender")
	expectError(t, e.swipe(c, a.ID, "like"), http.StatusNotFound, "profile_not_found", "reverse incompatible like")
}
