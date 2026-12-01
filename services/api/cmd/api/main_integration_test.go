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
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// Harness
// ---------------------------------------------------------------------------

type testEnv struct {
	t      *testing.T
	router *gin.Engine
	pool   *pgxpool.Pool
	hub    *realtime.Hub
	mail   *captureMailer
	emails []string
}

type captureMailer struct {
	mu   sync.Mutex
	sent []mailer.Message
}

func (m *captureMailer) Send(_ context.Context, msg mailer.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, msg)
	return nil
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("skip integration tests: DATABASE_URL_TEST or DATABASE_URL must be set")
	}
	pool, err := db.Connect(context.Background(), databaseURL)
	if err != nil {
		t.Skipf("skip integration tests: postgres unavailable (%v)", err)
	}
	if err := db.RunMigrations(context.Background(), pool); err != nil {
		pool.Close()
		t.Fatalf("run migrations: %v", err)
	}
	storage, err := media.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{t: t, pool: pool, hub: realtime.NewHub(), mail: &captureMailer{}}
	env.router = setupRouter(&app{
		dbPool:    pool,
		jwtSecret: []byte("integration-test-secret-value-0123456789"),
		storage:   storage,
		mailer:    env.mail,
		hub:       env.hub,
	})
	t.Cleanup(func() {
		if len(env.emails) > 0 {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, env.emails)
		}
		pool.Close()
	})
	return env
}

type resp struct {
	Status int
	Body   []byte
}

func (r resp) decode(t *testing.T, out any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, out); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (e *testEnv) do(method, path string, payload any, token string) resp {
	e.t.Helper()
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			e.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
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

func (e *testEnv) expect(r resp, status int, what string) {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: expected %d, got %d body=%s", what, status, r.Status, string(r.Body))
	}
}

func (e *testEnv) upload(method, path, token string, data []byte) resp {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", "photo.png")
	if err != nil {
		e.t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = w.Close()
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return resp{Status: rec.Code, Body: rec.Body.Bytes()}
}

var emailSeq int
var emailMu sync.Mutex

func (e *testEnv) newEmail(prefix string) string {
	emailMu.Lock()
	emailSeq++
	n := emailSeq
	emailMu.Unlock()
	email := fmt.Sprintf("%s_%d_%d@accord.test", prefix, time.Now().UnixNano(), n)
	e.emails = append(e.emails, email)
	return email
}

type member struct {
	ID      string
	Email   string
	Token   string
	Refresh string
}

type authBody struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

func (e *testEnv) register(prefix string) member {
	e.t.Helper()
	email := e.newEmail(prefix)
	r := e.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "Password123"}, "")
	e.expect(r, http.StatusCreated, "register")
	var a authBody
	r.decode(e.t, &a)
	return member{ID: a.User.ID, Email: email, Token: a.AccessToken, Refresh: a.RefreshToken}
}

func pngBytes(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// onboard creates a complete, discoverable profile with one photo.
func (e *testEnv) onboard(m member, name, gender string, interestedIn []string, interests []string, lat, lng float64) {
	e.t.Helper()
	r := e.do(http.MethodPut, "/me/profile", map[string]any{
		"firstName":        name,
		"birthdate":        "1994-04-12",
		"gender":           gender,
		"bio":              "Bonjour, je m'appelle " + name,
		"relationshipGoal": "long_term",
		"city":             "Lyon",
		"interests":        interests,
	}, m.Token)
	e.expect(r, http.StatusOK, "upsert profile "+name)
	e.expect(e.do(http.MethodPut, "/me/location", map[string]float64{"latitude": lat, "longitude": lng}, m.Token), http.StatusNoContent, "location")
	e.expect(e.do(http.MethodPut, "/me/preferences", map[string]any{
		"interestedIn": interestedIn, "minAge": 18, "maxAge": 99, "maxDistanceKm": 100,
		"discoverable": true, "showDistance": true,
	}, m.Token), http.StatusOK, "preferences")
	e.expect(e.upload(http.MethodPost, "/me/photos", m.Token, pngBytes(e.t, 300, 400, color.RGBA{200, 90, 70, 255})), http.StatusCreated, "photo upload")
}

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
		Slug string `json:"slug"`
	} `json:"interests"`
}

type matchSummary struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	User           card   `json:"user"`
	UnreadCount    int    `json:"unreadCount"`
	LastMessage    *struct {
		Content string `json:"content"`
	} `json:"lastMessage"`
}

func (e *testEnv) discover(m member) []card {
	e.t.Helper()
	r := e.do(http.MethodGet, "/discovery?limit=30", nil, m.Token)
	e.expect(r, http.StatusOK, "discovery")
	var body struct {
		Profiles []card `json:"profiles"`
	}
	r.decode(e.t, &body)
	return body.Profiles
}

func containsCard(cards []card, userID string) bool {
	for _, c := range cards {
		if c.UserID == userID {
			return true
		}
	}
	return false
}

func (e *testEnv) swipe(m member, target, action string) resp {
	return e.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": target, "action": action}, m.Token)
}

func (e *testEnv) matchUp(a, b member) matchSummary {
	e.t.Helper()
	e.expect(e.swipe(a, b.ID, "like"), http.StatusOK, "first like")
	r := e.swipe(b, a.ID, "like")
	e.expect(r, http.StatusCreated, "mutual like")
	var body struct {
		Matched bool         `json:"matched"`
		Match   matchSummary `json:"match"`
	}
	r.decode(e.t, &body)
	if !body.Matched || body.Match.ConversationID == "" {
		e.t.Fatalf("expected a match, got %s", string(r.Body))
	}
	return body.Match
}

// Unique coordinates per test keep parallel/previous data from interfering.
func uniqueSpot() (float64, float64) {
	n := time.Now().UnixNano()
	return -60 + float64(n%1000)/100, 100 + float64((n/1000)%1000)/100
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestHealthEndpoint(t *testing.T) {
	env := setupEnv(t)
	r := env.do(http.MethodGet, "/health", nil, "")
	env.expect(r, http.StatusOK, "health")
	if !strings.Contains(string(r.Body), `"status":"ok"`) {
		t.Fatalf("unexpected body %s", r.Body)
	}
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	env := setupEnv(t)
	paths := []struct{ method, path string }{
		{http.MethodGet, "/me"},
		{http.MethodGet, "/me/profile"},
		{http.MethodGet, "/discovery"},
		{http.MethodPost, "/swipes"},
		{http.MethodGet, "/matches"},
		{http.MethodGet, "/conversations/3f1c2a4e-1b2c-4d5e-8f90-123456789abc/messages"},
		{http.MethodGet, "/notifications"},
		{http.MethodPost, "/blocks"},
		{http.MethodPost, "/reports"},
		{http.MethodPost, "/realtime/ticket"},
		{http.MethodDelete, "/me"},
	}
	for _, p := range paths {
		env.expect(env.do(p.method, p.path, nil, ""), http.StatusUnauthorized, p.method+" "+p.path)
		env.expect(env.do(p.method, p.path, nil, "not-a-jwt"), http.StatusUnauthorized, p.method+" "+p.path+" bad token")
	}
}

func TestAuthLifecycleAndSessionRevocation(t *testing.T) {
	env := setupEnv(t)
	email := env.newEmail("auth")

	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "short"}, ""), http.StatusBadRequest, "weak password")
	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": "not-an-email", "password": "Password123"}, ""), http.StatusBadRequest, "invalid email")

	r := env.do(http.MethodPost, "/auth/register", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": "Password123"}, "")
	env.expect(r, http.StatusCreated, "register")
	var a authBody
	r.decode(t, &a)
	if a.User.Email != email {
		t.Fatalf("email must be normalised, got %q", a.User.Email)
	}
	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "Password123"}, ""), http.StatusConflict, "duplicate")
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": email, "password": "Wrong12345"}, ""), http.StatusUnauthorized, "bad login")

	login := env.do(http.MethodPost, "/auth/login", map[string]string{"email": email, "password": "Password123"}, "")
	env.expect(login, http.StatusOK, "login")
	var l authBody
	login.decode(t, &l)
	env.expect(env.do(http.MethodGet, "/me", nil, l.AccessToken), http.StatusOK, "me")

	// Logout revokes the session: the access token stops working immediately.
	env.expect(env.do(http.MethodPost, "/auth/logout", map[string]string{"refreshToken": l.RefreshToken}, ""), http.StatusNoContent, "logout")
	env.expect(env.do(http.MethodGet, "/me", nil, l.AccessToken), http.StatusUnauthorized, "me after logout")
	env.expect(env.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": l.RefreshToken}, ""), http.StatusUnauthorized, "refresh after logout")

	// The registration session is independent and still valid; refresh rotates it.
	ref := env.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": a.RefreshToken}, "")
	env.expect(ref, http.StatusOK, "refresh")
	env.expect(env.do(http.MethodPost, "/auth/refresh", map[string]string{"refreshToken": a.RefreshToken}, ""), http.StatusUnauthorized, "refresh token reuse")
}

func TestPasswordRecoveryOverHTTP(t *testing.T) {
	env := setupEnv(t)
	m := env.register("recover")

	env.expect(env.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": "nobody_" + m.Email}, ""), http.StatusAccepted, "forgot unknown")
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": m.Email}, ""), http.StatusAccepted, "forgot")
	env.mail.mu.Lock()
	last := env.mail.sent[len(env.mail.sent)-1]
	env.mail.mu.Unlock()
	if last.To != m.Email {
		t.Fatalf("mail sent to %q", last.To)
	}
	code := ""
	for _, tok := range strings.Fields(last.Body) {
		if len(tok) == 10 && strings.ToUpper(tok) == tok {
			code = tok
		}
	}
	if code == "" {
		t.Fatalf("no code in %q", last.Body)
	}
	env.expect(env.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": m.Email, "code": code, "newPassword": "Brandnew2026"}, ""), http.StatusNoContent, "reset")
	env.expect(env.do(http.MethodGet, "/me", nil, m.Token), http.StatusUnauthorized, "old session revoked")
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": m.Email, "password": "Brandnew2026"}, ""), http.StatusOK, "login new password")
}

func TestProfileValidationAndPrivacy(t *testing.T) {
	env := setupEnv(t)
	m := env.register("profile")

	r := env.do(http.MethodGet, "/me/profile", nil, m.Token)
	env.expect(r, http.StatusOK, "empty profile")
	if !strings.Contains(string(r.Body), `"profile":null`) || !strings.Contains(string(r.Body), `"complete":false`) {
		t.Fatalf("unexpected empty profile %s", r.Body)
	}

	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	r = env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": minor, "gender": "woman"}, m.Token)
	env.expect(r, http.StatusBadRequest, "underage")
	if !strings.Contains(string(r.Body), "underage") {
		t.Fatalf("expected underage code, got %s", r.Body)
	}
	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "woman", "interests": []string{"not-a-real-interest"}}, m.Token), http.StatusBadRequest, "unknown interest")
	env.expect(env.upload(http.MethodPost, "/me/photos", m.Token, pngBytes(t, 300, 300, color.RGBA{1, 2, 3, 255})), http.StatusConflict, "photo before profile")
	env.expect(env.do(http.MethodGet, "/discovery", nil, m.Token), http.StatusConflict, "discovery before profile")

	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "woman", "interests": []string{"hiking", "music"}}, m.Token), http.StatusOK, "create profile")
	// Birthdate is immutable once set.
	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": "2000-01-01", "gender": "woman"}, m.Token), http.StatusOK, "update profile")
	r = env.do(http.MethodGet, "/me/profile", nil, m.Token)
	if !strings.Contains(string(r.Body), `"birthdate":"1990-01-01"`) {
		t.Fatalf("birthdate must not change: %s", r.Body)
	}

	env.expect(env.do(http.MethodPut, "/me/location", map[string]float64{"latitude": 123, "longitude": 2}, m.Token), http.StatusBadRequest, "bad latitude")
	env.expect(env.do(http.MethodPut, "/me/location", map[string]float64{"latitude": 45.764043, "longitude": 4.835659}, m.Token), http.StatusNoContent, "location")
	var lat, lng float64
	if err := env.pool.QueryRow(context.Background(), `SELECT latitude::float8, longitude::float8 FROM profiles WHERE user_id = $1`, m.ID).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 45.76 || lng != 4.84 {
		t.Fatalf("coordinates must be stored coarsened, got %v %v", lat, lng)
	}

	env.expect(env.do(http.MethodPut, "/me/preferences", map[string]any{"interestedIn": []string{"man"}, "minAge": 30, "maxAge": 20, "maxDistanceKm": 10, "discoverable": true, "showDistance": true}, m.Token), http.StatusBadRequest, "inverted ages")
}

func TestPhotoLifecycleAndUploadSecurity(t *testing.T) {
	env := setupEnv(t)
	m := env.register("photos")
	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Noé", "birthdate": "1992-02-02", "gender": "man"}, m.Token), http.StatusOK, "profile")

	env.expect(env.upload(http.MethodPost, "/me/photos", m.Token, []byte("<svg onload=alert(1)>")), http.StatusUnsupportedMediaType, "svg rejected")
	env.expect(env.upload(http.MethodPost, "/me/photos", m.Token, pngBytes(t, 40, 40, color.RGBA{0, 0, 0, 255})), http.StatusBadRequest, "too small")

	type photosBody struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	var last photosBody
	for i := 0; i < 6; i++ {
		r := env.upload(http.MethodPost, "/me/photos", m.Token, pngBytes(t, 260, 300, color.RGBA{uint8(40 * i), 80, 120, 255}))
		env.expect(r, http.StatusCreated, fmt.Sprintf("upload %d", i))
		r.decode(t, &last)
	}
	env.expect(env.upload(http.MethodPost, "/me/photos", m.Token, pngBytes(t, 260, 300, color.RGBA{1, 1, 1, 255})), http.StatusConflict, "7th photo")
	if len(last.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(last.Photos))
	}

	// Signed media URL works without auth header; tampering fails.
	served := env.do(http.MethodGet, last.Photos[0].URL, nil, "")
	env.expect(served, http.StatusOK, "serve photo")
	if !bytes.HasPrefix(served.Body, []byte{0xFF, 0xD8}) {
		t.Fatal("served photo must be a re-encoded JPEG")
	}
	env.expect(env.do(http.MethodGet, strings.Replace(last.Photos[0].URL, "sig=", "sig=00", 1), nil, ""), http.StatusNotFound, "tampered signature")
	env.expect(env.do(http.MethodGet, "/media/photos/"+last.Photos[0].ID, nil, ""), http.StatusNotFound, "unsigned")

	// Reorder: reverse the list; first becomes main photo.
	ids := make([]string, len(last.Photos))
	for i, p := range last.Photos {
		ids[len(ids)-1-i] = p.ID
	}
	r := env.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids}, m.Token)
	env.expect(r, http.StatusOK, "reorder")
	var reordered photosBody
	r.decode(t, &reordered)
	if reordered.Photos[0].ID != ids[0] {
		t.Fatal("reorder did not apply")
	}
	env.expect(env.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids[:2]}, m.Token), http.StatusBadRequest, "partial order")

	// Replace keeps id/position, delete compacts positions.
	env.expect(env.upload(http.MethodPut, "/me/photos/"+ids[0], m.Token, pngBytes(t, 500, 500, color.RGBA{9, 9, 9, 255})), http.StatusOK, "replace")
	r = env.do(http.MethodDelete, "/me/photos/"+ids[1], nil, m.Token)
	env.expect(r, http.StatusOK, "delete")
	var afterDelete photosBody
	r.decode(t, &afterDelete)
	for i, p := range afterDelete.Photos {
		if p.Position != i {
			t.Fatalf("positions must be contiguous: %+v", afterDelete.Photos)
		}
	}

	// Another member cannot touch these photos.
	other := env.register("photos_other")
	env.expect(env.do(http.MethodDelete, "/me/photos/"+ids[0], nil, other.Token), http.StatusNotFound, "foreign delete")

	for _, p := range afterDelete.Photos[1:] {
		env.expect(env.do(http.MethodDelete, "/me/photos/"+p.ID, nil, m.Token), http.StatusOK, "delete extra")
	}
	env.expect(env.do(http.MethodDelete, "/me/photos/"+afterDelete.Photos[0].ID, nil, m.Token), http.StatusConflict, "last photo")
}

func TestDiscoveryLikeMatchChatJourney(t *testing.T) {
	env := setupEnv(t)
	lat, lng := uniqueSpot()

	alice := env.register("alice")
	bob := env.register("bob")
	carol := env.register("carol")
	env.onboard(alice, "Alice", "woman", []string{"man"}, []string{"hiking", "music", "cooking"}, lat, lng)
	env.onboard(bob, "Bob", "man", []string{"woman"}, []string{"hiking", "music"}, lat+0.05, lng)
	env.onboard(carol, "Carol", "woman", []string{"woman"}, []string{"art"}, lat, lng+0.02)

	// Mutual preferences: Alice (woman→man) sees Bob, not Carol (wrong gender
	// for Alice) — and Carol (woman→woman) does not see Bob.
	aliceSees := env.discover(alice)
	if !containsCard(aliceSees, bob.ID) || containsCard(aliceSees, carol.ID) || containsCard(aliceSees, alice.ID) {
		t.Fatalf("unexpected discovery for alice: %+v", aliceSees)
	}
	if containsCard(env.discover(carol), bob.ID) {
		t.Fatal("carol must not see bob")
	}
	var bobCard card
	for _, c := range aliceSees {
		if c.UserID == bob.ID {
			bobCard = c
		}
	}
	if bobCard.DistanceKm == nil || *bobCard.DistanceKm < 4 || *bobCard.DistanceKm > 7 {
		t.Fatalf("expected an approximate distance around 5 km, got %v", bobCard.DistanceKm)
	}
	if len(bobCard.Photos) != 1 || len(bobCard.Interests) != 2 || bobCard.Age < 18 {
		t.Fatalf("incomplete card %+v", bobCard)
	}
	raw := env.do(http.MethodGet, "/discovery", nil, alice.Token)
	for _, forbidden := range []string{"latitude", "longitude", "email", "birthdate", "@accord.test"} {
		if strings.Contains(string(raw.Body), forbidden) {
			t.Fatalf("discovery leaks %q: %s", forbidden, raw.Body)
		}
	}

	// Validation & duplicates.
	env.expect(env.swipe(alice, alice.ID, "like"), http.StatusBadRequest, "self like")
	env.expect(env.swipe(alice, bob.ID, "superlike"), http.StatusBadRequest, "bad action")
	env.expect(env.swipe(alice, bob.ID, "like"), http.StatusOK, "like")
	env.expect(env.swipe(alice, bob.ID, "like"), http.StatusConflict, "duplicate like")
	env.expect(env.swipe(alice, bob.ID, "pass"), http.StatusConflict, "pass after like")
	if containsCard(env.discover(alice), bob.ID) {
		t.Fatal("already-liked profiles must not reappear")
	}

	// Match on reciprocal like.
	r := env.swipe(bob, alice.ID, "like")
	env.expect(r, http.StatusCreated, "mutual like")
	var swipe struct {
		Matched bool         `json:"matched"`
		Match   matchSummary `json:"match"`
	}
	r.decode(t, &swipe)
	if !swipe.Matched || swipe.Match.User.UserID != alice.ID {
		t.Fatalf("unexpected swipe response %s", r.Body)
	}
	conv := swipe.Match.ConversationID

	var matchCount int
	if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE (user_low_id = $1 AND user_high_id = $2) OR (user_low_id = $2 AND user_high_id = $1)`, alice.ID, bob.ID).Scan(&matchCount); err != nil {
		t.Fatal(err)
	}
	if matchCount != 1 {
		t.Fatalf("expected exactly one match, got %d", matchCount)
	}

	// Both get a match notification.
	for _, m := range []member{alice, bob} {
		nr := env.do(http.MethodGet, "/notifications", nil, m.Token)
		env.expect(nr, http.StatusOK, "notifications")
		if !strings.Contains(string(nr.Body), `"type":"match"`) || !strings.Contains(string(nr.Body), `"unreadCount":1`) {
			t.Fatalf("expected an unread match notification: %s", nr.Body)
		}
	}
	env.expect(env.do(http.MethodPost, "/notifications/read-all", nil, alice.Token), http.StatusNoContent, "read all")
	nr := env.do(http.MethodGet, "/notifications/unread-count", nil, alice.Token)
	if !strings.Contains(string(nr.Body), `"unreadCount":0`) {
		t.Fatalf("expected zero unread: %s", nr.Body)
	}

	// Chat.
	env.expect(env.do(http.MethodPost, "/conversations/"+conv+"/messages", map[string]string{"content": "   "}, alice.Token), http.StatusBadRequest, "empty message")
	for i := 0; i < 5; i++ {
		env.expect(env.do(http.MethodPost, "/conversations/"+conv+"/messages", map[string]string{"content": fmt.Sprintf("Salut Bob %d", i)}, alice.Token), http.StatusCreated, "send")
	}
	ml := env.do(http.MethodGet, "/matches", nil, bob.Token)
	var bobMatches struct {
		Matches []matchSummary `json:"matches"`
	}
	ml.decode(t, &bobMatches)
	if len(bobMatches.Matches) != 1 || bobMatches.Matches[0].UnreadCount != 5 || bobMatches.Matches[0].LastMessage.Content != "Salut Bob 4" {
		t.Fatalf("unexpected matches for bob: %s", ml.Body)
	}

	type page struct {
		Messages []struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		} `json:"messages"`
		HasMore         bool       `json:"hasMore"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	pr := env.do(http.MethodGet, "/conversations/"+conv+"/messages?limit=3", nil, bob.Token)
	env.expect(pr, http.StatusOK, "page 1")
	var p1 page
	pr.decode(t, &p1)
	if len(p1.Messages) != 3 || !p1.HasMore || p1.Messages[2].Content != "Salut Bob 4" {
		t.Fatalf("unexpected first page %s", pr.Body)
	}
	pr = env.do(http.MethodGet, "/conversations/"+conv+"/messages?limit=3&before="+p1.Messages[0].ID, nil, bob.Token)
	var p2 page
	pr.decode(t, &p2)
	if len(p2.Messages) != 2 || p2.HasMore || p2.Messages[0].Content != "Salut Bob 0" {
		t.Fatalf("unexpected second page %s", pr.Body)
	}

	env.expect(env.do(http.MethodPost, "/conversations/"+conv+"/read", nil, bob.Token), http.StatusOK, "mark read")
	pr = env.do(http.MethodGet, "/conversations/"+conv+"/messages", nil, alice.Token)
	var p3 page
	pr.decode(t, &p3)
	if p3.OtherLastReadAt == nil {
		t.Fatal("alice should see bob's read receipt")
	}

	// Permissions: carol is not part of the conversation.
	env.expect(env.do(http.MethodGet, "/conversations/"+conv+"/messages", nil, carol.Token), http.StatusNotFound, "outsider read")
	env.expect(env.do(http.MethodPost, "/conversations/"+conv+"/messages", map[string]string{"content": "intrusion"}, carol.Token), http.StatusNotFound, "outsider send")
	env.expect(env.do(http.MethodGet, "/matches/"+swipe.Match.ID, nil, carol.Token), http.StatusNotFound, "outsider match")
	env.expect(env.do(http.MethodDelete, "/matches/"+swipe.Match.ID, nil, carol.Token), http.StatusNotFound, "outsider unmatch")

	// Full profile view works for matched members and hides private data.
	pv := env.do(http.MethodGet, "/profiles/"+bob.ID, nil, alice.Token)
	env.expect(pv, http.StatusOK, "view profile")
	if strings.Contains(string(pv.Body), "@accord.test") {
		t.Fatal("profile view must not expose e-mail")
	}

	// Unmatch removes the conversation for both, without resurfacing profiles.
	env.expect(env.do(http.MethodDelete, "/matches/"+swipe.Match.ID, nil, bob.Token), http.StatusNoContent, "unmatch")
	env.expect(env.do(http.MethodGet, "/conversations/"+conv+"/messages", nil, alice.Token), http.StatusNotFound, "conversation gone")
	if containsCard(env.discover(bob), alice.ID) {
		t.Fatal("unmatched profiles must not reappear in discovery")
	}
}

func TestPassesCanBeResetAndBlockHidesEverywhere(t *testing.T) {
	env := setupEnv(t)
	lat, lng := uniqueSpot()
	dan := env.register("dan")
	eve := env.register("eve")
	env.onboard(dan, "Dan", "man", []string{"woman"}, nil, lat, lng)
	env.onboard(eve, "Eve", "woman", []string{"man"}, nil, lat, lng)

	env.expect(env.swipe(dan, eve.ID, "pass"), http.StatusOK, "pass")
	if containsCard(env.discover(dan), eve.ID) {
		t.Fatal("passed profile must be hidden")
	}
	env.expect(env.do(http.MethodDelete, "/swipes/passes", nil, dan.Token), http.StatusOK, "reset passes")
	if !containsCard(env.discover(dan), eve.ID) {
		t.Fatal("passed profile must come back after reset")
	}

	m := env.matchUp(dan, eve)
	env.expect(env.do(http.MethodPost, "/blocks", map[string]string{"userId": dan.ID}, dan.Token), http.StatusBadRequest, "self block")
	env.expect(env.do(http.MethodPost, "/blocks", map[string]string{"userId": eve.ID}, dan.Token), http.StatusNoContent, "block")
	env.expect(env.do(http.MethodGet, "/conversations/"+m.ConversationID+"/messages", nil, eve.Token), http.StatusNotFound, "chat after block")
	env.expect(env.do(http.MethodGet, "/profiles/"+dan.ID, nil, eve.Token), http.StatusNotFound, "blocked profile view")
	env.expect(env.swipe(eve, dan.ID, "like"), http.StatusNotFound, "like blocked")
	ml := env.do(http.MethodGet, "/matches", nil, eve.Token)
	if strings.Contains(string(ml.Body), dan.ID) {
		t.Fatal("match must be gone after block")
	}

	bl := env.do(http.MethodGet, "/blocks", nil, dan.Token)
	if !strings.Contains(string(bl.Body), eve.ID) {
		t.Fatalf("block list should contain eve: %s", bl.Body)
	}
	env.expect(env.do(http.MethodDelete, "/blocks/"+eve.ID, nil, dan.Token), http.StatusNoContent, "unblock")
	env.expect(env.do(http.MethodDelete, "/blocks/"+eve.ID, nil, dan.Token), http.StatusNotFound, "unblock twice")
}

func TestReportCreatesModerationRecordAndBlocks(t *testing.T) {
	env := setupEnv(t)
	lat, lng := uniqueSpot()
	fay := env.register("fay")
	gus := env.register("gus")
	env.onboard(fay, "Fay", "woman", []string{"man"}, nil, lat, lng)
	env.onboard(gus, "Gus", "man", []string{"woman"}, nil, lat, lng)

	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": gus.ID, "reason": "not-a-reason"}, fay.Token), http.StatusBadRequest, "bad reason")
	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": gus.ID, "reason": "harassment", "details": "Messages insistants"}, fay.Token), http.StatusAccepted, "report")
	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": gus.ID, "reason": "spam"}, fay.Token), http.StatusAccepted, "duplicate report is idempotent")

	var reports int
	if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_user_id = $2 AND status = 'open'`, fay.ID, gus.ID).Scan(&reports); err != nil {
		t.Fatal(err)
	}
	if reports != 1 {
		t.Fatalf("expected one open report, got %d", reports)
	}
	if containsCard(env.discover(gus), fay.ID) || containsCard(env.discover(fay), gus.ID) {
		t.Fatal("reporting must block both directions")
	}
}

func TestConcurrentMutualLikesCreateExactlyOneMatch(t *testing.T) {
	env := setupEnv(t)
	lat, lng := uniqueSpot()
	for round := 0; round < 5; round++ {
		a := env.register("race_a")
		b := env.register("race_b")
		env.onboard(a, "Ana", "woman", []string{"man"}, nil, lat, lng)
		env.onboard(b, "Ben", "man", []string{"woman"}, nil, lat, lng)

		var wg sync.WaitGroup
		statuses := make([]int, 2)
		for i, pair := range [][2]member{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to member) {
				defer wg.Done()
				statuses[i] = env.swipe(from, to.ID, "like").Status
			}(i, pair[0], pair[1])
		}
		wg.Wait()

		var n int
		if err := env.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_low_id = LEAST($1::uuid, $2::uuid) AND user_high_id = GREATEST($1::uuid, $2::uuid)`, a.ID, b.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("round %d: expected exactly one match, got %d (statuses %v)", round, n, statuses)
		}
		created := 0
		for _, s := range statuses {
			if s == http.StatusCreated {
				created++
			}
		}
		if created != 1 {
			t.Fatalf("round %d: exactly one swipe should report the match, statuses %v", round, statuses)
		}
	}
}

func TestRealtimeDeliversMessagesToMatchedMember(t *testing.T) {
	env := setupEnv(t)
	lat, lng := uniqueSpot()
	ivy := env.register("ivy")
	jon := env.register("jon")
	env.onboard(ivy, "Ivy", "woman", []string{"man"}, nil, lat, lng)
	env.onboard(jon, "Jon", "man", []string{"woman"}, nil, lat, lng)
	m := env.matchUp(ivy, jon)

	srv := httptest.NewServer(env.router)
	defer srv.Close()

	tr := env.do(http.MethodPost, "/realtime/ticket", nil, jon.Token)
	env.expect(tr, http.StatusOK, "ticket")
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	tr.decode(t, &ticket)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/realtime/ws?ticket=" + ticket.Ticket
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	// Ticket is single-use.
	if _, _, err := websocket.Dial(ctx, wsURL, nil); err == nil {
		t.Fatal("ticket reuse must be refused")
	}

	deadline := time.Now().Add(2 * time.Second)
	for env.hub.ConnectionCount(jon.ID) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	env.expect(env.do(http.MethodPost, "/conversations/"+m.ConversationID+"/messages", map[string]string{"content": "temps réel"}, ivy.Token), http.StatusCreated, "send")

	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var ev struct {
		Type string `json:"type"`
		Data struct {
			Content        string `json:"content"`
			ConversationID string `json:"conversationId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != "message.created" || ev.Data.Content != "temps réel" || ev.Data.ConversationID != m.ConversationID {
		t.Fatalf("unexpected event %s", data)
	}
}

func TestAccountDeletionRemovesDataAndSessions(t *testing.T) {
	env := setupEnv(t)
	lat, lng := uniqueSpot()
	kim := env.register("kim")
	leo := env.register("leo")
	env.onboard(kim, "Kim", "woman", []string{"man"}, []string{"travel"}, lat, lng)
	env.onboard(leo, "Leo", "man", []string{"woman"}, nil, lat, lng)
	m := env.matchUp(kim, leo)
	env.expect(env.do(http.MethodPost, "/conversations/"+m.ConversationID+"/messages", map[string]string{"content": "coucou"}, kim.Token), http.StatusCreated, "send")
	env.expect(env.do(http.MethodPost, "/reports", map[string]string{"userId": leo.ID, "reason": "spam"}, kim.Token), http.StatusAccepted, "report")

	var photoKeys []string
	rows, err := env.pool.Query(context.Background(), `SELECT storage_key FROM photos WHERE user_id = $1`, kim.ID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		photoKeys = append(photoKeys, k)
	}
	rows.Close()
	if len(photoKeys) == 0 {
		t.Fatal("expected stored photos")
	}

	env.expect(env.do(http.MethodDelete, "/me", map[string]string{"password": "WrongPass1"}, kim.Token), http.StatusForbidden, "wrong password")
	env.expect(env.do(http.MethodDelete, "/me", map[string]string{"password": "Password123"}, kim.Token), http.StatusNoContent, "delete account")
	env.expect(env.do(http.MethodGet, "/me", nil, kim.Token), http.StatusUnauthorized, "token after deletion")
	env.expect(env.do(http.MethodPost, "/auth/login", map[string]string{"email": kim.Email, "password": "Password123"}, ""), http.StatusUnauthorized, "login after deletion")

	ctx := context.Background()
	checks := map[string]string{
		"profiles": `SELECT COUNT(*) FROM profiles WHERE user_id = $1`,
		"photos":   `SELECT COUNT(*) FROM photos WHERE user_id = $1`,
		"swipes":   `SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1`,
		"matches":  `SELECT COUNT(*) FROM matches WHERE user_low_id = $1 OR user_high_id = $1`,
		"messages": `SELECT COUNT(*) FROM messages WHERE sender_user_id = $1`,
		"sessions": `SELECT COUNT(*) FROM sessions WHERE user_id = $1`,
	}
	for name, q := range checks {
		var n int
		if err := env.pool.QueryRow(ctx, q, kim.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s rows remain after deletion: %d", name, n)
		}
	}
	var reportsKept int
	if err := env.pool.QueryRow(ctx, `SELECT COUNT(*) FROM reports WHERE reported_user_id = $1 AND reporter_id IS NULL`, leo.ID).Scan(&reportsKept); err != nil {
		t.Fatal(err)
	}
	if reportsKept != 1 {
		t.Fatalf("moderation history must be kept anonymised, got %d", reportsKept)
	}
	ml := env.do(http.MethodGet, "/matches", nil, leo.Token)
	if strings.Contains(string(ml.Body), kim.ID) {
		t.Fatal("deleted member must disappear from matches")
	}
}

func TestAuthRateLimit(t *testing.T) {
	env := setupEnv(t)
	limited := false
	for i := 0; i < 15; i++ {
		r := env.do(http.MethodPost, "/auth/login", map[string]string{"email": "nobody@accord.test", "password": "Password123"}, "")
		if r.Status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("login endpoint must be rate limited")
	}
}

func TestOversizedJSONBodyIsRejected(t *testing.T) {
	env := setupEnv(t)
	big := strings.Repeat("a", 100<<10)
	r := env.do(http.MethodPost, "/auth/login", map[string]string{"email": big + "@accord.test", "password": "Password123"}, "")
	env.expect(r, http.StatusRequestEntityTooLarge, "oversized body")
}
