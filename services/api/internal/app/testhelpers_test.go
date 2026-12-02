package app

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
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testSecret = "integration-0123456789abcdef0123456789"

// captureMailer records e-mails so the password-reset flow can be exercised end to end.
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

var resetCodePattern = regexp.MustCompile(`: ([A-Z0-9]{8})`)

func (m *captureMailer) code(t *testing.T, to string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := resetCodePattern.FindStringSubmatch(m.sent[to])
	if match == nil {
		t.Fatalf("no reset code sent to %s", to)
	}
	return match[1]
}

type testEnv struct {
	t      *testing.T
	pool   *pgxpool.Pool
	server *httptest.Server
	mailer *captureMailer
	store  *storage.LocalStore
	dir    string
}

func newTestEnv(t *testing.T, limits RateLimits) *testEnv {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("integration tests need DATABASE_URL_TEST (a disposable database: it is truncated)")
	}
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, reports CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	dir := t.TempDir()
	store, err := storage.NewLocalStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := &captureMailer{sent: map[string]string{}}
	router, err := NewRouter(Options{
		DB: pool, JWTSecret: []byte(testSecret), Store: store, Mailer: m, Hub: realtime.NewHub(),
		IncludeDemo: true, RateLimits: limits,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	t.Cleanup(func() {
		server.Close()
		pool.Close()
	})
	return &testEnv{t: t, pool: pool, server: server, mailer: m, store: store, dir: dir}
}

func noLimits() RateLimits { return RateLimits{} }

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
}

func (e *testEnv) do(method, path, token string, payload any) response {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.server.URL+path, body)
	if err != nil {
		e.t.Fatal(err)
	}
	if payload != nil {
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
		e.t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return response{Status: res.StatusCode, Body: raw}
}

func (e *testEnv) expect(r response, status int) response {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("expected HTTP %d, got %d: %s", status, r.Status, r.Body)
	}
	return r
}

func (e *testEnv) upload(method, path, token string, data []byte) response {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", "photo.png")
	if err != nil {
		e.t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest(method, e.server.URL+path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	return e.send(req)
}

func testImage(t *testing.T, seed uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 500))
	for y := 0; y < 500; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, color.RGBA{seed, uint8(x), uint8(y), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type member struct {
	ID      string
	Email   string
	Token   string
	Refresh string
}

type authPayload struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID                 string `json:"id"`
		Email              string `json:"email"`
		OnboardingComplete bool   `json:"onboardingComplete"`
	} `json:"user"`
}

var memberSeq int
var memberMu sync.Mutex

func (e *testEnv) register(prefix string) member {
	e.t.Helper()
	memberMu.Lock()
	memberSeq++
	email := fmt.Sprintf("%s-%d-%d@lueur.test", prefix, time.Now().UnixNano(), memberSeq)
	memberMu.Unlock()
	var out authPayload
	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": email, "password": "Motdepasse1"}), 201).decode(e.t, &out)
	return member{ID: out.User.ID, Email: email, Token: out.AccessToken, Refresh: out.RefreshToken}
}

type profileSpec struct {
	Name      string
	Gender    string
	Birthdate string
	Seeking   []string
	Lat, Lng  float64
}

// onboard creates a complete, discoverable member.
func (e *testEnv) onboard(prefix string, spec profileSpec) member {
	e.t.Helper()
	m := e.register(prefix)
	e.expect(e.do("PUT", "/me/profile", m.Token, map[string]any{
		"firstName": spec.Name, "birthdate": spec.Birthdate, "gender": spec.Gender,
		"bio": "Bio de " + spec.Name, "city": "Lyon", "interestIds": []int{1, 4, 25},
	}), 200)
	e.expect(e.do("PUT", "/me/preferences", m.Token, map[string]any{
		"interestedIn": spec.Seeking, "ageMin": 18, "ageMax": 99, "maxDistanceKm": 100,
	}), 200)
	if spec.Lat != 0 {
		e.expect(e.do("PUT", "/me/location", m.Token, map[string]float64{"latitude": spec.Lat, "longitude": spec.Lng}), 204)
	}
	e.expect(e.upload("POST", "/me/photos", m.Token, testImage(e.t, uint8(len(spec.Name)))), 201)
	return m
}
