package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testSecret = "integration-0123456789abcdef0123456789"

// captureMailer records e-mails so tests can read password reset codes.
type captureMailer struct {
	mu    sync.Mutex
	mails map[string]string
}

func (m *captureMailer) Send(_ context.Context, to, _, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mails[to] = body
	return nil
}

var resetCodePattern = regexp.MustCompile(`: ([A-Z0-9]{8})\n`)

// code waits for the (asynchronous) reset e-mail and extracts the code.
func (m *captureMailer) code(t *testing.T, email string) string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		m.mu.Lock()
		match := resetCodePattern.FindStringSubmatch(m.mails[email])
		m.mu.Unlock()
		if match != nil {
			return match[1]
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no reset code mailed to %s", email)
	return ""
}

type testEnv struct {
	router http.Handler
	pool   *pgxpool.Pool
	mailer *captureMailer
	hub    *realtime.Hub
	rng    *rand.Rand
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
	t.Cleanup(pool.Close)
	if err := db.RunMigrations(context.Background(), pool); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := &captureMailer{mails: map[string]string{}}
	hub := realtime.NewHub()
	router, err := setupRouter(deps{
		cfg:     config.Config{AppEnv: config.EnvTest, JWTSecret: testSecret},
		pool:    pool,
		storage: store,
		mailer:  m,
		hub:     hub,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &testEnv{router: router, pool: pool, mailer: m, hub: hub, rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (e *testEnv) do(t *testing.T, method, path string, payload any, token string) response {
	t.Helper()
	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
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

func (e *testEnv) expect(t *testing.T, want int, method, path string, payload any, token string) response {
	t.Helper()
	resp := e.do(t, method, path, payload, token)
	if resp.Status != want {
		t.Fatalf("%s %s: expected %d, got %d body=%s", method, path, want, resp.Status, string(resp.Body))
	}
	return resp
}

func (e *testEnv) upload(t *testing.T, method, path, token string, data []byte) response {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("photo", "photo.png")
	if err != nil {
		t.Fatal(err)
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

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 3), uint8(y * 2), 140, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type authPayload struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type testUser struct {
	ID       string
	Email    string
	Password string
	Token    string
	Refresh  string
}

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s_%d_%d@braise.test", prefix, time.Now().UnixNano(), rand.Intn(100000))
}

func (e *testEnv) register(t *testing.T, prefix string) testUser {
	t.Helper()
	u := testUser{Email: uniqueEmail(prefix), Password: "Password123"}
	var auth authPayload
	e.expect(t, http.StatusCreated, http.MethodPost, "/auth/register", map[string]string{"email": u.Email, "password": u.Password}, "").decode(t, &auth)
	u.ID, u.Token, u.Refresh = auth.User.ID, auth.AccessToken, auth.RefreshToken
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, u.ID)
	})
	return u
}

// spot returns a random location far from other tests so discovery results
// stay isolated even when the test database is shared.
func (e *testEnv) spot() (float64, float64) {
	return -60 + e.rng.Float64()*120, -170 + e.rng.Float64()*340
}

type profileSpec struct {
	FirstName    string
	Gender       string
	InterestedIn []string
	Age          int
	Lat, Lng     float64
	Interests    []string
}

func birthdateForAge(age int) string {
	return time.Now().AddDate(-age, 0, -10).Format(time.DateOnly)
}

// onboard creates a complete profile: details, preferences, location, photo.
func (e *testEnv) onboard(t *testing.T, u testUser, spec profileSpec) {
	t.Helper()
	if spec.Interests == nil {
		spec.Interests = []string{"hiking", "coffee"}
	}
	e.expect(t, http.StatusOK, http.MethodPut, "/me/profile", map[string]any{
		"firstName": spec.FirstName,
		"birthdate": birthdateForAge(spec.Age),
		"gender":    spec.Gender,
		"bio":       "Bio de test",
		"interests": spec.Interests,
	}, u.Token)
	e.expect(t, http.StatusOK, http.MethodPut, "/me/preferences", map[string]any{
		"interestedIn":  spec.InterestedIn,
		"ageMin":        18,
		"ageMax":        60,
		"maxDistanceKm": 10,
	}, u.Token)
	e.expect(t, http.StatusOK, http.MethodPut, "/me/location", map[string]float64{"latitude": spec.Lat, "longitude": spec.Lng}, u.Token)
	if resp := e.upload(t, http.MethodPost, "/me/photos", u.Token, testPNG(t, 300, 400)); resp.Status != http.StatusCreated {
		t.Fatalf("upload photo: %d %s", resp.Status, string(resp.Body))
	}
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

func (e *testEnv) candidates(t *testing.T, u testUser, query string) []card {
	t.Helper()
	var resp struct {
		Candidates []card `json:"candidates"`
	}
	e.expect(t, http.StatusOK, http.MethodGet, "/discovery/candidates"+query, nil, u.Token).decode(t, &resp)
	return resp.Candidates
}

func hasCard(cards []card, userID string) bool {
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
		User           card   `json:"user"`
	} `json:"match"`
}

func (e *testEnv) swipe(t *testing.T, u testUser, target, action string) swipeResult {
	t.Helper()
	var res swipeResult
	e.expect(t, http.StatusOK, http.MethodPost, "/swipes", map[string]string{"targetUserId": target, "action": action}, u.Token).decode(t, &res)
	return res
}

// matchPair onboards two compatible members nearby and makes them match.
func (e *testEnv) matchPair(t *testing.T) (testUser, testUser, swipeResult) {
	t.Helper()
	a := e.register(t, "pair_a")
	b := e.register(t, "pair_b")
	lat, lng := e.spot()
	e.onboard(t, a, profileSpec{FirstName: "Alice", Gender: "woman", InterestedIn: []string{"man"}, Age: 29, Lat: lat, Lng: lng})
	e.onboard(t, b, profileSpec{FirstName: "Bruno", Gender: "man", InterestedIn: []string{"woman"}, Age: 31, Lat: lat + 0.02, Lng: lng})
	if res := e.swipe(t, a, b.ID, "like"); res.Matched {
		t.Fatal("a single like must not create a match")
	}
	res := e.swipe(t, b, a.ID, "like")
	if !res.Matched || res.Match == nil {
		t.Fatalf("expected reciprocal like to match: %+v", res)
	}
	return a, b, res
}

func containsString(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
