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
	"example.com/api/internal/platform/ratelimit"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testPassword = "Password123"

// captureMailer records e-mails so recovery codes can be read by tests.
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

var codePattern = regexp.MustCompile(`\b(\d{6})\b`)

// lastCodeFor waits briefly: recovery e-mails are sent in the background.
func (m *captureMailer) lastCodeFor(email string) string {
	for i := 0; i < 100; i++ {
		if code := m.findCode(email); code != "" {
			return code
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ""
}

func (m *captureMailer) findCode(email string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.sent) - 1; i >= 0; i-- {
		if m.sent[i].To == email {
			if match := codePattern.FindStringSubmatch(m.sent[i].Body); match != nil {
				return match[1]
			}
		}
	}
	return ""
}

type testEnv struct {
	t       *testing.T
	pool    *pgxpool.Pool
	router  *gin.Engine
	mailer  *captureMailer
	hub     *realtime.Hub
	store   *storage.LocalStore
	storage string
}

var (
	schemaOnce sync.Once
	schemaErr  error
	sharedPool *pgxpool.Pool
	emailSeq   atomic.Int64
)

func testDatabaseURL() string {
	if v := strings.TrimSpace(os.Getenv("DATABASE_URL_TEST")); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("DATABASE_URL"))
}

// newTestEnv builds a router on a freshly migrated schema (reset once per
// test binary run). Tests use unique e-mails so they do not interfere.
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	url := testDatabaseURL()
	if url == "" {
		t.Skip("skip integration tests: DATABASE_URL_TEST or DATABASE_URL must be set")
	}
	gin.SetMode(gin.TestMode)

	schemaOnce.Do(func() {
		ctx := context.Background()
		pool, err := db.Connect(ctx, url)
		if err != nil {
			schemaErr = err
			return
		}
		if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
			schemaErr = err
			return
		}
		if err := db.RunMigrations(ctx, pool); err != nil {
			schemaErr = err
			return
		}
		// Migrations are idempotent: a second run must be a no-op.
		if err := db.RunMigrations(ctx, pool); err != nil {
			schemaErr = fmt.Errorf("second migration run: %w", err)
			return
		}
		sharedPool = pool
	})
	if schemaErr != nil {
		if strings.Contains(schemaErr.Error(), "connect") || strings.Contains(schemaErr.Error(), "ping") {
			t.Skipf("skip integration tests: postgres unavailable (%v)", schemaErr)
		}
		t.Fatalf("prepare schema: %v", schemaErr)
	}

	dir := t.TempDir()
	store, err := storage.NewLocalStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{t: t, pool: sharedPool, mailer: &captureMailer{}, hub: realtime.NewHub(), store: store, storage: dir}
	router, err := setupRouter(Deps{
		Pool: sharedPool,
		Config: config.Config{
			Env:            "test",
			JWTSecret:      "integration-secret-0123456789abcdef0123456789",
			MaxUploadBytes: 5 << 20,
		},
		Store:      store,
		Hub:        env.hub,
		Mailer:     env.mailer,
		Limits:     ratelimit.Policy{Disabled: true},
		BcryptCost: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	env.router = router
	return env
}

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
}

func (r response) code(t *testing.T) string {
	t.Helper()
	var payload struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(r.Body, &payload)
	return payload.Code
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

func (e *testEnv) expect(method, path, token string, body any, status int) response {
	e.t.Helper()
	res := e.do(method, path, token, body)
	if res.Status != status {
		e.t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, res.Status, res.Body)
	}
	return res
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
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return response{Status: rec.Code, Body: rec.Body.Bytes()}
}

type session struct {
	ID           string
	Email        string
	AccessToken  string
	RefreshToken string
}

type authPayload struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID              string `json:"id"`
		Email           string `json:"email"`
		ProfileComplete bool   `json:"profileComplete"`
	} `json:"user"`
}

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s.%d.%d@lueur.test", prefix, time.Now().UnixNano(), emailSeq.Add(1))
}

func (e *testEnv) register(prefix string) session {
	e.t.Helper()
	email := uniqueEmail(prefix)
	res := e.expect(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": testPassword}, http.StatusCreated)
	var payload authPayload
	res.decode(e.t, &payload)
	return session{ID: payload.User.ID, Email: email, AccessToken: payload.AccessToken, RefreshToken: payload.RefreshToken}
}

type profileSpec struct {
	FirstName    string
	Gender       string
	Age          int
	InterestedIn []string
	Lat, Lon     float64
	MaxKm        int
	InterestIDs  []int
}

func birthdateForAge(age int) string {
	return time.Now().AddDate(-age, 0, -10).Format("2006-01-02")
}

// onboard creates a complete profile: profile, preferences, location, photo.
func (e *testEnv) onboard(prefix string, spec profileSpec) session {
	e.t.Helper()
	s := e.register(prefix)
	if spec.MaxKm == 0 {
		spec.MaxKm = 50
	}
	if spec.InterestIDs == nil {
		spec.InterestIDs = []int{}
	}
	e.expect(http.MethodPut, "/me/profile", s.AccessToken, map[string]any{
		"firstName":   spec.FirstName,
		"birthdate":   birthdateForAge(spec.Age),
		"gender":      spec.Gender,
		"bio":         "Bio de " + spec.FirstName,
		"jobTitle":    "Testeur",
		"interestIds": spec.InterestIDs,
	}, http.StatusOK)
	e.expect(http.MethodPut, "/me/preferences", s.AccessToken, map[string]any{
		"interestedIn": spec.InterestedIn, "ageMin": 18, "ageMax": 99, "maxDistanceKm": spec.MaxKm,
	}, http.StatusOK)
	e.expect(http.MethodPut, "/me/location", s.AccessToken, map[string]any{
		"latitude": spec.Lat, "longitude": spec.Lon, "city": "Paris",
	}, http.StatusOK)
	if res := e.upload(http.MethodPost, "/me/photos", s.AccessToken, testPNG(e.t, 400, 500)); res.Status != http.StatusOK {
		e.t.Fatalf("upload: %d %s", res.Status, res.Body)
	}
	return s
}

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 3), uint8(y * 2), 160, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type publicProfile struct {
	ID         string `json:"id"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	Photos     []struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	} `json:"photos"`
	Interests []struct {
		ID int `json:"id"`
	} `json:"interests"`
}

func (e *testEnv) discover(token string) []publicProfile {
	e.t.Helper()
	res := e.expect(http.MethodGet, "/discovery?limit=20", token, nil, http.StatusOK)
	var payload struct {
		Profiles []publicProfile `json:"profiles"`
	}
	res.decode(e.t, &payload)
	return payload.Profiles
}

func containsProfile(list []publicProfile, id string) bool {
	for _, p := range list {
		if p.ID == id {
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
		Profile        struct {
			ID string `json:"id"`
		} `json:"profile"`
	} `json:"match"`
}

func (e *testEnv) swipe(token, target, action string, status int) swipeResult {
	e.t.Helper()
	res := e.expect(http.MethodPost, "/swipes", token, map[string]string{"targetUserId": target, "action": action}, status)
	var out swipeResult
	if status < 300 {
		res.decode(e.t, &out)
	}
	return out
}

// match makes a and b like each other and returns the conversation id.
func (e *testEnv) match(a, b session) (matchID, conversationID string) {
	e.t.Helper()
	e.swipe(a.AccessToken, b.ID, "like", http.StatusOK)
	result := e.swipe(b.AccessToken, a.ID, "like", http.StatusCreated)
	if !result.Matched || result.Match == nil {
		e.t.Fatal("expected a match")
	}
	return result.Match.ID, result.Match.ConversationID
}

// Coordinates around Paris used by the tests (every test uses its own
// offset to keep scenarios independent).
var parisLat, parisLon = 48.8566, 2.3522

func nearby(offsetKm float64) (float64, float64) {
	return parisLat + offsetKm/111.0, parisLon
}

// isolatedArea returns a far-away base point so a test's users never meet
// users of other tests.
func isolatedArea(seed int) (float64, float64) {
	return -60 + float64(seed)*1.5, -150 + float64(seed)*2
}
