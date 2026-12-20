package app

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

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testPassword = "Password123"

var testSecret = []byte("integration-0123456789abcdefghijklmnop")

type captureMailer struct {
	mu   sync.Mutex
	sent map[string]string
}

func (m *captureMailer) Send(_ context.Context, to, _ string, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent[to] = body
	return nil
}

var codePattern = regexp.MustCompile(`\b(\d{6})\b`)

func (m *captureMailer) code(t *testing.T, to string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	match := codePattern.FindStringSubmatch(m.sent[to])
	if match == nil {
		t.Fatalf("no reset code sent to %s", to)
	}
	return match[1]
}

type env struct {
	t         *testing.T
	pool      *pgxpool.Pool
	router    *gin.Engine
	hub       *realtime.Hub
	mailer    *captureMailer
	uploadDir string
	emails    []string
	// center is a random location so concurrent or leftover test data never
	// shows up in this test's discovery results.
	lat, lon float64
}

func newEnv(t *testing.T, limits Limits) *env {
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
	dir := t.TempDir()
	store, err := storage.NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, mailer: &captureMailer{sent: map[string]string{}}, uploadDir: dir,
		hub: realtime.NewHub(testSecret), lat: randomCoord(-60, 60), lon: randomCoord(-170, 170)}
	e.router, err = NewRouter(Deps{
		DB:          pool,
		JWTSecret:   testSecret,
		MediaSecret: media.DeriveSecret(testSecret),
		Store:       store,
		Mailer:      e.mailer,
		Hub:         e.hub,
		Limits:      limits,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if len(e.emails) > 0 {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, e.emails)
		}
		pool.Close()
	})
	return e
}

func generousLimits() Limits {
	return Limits{Auth: 10000, Swipes: 10000, Message: 10000, Uploads: 10000, Reports: 10000}
}

func randomCoord(min, max float64) float64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return min + (max-min)*float64(n.Int64())/1_000_000
}

func uniqueEmail(prefix string) string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("%s_%s@meetsme.test", prefix, hex.EncodeToString(buf))
}

type resp struct {
	Status int
	Body   []byte
	Header http.Header
}

func (r resp) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (r resp) expect(t *testing.T, status int) resp {
	t.Helper()
	if r.Status != status {
		t.Fatalf("expected status %d, got %d: %s", status, r.Status, string(r.Body))
	}
	return r
}

func (e *env) do(method, path string, payload any, token string) resp {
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
	return resp{Status: rec.Code, Body: rec.Body.Bytes(), Header: rec.Header()}
}

func (e *env) upload(method, path string, data []byte, token string) resp {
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
	return resp{Status: rec.Code, Body: rec.Body.Bytes(), Header: rec.Header()}
}

func pngBytes(t *testing.T, w, h int, tint uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: tint, G: uint8(x % 256), B: uint8(y % 256), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type authResp struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID              string `json:"id"`
		Email           string `json:"email"`
		HasProfile      bool   `json:"hasProfile"`
		PhotoCount      int    `json:"photoCount"`
		ProfileComplete bool   `json:"profileComplete"`
	} `json:"user"`
}

type testUser struct {
	ID, Email, Token, Refresh string
}

func (e *env) register(prefix string) testUser {
	e.t.Helper()
	email := uniqueEmail(prefix)
	e.emails = append(e.emails, email)
	var a authResp
	e.do("POST", "/auth/register", map[string]any{"email": email, "password": testPassword, "acceptTerms": true}, "").
		expect(e.t, http.StatusCreated).decode(e.t, &a)
	return testUser{ID: a.User.ID, Email: email, Token: a.AccessToken, Refresh: a.RefreshToken}
}

type userSpec struct {
	name, gender, birthdate string
	interestedIn            []string
	minAge, maxAge          int
	distanceKm              int
	latOffset, lonOffset    float64
	noLocation              bool
	noPhoto                 bool
}

// onboard registers a user with a full profile, preferences, location and photo.
func (e *env) onboard(spec userSpec) testUser {
	e.t.Helper()
	u := e.register(strings.ToLower(spec.name))
	e.do("PUT", "/profile", map[string]any{
		"firstName": spec.name, "birthdate": spec.birthdate, "gender": spec.gender, "bio": "Hello from " + spec.name,
	}, u.Token).expect(e.t, http.StatusOK)
	if spec.minAge == 0 {
		spec.minAge, spec.maxAge = 18, 99
	}
	if spec.distanceKm == 0 {
		spec.distanceKm = 50
	}
	e.do("PUT", "/preferences", map[string]any{
		"interestedIn": spec.interestedIn, "minAge": spec.minAge, "maxAge": spec.maxAge, "maxDistanceKm": spec.distanceKm,
	}, u.Token).expect(e.t, http.StatusOK)
	if !spec.noLocation {
		e.do("PUT", "/profile/location", map[string]any{
			"latitude": e.lat + spec.latOffset, "longitude": e.lon + spec.lonOffset,
		}, u.Token).expect(e.t, http.StatusNoContent)
	}
	if !spec.noPhoto {
		e.upload("POST", "/profile/photos", pngBytes(e.t, 320, 400, 10), u.Token).expect(e.t, http.StatusCreated)
	}
	return u
}

type publicProfile struct {
	UserID     string `json:"userId"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	LikedYou   bool   `json:"likedYou"`
	Photos     []struct {
		URL string `json:"url"`
	} `json:"photos"`
}

func (e *env) feed(u testUser) []publicProfile {
	e.t.Helper()
	var out struct {
		Profiles []publicProfile `json:"profiles"`
	}
	e.do("GET", "/discovery?limit=30", nil, u.Token).expect(e.t, http.StatusOK).decode(e.t, &out)
	return out.Profiles
}

func containsProfile(list []publicProfile, id string) bool {
	for _, p := range list {
		if p.UserID == id {
			return true
		}
	}
	return false
}

type conversation struct {
	ID          string `json:"id"`
	MatchID     string `json:"matchId"`
	UnreadCount int    `json:"unreadCount"`
	User        struct {
		UserID    string  `json:"userId"`
		FirstName string  `json:"firstName"`
		PhotoURL  *string `json:"photoUrl"`
	} `json:"user"`
	LastMessage *struct {
		Body string `json:"body"`
	} `json:"lastMessage"`
}

type swipeResult struct {
	Matched      bool          `json:"matched"`
	Conversation *conversation `json:"conversation"`
}

func (e *env) swipe(u testUser, target, action string) swipeResult {
	e.t.Helper()
	var out swipeResult
	e.do("POST", "/swipes", map[string]any{"targetUserId": target, "action": action}, u.Token).
		expect(e.t, http.StatusOK).decode(e.t, &out)
	return out
}

func (e *env) conversations(u testUser) []conversation {
	e.t.Helper()
	var out struct {
		Conversations []conversation `json:"conversations"`
	}
	e.do("GET", "/conversations", nil, u.Token).expect(e.t, http.StatusOK).decode(e.t, &out)
	return out.Conversations
}

func pathOf(rawURL string) string {
	i := strings.Index(rawURL, "/media/")
	if i < 0 {
		return rawURL
	}
	return rawURL[i:]
}
