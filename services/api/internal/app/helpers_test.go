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
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testSecret = "integration-0123456789abcdef0123456789"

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

var resetCodePattern = regexp.MustCompile(`code de réinitialisation : ([A-Z0-9]+)`)

func (m *captureMailer) code(t *testing.T, to string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := resetCodePattern.FindStringSubmatch(m.last[to])
	if len(match) != 2 {
		t.Fatalf("no reset code captured for %s", to)
	}
	return match[1]
}

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	router  *gin.Engine
	svc     *Services
	mailer  *captureMailer
	store   storage.Storage
	uploads string
}

// setup requires DATABASE_URL_TEST (a dedicated, disposable database: every
// table is truncated) and skips otherwise.
func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("DATABASE_URL_TEST")
	if url == "" {
		t.Skip("integration tests need DATABASE_URL_TEST (a disposable database)")
	}
	gin.SetMode(gin.TestMode)
	if os.Getenv("TEST_VERBOSE_LOGS") == "" {
		log.SetOutput(io.Discard)
		t.Cleanup(func() { log.SetOutput(os.Stderr) })
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, reports, notifications CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	uploads := t.TempDir()
	store, err := storage.NewLocal(uploads)
	if err != nil {
		t.Fatal(err)
	}
	mail := &captureMailer{}
	opts := Options{
		Pool:              pool,
		JWTSecret:         []byte(testSecret),
		Storage:           store,
		Mailer:            mail,
		DisableRateLimits: true,
		BcryptCost:        4,
	}
	svc := NewServices(opts)
	return &env{t: t, pool: pool, router: NewRouter(opts, svc), svc: svc, mailer: mail, store: store, uploads: uploads}
}

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (e *env) do(method, path string, payload any, token string) response {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatal(err)
		}
		body = bytes.NewReader(raw)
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
	return response{Status: rec.Code, Body: rec.Body.Bytes()}
}

func (e *env) expect(res response, status int) response {
	e.t.Helper()
	if res.Status != status {
		e.t.Fatalf("expected status %d, got %d: %s", status, res.Status, string(res.Body))
	}
	return res
}

func (e *env) upload(method, path string, data []byte, token string) response {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", "photo.png")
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
	return response{Status: rec.Code, Body: rec.Body.Bytes()}
}

type session struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type member struct {
	session
	Email    string
	Password string
}

var counter atomic.Int64

func (e *env) register(prefix string) member {
	e.t.Helper()
	email := fmt.Sprintf("%s.%d@test.invalid", prefix, counter.Add(1))
	password := "Password123"
	var s session
	e.expect(e.do("POST", "/auth/register", map[string]string{"email": email, "password": password}, ""), http.StatusCreated).decode(e.t, &s)
	return member{session: s, Email: email, Password: password}
}

type profileSpec struct {
	name, gender string
	interestedIn []string
	birthDate    string
	lat, lon     float64
	interests    []string
}

// onboard creates a member with a complete profile (profile + location + photo).
func (e *env) onboard(prefix string, spec profileSpec) member {
	e.t.Helper()
	m := e.register(prefix)
	if spec.birthDate == "" {
		spec.birthDate = "1994-05-10"
	}
	e.expect(e.do("PUT", "/profile", map[string]any{
		"firstName":     spec.name,
		"birthDate":     spec.birthDate,
		"gender":        spec.gender,
		"bio":           "Bio de " + spec.name,
		"interestedIn":  spec.interestedIn,
		"maxDistanceKm": 30,
		"interests":     spec.interests,
	}, m.AccessToken), http.StatusOK)
	e.expect(e.do("PUT", "/profile/location", map[string]float64{"latitude": spec.lat, "longitude": spec.lon}, m.AccessToken), http.StatusNoContent)
	e.expect(e.upload("POST", "/photos", pngBytes(e.t, 400, 500), m.AccessToken), http.StatusCreated)
	return m
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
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

func (e *env) deck(token string) []card {
	e.t.Helper()
	var res struct {
		Profiles []card `json:"profiles"`
	}
	e.expect(e.do("GET", "/discovery?limit=30", nil, token), http.StatusOK).decode(e.t, &res)
	return res.Profiles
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
		ID             string `json:"id"`
		ConversationID string `json:"conversationId"`
		Profile        card   `json:"profile"`
	} `json:"match"`
}

func (e *env) like(token, userID string) swipeResult {
	e.t.Helper()
	var res swipeResult
	e.expect(e.do("POST", "/discovery/"+userID+"/like", nil, token), http.StatusOK).decode(e.t, &res)
	return res
}

// pair creates two compatible members (woman <-> man) near Paris and matches them.
func (e *env) pair() (member, member, string) {
	e.t.Helper()
	a := e.onboard("alice", profileSpec{name: "Alice", gender: "woman", interestedIn: []string{"man"}, lat: 48.8566, lon: 2.3522})
	b := e.onboard("bob", profileSpec{name: "Bob", gender: "man", interestedIn: []string{"woman"}, lat: 48.8606, lon: 2.3376})
	if res := e.like(a.AccessToken, b.User.ID); res.Matched {
		e.t.Fatal("first like must not match")
	}
	res := e.like(b.AccessToken, a.User.ID)
	if !res.Matched || res.Match == nil {
		e.t.Fatal("reciprocal like must match")
	}
	return a, b, res.Match.ConversationID
}

func trimQuery(u string) string {
	if i := strings.Index(u, "?"); i >= 0 {
		return u[:i]
	}
	return u
}
