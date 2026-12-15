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
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The integration suite needs a dedicated, disposable database: it DROPS and
// recreates the public schema. It only runs when DATABASE_URL_TEST is set.

type captureMailer struct {
	mu   sync.Mutex
	msgs []mailer.Message
}

func (m *captureMailer) Send(_ context.Context, msg mailer.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.msgs = append(m.msgs, msg)
	return nil
}

var resetCodePattern = regexp.MustCompile(`[A-Z2-9]{4}-[A-Z2-9]{4}`)

func (m *captureMailer) lastCodeFor(email string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.msgs) - 1; i >= 0; i-- {
		if m.msgs[i].To == email {
			return resetCodePattern.FindString(m.msgs[i].Body)
		}
	}
	return ""
}

type testEnv struct {
	t         *testing.T
	server    *httptest.Server
	pool      *pgxpool.Pool
	mail      *captureMailer
	uploadDir string
	ipCounter atomic.Int64
}

var (
	schemaOnce sync.Once
	schemaErr  error
)

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL_TEST")
	if dbURL == "" {
		t.Skip("integration tests require DATABASE_URL_TEST (a disposable database)")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	schemaOnce.Do(func() {
		if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
			schemaErr = err
			return
		}
		schemaErr = db.RunMigrations(ctx, pool)
	})
	if schemaErr != nil {
		t.Fatalf("prepare schema: %v", schemaErr)
	}

	uploadDir := t.TempDir()
	store, err := storage.NewLocal(uploadDir)
	if err != nil {
		t.Fatal(err)
	}
	mail := &captureMailer{}
	cfg := config.Config{
		Env:            config.EnvTest,
		JWTSecret:      "integration-suite-secret-0123456789abcdef",
		TrustedProxies: []string{"127.0.0.1", "::1"},
	}
	router, err := setupRouter(deps{cfg: cfg, pool: pool, storage: store, mailer: mail, hub: realtime.NewHub()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return &testEnv{t: t, server: srv, pool: pool, mail: mail, uploadDir: uploadDir}
}

type client struct {
	env          *testEnv
	ip           string
	email        string
	password     string
	userID       string
	accessToken  string
	refreshToken string
}

var emailSeq atomic.Int64

func (e *testEnv) anonymous() *client {
	n := e.ipCounter.Add(1)
	return &client{env: e, ip: fmt.Sprintf("10.%d.%d.%d", (n>>16)&255, (n>>8)&255, n&255)}
}

type response struct {
	status int
	body   map[string]any
	raw    []byte
}

func (r response) str(path ...string) string {
	v := r.get(path...)
	s, _ := v.(string)
	return s
}

func (r response) get(path ...string) any {
	var cur any = r.body
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

func (r response) list(path ...string) []any {
	v, _ := r.get(path...).([]any)
	return v
}

func (c *client) do(method, path string, body any) response {
	c.env.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.env.t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.env.server.URL+path, reader)
	if err != nil {
		c.env.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.send(req)
}

func (c *client) send(req *http.Request) response {
	c.env.t.Helper()
	req.Header.Set("X-Forwarded-For", c.ip)
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.env.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := response{status: res.StatusCode, raw: raw}
	if len(raw) > 0 && strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		_ = json.Unmarshal(raw, &out.body)
	}
	return out
}

func (c *client) expect(res response, status int) response {
	c.env.t.Helper()
	if res.status != status {
		c.env.t.Fatalf("expected status %d, got %d: %s", status, res.status, string(res.raw))
	}
	return res
}

func (c *client) applySession(res response) {
	c.accessToken = res.str("accessToken")
	c.refreshToken = res.str("refreshToken")
	c.userID = res.str("user", "id")
}

func (e *testEnv) register(prefix string) *client {
	e.t.Helper()
	c := e.anonymous()
	c.email = fmt.Sprintf("%s.%d.%d@meetsme.test", prefix, time.Now().UnixNano(), emailSeq.Add(1))
	c.password = "Password123"
	res := c.expect(c.do(http.MethodPost, "/auth/register", map[string]string{"email": c.email, "password": c.password}), http.StatusCreated)
	c.applySession(res)
	return c
}

type profileSpec struct {
	name         string
	gender       string
	interestedIn []string
	birthdate    string
	lat, lng     float64
	interests    []int
}

// onboard registers a user with a complete profile (details, preferences,
// one photo and a location).
func (e *testEnv) onboard(spec profileSpec) *client {
	e.t.Helper()
	c := e.register(strings.ToLower(spec.name))
	if spec.birthdate == "" {
		spec.birthdate = "1994-05-12"
	}
	c.expect(c.do(http.MethodPut, "/me/profile", map[string]any{
		"firstName":   spec.name,
		"birthdate":   spec.birthdate,
		"gender":      spec.gender,
		"bio":         "Bonjour, je suis " + spec.name,
		"interestIds": spec.interests,
	}), http.StatusOK)
	c.expect(c.do(http.MethodPut, "/me/preferences", map[string]any{
		"interestedIn":  spec.interestedIn,
		"ageMin":        18,
		"ageMax":        60,
		"maxDistanceKm": 100,
	}), http.StatusOK)
	if spec.lat != 0 || spec.lng != 0 {
		c.expect(c.do(http.MethodPut, "/me/location", map[string]any{"latitude": spec.lat, "longitude": spec.lng}), http.StatusOK)
	}
	c.expect(c.upload("/me/photos", http.MethodPost, pngBytes(e.t, 320, 400)), http.StatusCreated)
	return c
}

func (c *client) upload(path, method string, data []byte) response {
	c.env.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", "photo.png")
	if err != nil {
		c.env.t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = w.Close()
	req, err := http.NewRequest(method, c.env.server.URL+path, &buf)
	if err != nil {
		c.env.t.Fatal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	return c.send(req)
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 150, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func containsUser(items []any, field, userID string) bool {
	for _, item := range items {
		if m, ok := item.(map[string]any); ok && m[field] == userID {
			return true
		}
	}
	return false
}
