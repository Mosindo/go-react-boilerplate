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
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testJWTSecret = "integration-test-jwt-secret-0123456789"

// captureMailer records outgoing e-mails so tests can read reset codes.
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

var codePattern = regexp.MustCompile(`\b(\d{6})\b`)

func (m *captureMailer) codeFor(t *testing.T, email string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := codePattern.FindStringSubmatch(m.sent[email])
	if match == nil {
		t.Fatalf("no reset code mailed to %s", email)
	}
	return match[1]
}

type testEnv struct {
	t         *testing.T
	router    *gin.Engine
	pool      *pgxpool.Pool
	hub       *realtime.Hub
	mailer    *captureMailer
	uploadDir string
	emails    []string
}

var (
	migrateOnce sync.Once
	migrateErr  error
	emailSeq    atomic.Int64
)

func newTestEnv(t *testing.T) *testEnv {
	return newTestEnvWithLimits(t, 1000)
}

func newTestEnvWithLimits(t *testing.T, limitScale float64) *testEnv {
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
	migrateOnce.Do(func() { migrateErr = db.RunMigrations(context.Background(), pool) })
	if migrateErr != nil {
		pool.Close()
		t.Fatalf("run migrations: %v", migrateErr)
	}

	uploadDir := t.TempDir()
	store, err := storage.NewLocal(uploadDir)
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{t: t, pool: pool, hub: realtime.NewHub(), mailer: &captureMailer{sent: map[string]string{}}, uploadDir: uploadDir}
	env.router, err = newRouter(appDeps{
		pool:       pool,
		jwtSecret:  []byte(testJWTSecret),
		store:      store,
		mailer:     env.mailer,
		hub:        env.hub,
		limitScale: limitScale,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if len(env.emails) > 0 {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, env.emails)
		}
		pool.Close()
	})
	return env
}

type response struct {
	Status int
	Body   []byte
	Header http.Header
}

func (r response) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (env *testEnv) do(method, path string, payload any, token string) response {
	env.t.Helper()
	var body []byte
	if payload != nil {
		var err error
		if body, err = json.Marshal(payload); err != nil {
			env.t.Fatal(err)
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
	env.router.ServeHTTP(rec, req)
	return response{Status: rec.Code, Body: rec.Body.Bytes(), Header: rec.Header()}
}

func (env *testEnv) expect(resp response, status int) response {
	env.t.Helper()
	if resp.Status != status {
		env.t.Fatalf("expected status %d, got %d: %s", status, resp.Status, string(resp.Body))
	}
	return resp
}

func (env *testEnv) upload(method, path, token string, data []byte) response {
	env.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", "photo.png")
	if err != nil {
		env.t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = w.Close()
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)
	return response{Status: rec.Code, Body: rec.Body.Bytes(), Header: rec.Header()}
}

type session struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

func (env *testEnv) newEmail(prefix string) string {
	email := fmt.Sprintf("%s.%d.%d@it.test", prefix, time.Now().UnixNano(), emailSeq.Add(1))
	env.emails = append(env.emails, email)
	return email
}

func (env *testEnv) register(prefix string) session {
	env.t.Helper()
	email := env.newEmail(prefix)
	var s session
	env.expect(env.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": "password123"}, ""), http.StatusCreated).decode(env.t, &s)
	return s
}

type profileInput struct {
	name, birthdate, gender string
	interestedIn            []string
	lat, lng                float64
	interests               []int
}

// onboard registers a user and completes the profile with one photo.
func (env *testEnv) onboard(prefix string, in profileInput) session {
	env.t.Helper()
	s := env.register(prefix)
	env.expect(env.do(http.MethodPut, "/me/profile", map[string]any{
		"firstName": in.name, "birthdate": in.birthdate, "gender": in.gender, "bio": "Hi, I am " + in.name, "city": "Paris",
	}, s.AccessToken), http.StatusOK)
	env.expect(env.do(http.MethodPut, "/me/preferences", map[string]any{
		"interestedIn": in.interestedIn, "ageMin": 18, "ageMax": 99, "maxDistanceKm": 100,
	}, s.AccessToken), http.StatusOK)
	if in.lat != 0 || in.lng != 0 {
		env.expect(env.do(http.MethodPut, "/me/location", map[string]float64{"latitude": in.lat, "longitude": in.lng}, s.AccessToken), http.StatusNoContent)
	}
	if len(in.interests) > 0 {
		env.expect(env.do(http.MethodPut, "/me/interests", map[string]any{"interestIds": in.interests}, s.AccessToken), http.StatusOK)
	}
	env.expect(env.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(env.t, 400, 500)), http.StatusCreated)
	return s
}

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// drain collects realtime event types currently queued for a connection.
func drain(conn *realtime.Conn) []string {
	types := []string{}
	for {
		select {
		case msg := <-conn.Send:
			var ev struct {
				Type string `json:"type"`
			}
			_ = json.Unmarshal(msg, &ev)
			types = append(types, ev.Type)
		default:
			return types
		}
	}
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func candidateIDs(t *testing.T, env *testEnv, token string) []string {
	t.Helper()
	var resp struct {
		Candidates []struct {
			UserID string `json:"userId"`
		} `json:"candidates"`
	}
	env.expect(env.do(http.MethodGet, "/discovery/candidates?limit=30", nil, token), http.StatusOK).decode(t, &resp)
	ids := []string{}
	for _, c := range resp.Candidates {
		ids = append(ids, c.UserID)
	}
	return ids
}

func swipe(env *testEnv, token, target, action string) response {
	return env.do(http.MethodPost, "/discovery/swipes", map[string]string{"targetUserId": target, "action": action}, token)
}

func pathOnly(u string) string {
	return strings.SplitN(u, "?", 2)[0]
}
