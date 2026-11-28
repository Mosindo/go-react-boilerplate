package main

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
	"math/big"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testPassword = "Password123"

// captureMailer records outgoing mail so tests can read recovery codes.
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

var codePattern = regexp.MustCompile(`\b(\d{6})\b`)

func (m *captureMailer) code(t *testing.T, to string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := codePattern.FindStringSubmatch(m.last[to])
	if match == nil {
		t.Fatalf("no recovery code mailed to %s", to)
	}
	return match[1]
}

type testEnv struct {
	t         *testing.T
	pool      *pgxpool.Pool
	router    *gin.Engine
	server    *httptest.Server
	uploadDir string
	mailer    *captureMailer
	hub       *realtime.Hub
	emails    []string
	mu        sync.Mutex
	// Every test gets its own area on the map so discovery pools of
	// different tests never overlap.
	baseLat float64
	baseLng float64
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("integration tests need DATABASE_URL_TEST or DATABASE_URL")
	}
	pool, err := db.Connect(context.Background(), databaseURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := db.RunMigrations(context.Background(), pool); err != nil {
		pool.Close()
		t.Fatalf("migrations: %v", err)
	}
	uploadDir := t.TempDir()
	store, err := storage.NewLocal(uploadDir)
	if err != nil {
		t.Fatal(err)
	}
	secret := []byte("integration-tests-jwt-secret-0123456789")
	env := &testEnv{
		t:         t,
		pool:      pool,
		uploadDir: uploadDir,
		mailer:    &captureMailer{},
		hub:       realtime.NewHub(),
		baseLat:   randomFloat(-50, 50),
		baseLng:   randomFloat(-150, 150),
	}
	env.router = newRouter(deps{
		pool:      pool,
		jwtSecret: secret,
		storage:   store,
		signer:    storage.NewSigner(secret, time.Hour),
		mailer:    env.mailer,
		hub:       env.hub,
		// Run e-mail delivery inline so tests can read the code right away.
		background: func(f func()) { f() },
	})
	env.server = httptest.NewServer(env.router)
	t.Cleanup(func() {
		env.server.Close()
		if len(env.emails) > 0 {
			if _, err := pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, env.emails); err != nil {
				t.Errorf("cleanup: %v", err)
			}
		}
		pool.Close()
	})
	return env
}

func randomFloat(min, max float64) float64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return min + (max-min)*float64(n.Int64())/1_000_000
}

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, target any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, target); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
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
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return response{Status: rec.Code, Body: rec.Body.Bytes()}
}

func (e *testEnv) expect(r response, status int, context string) {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: expected %d, got %d: %s", context, status, r.Status, string(r.Body))
	}
}

func (e *testEnv) upload(method, path, token string, data []byte) response {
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
	return response{Status: rec.Code, Body: rec.Body.Bytes()}
}

func pngBytes(t *testing.T, w, h int, tint uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{tint, uint8(x % 256), uint8(y % 256), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (e *testEnv) uniqueEmail(prefix string) string {
	buf := make([]byte, 6)
	rand.Read(buf)
	email := fmt.Sprintf("%s_%s@braise.test", prefix, hex.EncodeToString(buf))
	e.mu.Lock()
	e.emails = append(e.emails, email)
	e.mu.Unlock()
	return email
}

type authResult struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type member struct {
	ID      string
	Email   string
	Token   string
	Refresh string
}

func (e *testEnv) register(prefix string) member {
	e.t.Helper()
	email := e.uniqueEmail(prefix)
	r := e.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword})
	e.expect(r, http.StatusCreated, "register "+prefix)
	var auth authResult
	r.decode(e.t, &auth)
	return member{ID: auth.User.ID, Email: email, Token: auth.AccessToken, Refresh: auth.RefreshToken}
}

type persona struct {
	Name         string
	Gender       string
	InterestedIn []string
	Birthdate    string
	// Offset from the test's base location, in degrees.
	DLat, DLng  float64
	MaxDistance int
	Interests   []int
}

// createMember registers a user and completes the whole onboarding.
func (e *testEnv) createMember(p persona) member {
	e.t.Helper()
	m := e.register(strings.ToLower(p.Name))
	if p.Birthdate == "" {
		p.Birthdate = "1994-05-12"
	}
	if p.MaxDistance == 0 {
		p.MaxDistance = 50
	}
	if p.Interests == nil {
		p.Interests = []int{}
	}
	e.expect(e.do(http.MethodPatch, "/profile/me", m.Token, map[string]any{
		"firstName": p.Name, "birthdate": p.Birthdate, "gender": p.Gender,
		"bio": "Bonjour, je suis " + p.Name, "interestIds": p.Interests,
	}), http.StatusOK, "profile "+p.Name)
	e.expect(e.do(http.MethodPut, "/profile/me/preferences", m.Token, map[string]any{
		"interestedIn": p.InterestedIn, "ageMin": 18, "ageMax": 99, "maxDistanceKm": p.MaxDistance,
		"showDistance": true, "discoverable": true,
	}), http.StatusOK, "preferences "+p.Name)
	e.expect(e.do(http.MethodPut, "/profile/me/location", m.Token, map[string]float64{
		"latitude": e.baseLat + p.DLat, "longitude": e.baseLng + p.DLng,
	}), http.StatusOK, "location "+p.Name)
	e.expect(e.upload(http.MethodPost, "/profile/me/photos", m.Token, pngBytes(e.t, 400, 500, 10)), http.StatusCreated, "photo "+p.Name)

	var profile struct {
		IsComplete bool `json:"isComplete"`
	}
	e.do(http.MethodGet, "/profile/me", m.Token, nil).decode(e.t, &profile)
	if !profile.IsComplete {
		e.t.Fatalf("%s should have a complete profile", p.Name)
	}
	return m
}

type card struct {
	UserID     string `json:"userId"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	Photos     []struct {
		URL string `json:"url"`
	} `json:"photos"`
	Interests []struct {
		ID     int  `json:"id"`
		Shared bool `json:"shared"`
	} `json:"interests"`
}

func (e *testEnv) discover(token string) []card {
	e.t.Helper()
	r := e.do(http.MethodGet, "/discovery?limit=30", token, nil)
	e.expect(r, http.StatusOK, "discovery")
	var resp struct {
		Profiles []card `json:"profiles"`
	}
	r.decode(e.t, &resp)
	return resp.Profiles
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
	Matched bool `json:"matched"`
	Match   *struct {
		MatchID        string `json:"matchId"`
		ConversationID string `json:"conversationId"`
		User           struct {
			ID        string `json:"id"`
			FirstName string `json:"firstName"`
		} `json:"user"`
	} `json:"match"`
}

func (e *testEnv) swipe(token, target, action string) (response, swipeResult) {
	e.t.Helper()
	r := e.do(http.MethodPost, "/swipes", token, map[string]string{"targetUserId": target, "action": action})
	var res swipeResult
	if r.Status == http.StatusCreated {
		r.decode(e.t, &res)
	}
	return r, res
}

// match makes a and b like each other and returns the conversation id.
func (e *testEnv) match(a, b member) (matchID, conversationID string) {
	e.t.Helper()
	r, res := e.swipe(a.Token, b.ID, "like")
	e.expect(r, http.StatusCreated, "first like")
	if res.Matched {
		e.t.Fatal("a single like must not create a match")
	}
	r, res = e.swipe(b.Token, a.ID, "like")
	e.expect(r, http.StatusCreated, "second like")
	if !res.Matched || res.Match == nil {
		e.t.Fatalf("mutual like must create a match: %s", string(r.Body))
	}
	return res.Match.MatchID, res.Match.ConversationID
}

type matchesList struct {
	Matches []struct {
		MatchID        string `json:"matchId"`
		ConversationID string `json:"conversationId"`
		UnreadCount    int    `json:"unreadCount"`
		User           struct {
			ID string `json:"id"`
		} `json:"user"`
		LastMessage *struct {
			Body string `json:"body"`
		} `json:"lastMessage"`
	} `json:"matches"`
	NextCursor *string `json:"nextCursor"`
}

func (e *testEnv) matches(token string) matchesList {
	e.t.Helper()
	r := e.do(http.MethodGet, "/matches", token, nil)
	e.expect(r, http.StatusOK, "matches")
	var list matchesList
	r.decode(e.t, &list)
	return list
}

func (e *testEnv) countRows(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatalf("count query: %v", err)
	}
	return n
}
