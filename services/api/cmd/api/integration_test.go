package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests run the real router against a dedicated PostgreSQL database.
// DATABASE_URL_TEST must point to a throwaway database: its public schema is
// dropped and recreated.

const testSecret = "integration-0123456789abcdef-0123456789"

type fakeMailer struct {
	mu   sync.Mutex
	last map[string]string
}

func (m *fakeMailer) Send(_ context.Context, to, _, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.last[to] = body
	return nil
}

func (m *fakeMailer) code(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return regexp.MustCompile(`: ([A-Z0-9]{8})`).FindStringSubmatch(m.last[to])[1]
}

type env struct {
	t      *testing.T
	server *httptest.Server
	pool   *pgxpool.Pool
	mail   *fakeMailer
	dir    string
}

var (
	sharedOnce sync.Once
	sharedEnv  *env
	sharedErr  error
	seq        atomic.Int64
)

func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("DATABASE_URL_TEST")
	if url == "" {
		t.Skip("DATABASE_URL_TEST not set: skipping integration tests")
	}
	sharedOnce.Do(func() {
		ctx := context.Background()
		pool, err := db.Connect(ctx, url)
		if err != nil {
			sharedErr = err
			return
		}
		if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
			sharedErr = err
			return
		}
		if err := db.RunMigrations(ctx, pool); err != nil {
			sharedErr = err
			return
		}
		// Running migrations twice must be a no-op.
		if err := db.RunMigrations(ctx, pool); err != nil {
			sharedErr = err
			return
		}
		dir, _ := os.MkdirTemp("", "lueur-uploads-*")
		store, _ := storage.NewLocalStore(dir)
		mail := &fakeMailer{last: map[string]string{}}
		router, err := newRouter(deps{
			pool: pool, jwtSecret: []byte(testSecret), store: store, mailer: mail,
			hub: realtime.NewHub(), bcryptCost: 4, limitScale: 1000,
		})
		if err != nil {
			sharedErr = err
			return
		}
		sharedEnv = &env{server: httptest.NewServer(router), pool: pool, mail: mail, dir: dir}
	})
	if sharedErr != nil {
		t.Fatalf("setup: %v", sharedErr)
	}
	e := *sharedEnv
	e.t = t
	return &e
}

type resp struct {
	status int
	body   []byte
}

func (r resp) json(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.body, dst); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (r resp) code(t *testing.T) string {
	var e struct{ Code string }
	_ = json.Unmarshal(r.body, &e)
	return e.Code
}

func (e *env) do(method, path, token string, body any) resp {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.server.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return resp{status: res.StatusCode, body: data}
}

func (e *env) expect(r resp, status int) resp {
	e.t.Helper()
	if r.status != status {
		e.t.Fatalf("expected %d, got %d: %s", status, r.status, r.body)
	}
	return r
}

func (e *env) upload(method, path, token string, data []byte) resp {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("photo", "photo.png")
	_, _ = part.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest(method, e.server.URL+path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return resp{status: res.StatusCode, body: b}
}

func pngBytes(seed int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 64, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{uint8(seed * 40), uint8(x * 3), uint8(y * 3), 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

type authRes struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type member struct {
	id, email, token, refresh string
}

func (e *env) register(prefix string) member {
	e.t.Helper()
	email := fmt.Sprintf("%s.%d.%d@test.lueur.invalid", prefix, time.Now().UnixNano(), seq.Add(1))
	var a authRes
	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": email, "password": "Password123"}), 201).json(e.t, &a)
	return member{id: a.User.ID, email: email, token: a.AccessToken, refresh: a.RefreshToken}
}

type profileSpec struct {
	name, gender, birthdate string
	interestedIn            []string
	lat, lng                float64
	interests               []string
}

// onboard creates a complete profile: details, preferences, location, photo.
func (e *env) onboard(prefix string, p profileSpec) member {
	e.t.Helper()
	m := e.register(prefix)
	if p.birthdate == "" {
		p.birthdate = "1995-04-12"
	}
	if p.interests == nil {
		p.interests = []string{"music", "travel"}
	}
	e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{
		"firstName": p.name, "birthdate": p.birthdate, "gender": p.gender,
		"bio": "Hello from " + p.name, "interests": p.interests,
	}), 200)
	e.expect(e.do("PUT", "/me/preferences", m.token, map[string]any{
		"interestedIn": p.interestedIn, "minAge": 18, "maxAge": 99, "maxDistanceKm": 20,
	}), 200)
	e.expect(e.do("PUT", "/me/location", m.token, map[string]any{
		"latitude": p.lat, "longitude": p.lng, "city": "Testville",
	}), 200)
	e.expect(e.upload("POST", "/me/photos", m.token, pngBytes(1)), 201)
	return m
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
}

func (e *env) discover(token string) []publicProfile {
	e.t.Helper()
	var out struct {
		Profiles []publicProfile `json:"profiles"`
	}
	e.expect(e.do("GET", "/discover?limit=30", token, nil), 200).json(e.t, &out)
	return out.Profiles
}

func containsProfile(list []publicProfile, id string) bool {
	for _, p := range list {
		if p.ID == id {
			return true
		}
	}
	return false
}

// region returns a coordinate area unique to each test, so tests do not see
// each other's members in discovery.
func region() (float64, float64) {
	n := float64(seq.Add(1))
	return -60 + n*0.9, -170 + n*1.7
}

func TestMain(m *testing.M) {
	flag.Parse()
	if !testing.Verbose() {
		log.SetOutput(io.Discard)
	}
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func TestAuthRateLimit(t *testing.T) {
	e := setup(t)
	router, err := newRouter(deps{
		pool: e.pool, jwtSecret: []byte(testSecret), store: nil, mailer: e.mail,
		hub: realtime.NewHub(), bcryptCost: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	defer server.Close()
	limited := false
	for i := 0; i < 25; i++ {
		res, err := http.Post(server.URL+"/auth/login", "application/json",
			strings.NewReader(`{"email":"brute@test.lueur.invalid","password":"Password123"}`))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode == http.StatusTooManyRequests {
			limited = true
			if res.Header.Get("Retry-After") == "" {
				t.Fatal("429 must include Retry-After")
			}
			break
		}
	}
	if !limited {
		t.Fatal("login brute force must be rate limited")
	}
}

func TestHealth(t *testing.T) {
	e := setup(t)
	e.expect(e.do("GET", "/health", "", nil), 200)
}

func TestAuthLifecycle(t *testing.T) {
	e := setup(t)
	m := e.register("auth")

	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(m.email), "password": "Password123"}), 409)
	r := e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": "weak@test.lueur.invalid", "password": "password"}), 400)
	if r.code(t) != "weak_password" {
		t.Fatalf("expected weak_password, got %s", r.body)
	}
	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": "not-an-email", "password": "Password123"}), 400)
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": m.email, "password": "WrongPass1"}), 401)
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": "nobody@test.lueur.invalid", "password": "WrongPass1"}), 401)

	var login authRes
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": m.email, "password": "Password123"}), 200).json(t, &login)

	var me struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
		Profile    any  `json:"profile"`
		IsComplete bool `json:"isComplete"`
	}
	e.expect(e.do("GET", "/me", login.AccessToken, nil), 200).json(t, &me)
	if me.User.ID != m.id || me.Profile != nil || me.IsComplete {
		t.Fatalf("unexpected /me: %+v", me)
	}

	e.expect(e.do("GET", "/me", "", nil), 401)
	e.expect(e.do("GET", "/me", "not-a-token", nil), 401)

	var refreshed authRes
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}), 200).json(t, &refreshed)
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": login.RefreshToken}), 401)

	e.expect(e.do("POST", "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}), 204)
	// The access token of a revoked session stops working immediately.
	e.expect(e.do("GET", "/me", refreshed.AccessToken, nil), 401)
	// Other sessions are unaffected.
	e.expect(e.do("GET", "/me", m.token, nil), 200)
}

func TestRefreshReuseRevokesSessionAndLongPasswords(t *testing.T) {
	e := setup(t)
	m := e.register("reuse")
	var next authRes
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": m.refresh}), 200).json(t, &next)
	// Replaying the old token (as a thief would) revokes the session entirely.
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": m.refresh}), 401)
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": next.RefreshToken}), 401)
	e.expect(e.do("GET", "/me", next.AccessToken, nil), 401)

	long := strings.Repeat("a1", 40) // 80 bytes > bcrypt limit
	r := e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": "long@test.lueur.invalid", "password": long}), 400)
	if r.code(t) != "weak_password" {
		t.Fatalf("unexpected %s", r.body)
	}
}

func TestSwipeRespectsPausedProfiles(t *testing.T) {
	e := setup(t)
	lat, lng := region()
	ada := e.onboard("ada", profileSpec{name: "Ada", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	leo := e.onboard("leo", profileSpec{name: "Leo", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	e.expect(e.do("PUT", "/me/privacy", ada.token, map[string]any{"isDiscoverable": false, "showDistance": true}), 200)
	e.expect(e.do("POST", "/swipes", leo.token, map[string]string{"targetId": ada.id, "direction": "like"}), 404)
	// Ada can still like Leo; Leo can then answer even though Ada is paused.
	e.expect(e.do("POST", "/swipes", ada.token, map[string]string{"targetId": leo.id, "direction": "like"}), 200)
	e.expect(e.do("POST", "/swipes", leo.token, map[string]string{"targetId": ada.id, "direction": "like"}), 201)
}

func TestPasswordRecovery(t *testing.T) {
	e := setup(t)
	m := e.register("recovery")

	e.expect(e.do("POST", "/auth/password/forgot", "", map[string]string{"email": "unknown@test.lueur.invalid"}), 202)
	e.expect(e.do("POST", "/auth/password/forgot", "", map[string]string{"email": m.email}), 202)
	code := e.mail.code(m.email)

	r := e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": m.email, "code": "WRONGCOD", "newPassword": "NewPassword9"}), 400)
	if r.code(t) != "invalid_reset_code" {
		t.Fatalf("unexpected %s", r.body)
	}
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": m.email, "code": strings.ToLower(code[:4]) + "-" + code[4:], "newPassword": "NewPassword9"}), 204)
	// Code is single use and every session was revoked.
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": m.email, "code": code, "newPassword": "Another123"}), 400)
	e.expect(e.do("GET", "/me", m.token, nil), 401)
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": m.email, "password": "Password123"}), 401)
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": m.email, "password": "NewPassword9"}), 200)
}

func TestPasswordRecoveryLocksAfterTooManyAttempts(t *testing.T) {
	e := setup(t)
	m := e.register("recoverylock")
	e.expect(e.do("POST", "/auth/password/forgot", "", map[string]string{"email": m.email}), 202)
	code := e.mail.code(m.email)
	for i := 0; i < 5; i++ {
		e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": m.email, "code": "AAAAAAAA", "newPassword": "NewPassword9"}), 400)
	}
	// Even the right code is refused once the attempt budget is spent.
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": m.email, "code": code, "newPassword": "NewPassword9"}), 400)
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": m.email, "password": "Password123"}), 200)
}

func TestProfileValidationAndPrivacy(t *testing.T) {
	e := setup(t)
	m := e.register("profile")

	r := e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{
		"firstName": "Jeune", "birthdate": time.Now().AddDate(-17, 0, 0).Format("2006-01-02"), "gender": "woman",
	}), 400)
	if r.code(t) != "too_young" {
		t.Fatalf("expected too_young, got %s", r.body)
	}
	e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{"firstName": "<b>x</b>", "birthdate": "1990-01-01", "gender": "woman"}), 400)
	e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "alien"}), 400)
	e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "woman", "interests": []string{"not-a-real-interest"}}), 400)
	e.expect(e.do("PUT", "/me/location", m.token, map[string]any{"latitude": 48.8566, "longitude": 2.3522}), 409)
	r = e.expect(e.do("GET", "/discover", m.token, nil), 409)
	if r.code(t) != "profile_incomplete" {
		t.Fatalf("expected profile_incomplete, got %s", r.body)
	}

	e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{"firstName": " Léa ", "birthdate": "1990-01-01", "gender": "woman", "bio": "  Bonjour  ", "interests": []string{"music", "hiking"}}), 200)
	r = e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{"firstName": "Léa", "birthdate": "1991-01-01", "gender": "woman"}), 409)
	if r.code(t) != "birthdate_locked" {
		t.Fatalf("expected birthdate_locked, got %s", r.body)
	}
	e.expect(e.do("PUT", "/me/preferences", m.token, map[string]any{"interestedIn": []string{"man"}, "minAge": 30, "maxAge": 25, "maxDistanceKm": 10}), 400)
	e.expect(e.do("PUT", "/me/preferences", m.token, map[string]any{"interestedIn": []string{"man"}, "minAge": 25, "maxAge": 40, "maxDistanceKm": 10}), 200)
	e.expect(e.do("PUT", "/me/location", m.token, map[string]any{"latitude": 48.856613, "longitude": 2.352222, "city": "Paris"}), 200)
	e.expect(e.do("PUT", "/me/location", m.token, map[string]any{"latitude": 95, "longitude": 2}), 400)

	var lat, lng float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, m.id).Scan(&lat, &lng); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("coordinates must be stored rounded, got %v %v", lat, lng)
	}

	var me map[string]any
	e.expect(e.do("GET", "/me", m.token, nil), 200).json(t, &me)
	profile := me["profile"].(map[string]any)
	if profile["firstName"] != "Léa" || profile["bio"] != "Bonjour" || me["isComplete"] != false {
		t.Fatalf("unexpected profile %v", me)
	}
	if strings.Contains(string(e.do("GET", "/me", m.token, nil).body), "48.86") {
		t.Fatal("coordinates must never be returned")
	}

	e.expect(e.do("PUT", "/me/privacy", m.token, map[string]any{"isDiscoverable": false, "showDistance": false}), 200)
	var interests struct {
		Interests []struct{ Slug string } `json:"interests"`
	}
	e.expect(e.do("GET", "/interests", "", nil), 200).json(t, &interests)
	if len(interests.Interests) < 30 {
		t.Fatalf("expected interest catalog, got %d", len(interests.Interests))
	}
}

func TestPhotosLifecycle(t *testing.T) {
	e := setup(t)
	m := e.register("photos")
	e.expect(e.upload("POST", "/me/photos", m.token, pngBytes(1)), 409) // profile required
	e.expect(e.do("PUT", "/me/profile", m.token, map[string]any{"firstName": "Zoé", "birthdate": "1993-03-03", "gender": "woman"}), 200)

	r := e.expect(e.upload("POST", "/me/photos", m.token, []byte("<?php echo 'pwned'; ?>")), 415)
	if r.code(t) != "unsupported_photo_type" {
		t.Fatalf("unexpected %s", r.body)
	}
	e.expect(e.upload("POST", "/me/photos", m.token, pngBytes(1)[:100]), 400)

	type photosRes struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	var res photosRes
	for i := 0; i < 6; i++ {
		e.expect(e.upload("POST", "/me/photos", m.token, pngBytes(i)), 201).json(t, &res)
	}
	if len(res.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(res.Photos))
	}
	r = e.expect(e.upload("POST", "/me/photos", m.token, pngBytes(7)), 409)
	if r.code(t) != "too_many_photos" {
		t.Fatalf("unexpected %s", r.body)
	}

	// Media is served only with a valid signature.
	first := res.Photos[0]
	media, err := http.Get(e.server.URL + first.URL)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(media.Body)
	media.Body.Close()
	if media.StatusCode != 200 || media.Header.Get("Content-Type") != "image/jpeg" || len(data) == 0 {
		t.Fatalf("media not served: %d", media.StatusCode)
	}
	u, _ := url.Parse(first.URL)
	q := u.Query()
	q.Set("sig", strings.Repeat("0", 64))
	tampered, _ := http.Get(e.server.URL + u.Path + "?" + q.Encode())
	tampered.Body.Close()
	if tampered.StatusCode != 404 {
		t.Fatalf("tampered signature must 404, got %d", tampered.StatusCode)
	}
	traversal, _ := http.Get(e.server.URL + "/media/..%2F..%2Fetc%2Fpasswd?exp=9999999999&sig=x")
	traversal.Body.Close()
	if traversal.StatusCode != 404 {
		t.Fatalf("traversal must 404, got %d", traversal.StatusCode)
	}

	// Reorder: reverse.
	ids := make([]string, 0, 6)
	for i := len(res.Photos) - 1; i >= 0; i-- {
		ids = append(ids, res.Photos[i].ID)
	}
	e.expect(e.do("PUT", "/me/photos/order", m.token, map[string]any{"photoIds": ids}), 200).json(t, &res)
	if res.Photos[0].ID != ids[0] || res.Photos[0].Position != 0 {
		t.Fatalf("reorder failed: %+v", res.Photos)
	}
	e.expect(e.do("PUT", "/me/photos/order", m.token, map[string]any{"photoIds": ids[:3]}), 400)

	// Replace keeps the id and position but serves a new object.
	oldURL := res.Photos[1].URL
	e.expect(e.upload("PUT", "/me/photos/"+res.Photos[1].ID, m.token, pngBytes(3)), 200).json(t, &res)
	if res.Photos[1].URL == oldURL {
		t.Fatal("replace must change the stored object")
	}
	gone, _ := http.Get(e.server.URL + oldURL)
	gone.Body.Close()
	if gone.StatusCode != 404 {
		t.Fatalf("replaced object must not be served, got %d", gone.StatusCode)
	}

	// Another member cannot touch these photos.
	other := e.register("photos-other")
	e.expect(e.do("DELETE", "/me/photos/"+res.Photos[0].ID, other.token, nil), 404)

	// Delete compacts positions; the last photo cannot be deleted.
	for len(res.Photos) > 1 {
		e.expect(e.do("DELETE", "/me/photos/"+res.Photos[0].ID, m.token, nil), 200).json(t, &res)
		for i, p := range res.Photos {
			if p.Position != i {
				t.Fatalf("positions must stay dense: %+v", res.Photos)
			}
		}
	}
	r = e.expect(e.do("DELETE", "/me/photos/"+res.Photos[0].ID, m.token, nil), 409)
	if r.code(t) != "last_photo" {
		t.Fatalf("unexpected %s", r.body)
	}
}

type swipeRes struct {
	Matched bool `json:"matched"`
	Match   *struct {
		ID   string        `json:"id"`
		User publicProfile `json:"user"`
	} `json:"match"`
}

func TestDiscoveryMatchingAndChat(t *testing.T) {
	e := setup(t)
	lat, lng := region()
	alice := e.onboard("alice", profileSpec{name: "Alice", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	bob := e.onboard("bob", profileSpec{name: "Bob", gender: "man", interestedIn: []string{"woman"}, lat: lat + 0.05, lng: lng})
	carl := e.onboard("carl", profileSpec{name: "Carl", gender: "man", interestedIn: []string{"man"}, lat: lat, lng: lng})
	dan := e.onboard("dan", profileSpec{name: "Dan", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng + 0.02})
	far := e.onboard("far", profileSpec{name: "Farid", gender: "man", interestedIn: []string{"woman"}, lat: lat + 3, lng: lng})

	seen := e.discover(alice.token)
	if !containsProfile(seen, bob.id) || !containsProfile(seen, dan.id) {
		t.Fatalf("alice should see bob and dan: %+v", seen)
	}
	if containsProfile(seen, carl.id) {
		t.Fatal("carl is not interested in women: mutual preferences must apply")
	}
	if containsProfile(seen, far.id) {
		t.Fatal("profiles outside the distance radius must be excluded")
	}
	if containsProfile(seen, alice.id) {
		t.Fatal("never discover yourself")
	}
	for _, p := range seen {
		if p.ID == bob.id && (p.DistanceKm == nil || *p.DistanceKm < 2) {
			t.Fatalf("distance must be approximate and present: %+v", p)
		}
		if len(p.Photos) == 0 {
			t.Fatal("discovered profiles must have photos")
		}
	}
	raw := string(e.do("GET", "/discover", alice.token, nil).body)
	if strings.Contains(raw, "latitude") || strings.Contains(raw, "email") || strings.Contains(raw, "birthdate") {
		t.Fatal("public profiles must not leak private fields")
	}

	// Pass on Dan: he must never come back.
	e.expect(e.do("POST", "/swipes", alice.token, map[string]string{"targetId": dan.id, "direction": "pass"}), 200)
	if containsProfile(e.discover(alice.token), dan.id) {
		t.Fatal("passed profiles must not reappear")
	}
	r := e.expect(e.do("POST", "/swipes", alice.token, map[string]string{"targetId": dan.id, "direction": "like"}), 409)
	if r.code(t) != "already_swiped" {
		t.Fatalf("unexpected %s", r.body)
	}
	e.expect(e.do("POST", "/swipes", alice.token, map[string]string{"targetId": alice.id, "direction": "like"}), 400)
	e.expect(e.do("POST", "/swipes", alice.token, map[string]string{"targetId": bob.id, "direction": "superlike"}), 400)

	// Alice likes Bob: no match yet, Bob is notified and sees Alice in Likes.
	var s swipeRes
	e.expect(e.do("POST", "/swipes", alice.token, map[string]string{"targetId": bob.id, "direction": "like"}), 200).json(t, &s)
	if s.Matched {
		t.Fatal("one-sided like must not match")
	}
	var likes struct {
		Likes []struct {
			Profile publicProfile `json:"profile"`
		} `json:"likes"`
	}
	e.expect(e.do("GET", "/likes", bob.token, nil), 200).json(t, &likes)
	if len(likes.Likes) != 1 || likes.Likes[0].Profile.ID != alice.id {
		t.Fatalf("bob should see alice's like: %+v", likes)
	}
	var unread struct{ Count int }
	e.expect(e.do("GET", "/notifications/unread-count", bob.token, nil), 200).json(t, &unread)
	if unread.Count != 1 {
		t.Fatalf("expected 1 like notification, got %d", unread.Count)
	}
	// Ranking: someone who already liked you comes first.
	if first := e.discover(bob.token); len(first) == 0 || first[0].ID != alice.id {
		t.Fatalf("alice should be ranked first for bob: %+v", first)
	}

	// Bob connects to realtime before liking back.
	ws := e.dialWS(t, alice.token)
	defer ws.Close()

	e.expect(e.do("POST", "/swipes", bob.token, map[string]string{"targetId": alice.id, "direction": "like"}), 201).json(t, &s)
	if !s.Matched || s.Match == nil || s.Match.User.ID != alice.id {
		t.Fatalf("mutual like must match: %+v", s)
	}
	matchID := s.Match.ID
	ev := readEvent(t, ws, "match.created")
	if !strings.Contains(string(ev), matchID) {
		t.Fatalf("alice should get match.created in real time: %s", ev)
	}

	// Each side sees exactly one match.
	type matchList struct {
		Matches []struct {
			ID          string        `json:"id"`
			User        publicProfile `json:"user"`
			UnreadCount int           `json:"unreadCount"`
		} `json:"matches"`
	}
	var ml matchList
	e.expect(e.do("GET", "/matches", alice.token, nil), 200).json(t, &ml)
	if len(ml.Matches) != 1 || ml.Matches[0].ID != matchID || ml.Matches[0].User.ID != bob.id {
		t.Fatalf("alice matches: %+v", ml)
	}
	if containsProfile(e.discover(alice.token), bob.id) || containsProfile(e.discover(bob.token), alice.id) {
		t.Fatal("matched profiles must not reappear in discovery")
	}

	// Outsiders can never read or write the conversation.
	e.expect(e.do("GET", "/matches/"+matchID+"/messages", carl.token, nil), 404)
	e.expect(e.do("POST", "/matches/"+matchID+"/messages", carl.token, map[string]string{"body": "intrusion"}), 404)
	e.expect(e.do("POST", "/matches/"+matchID+"/read", carl.token, nil), 404)
	e.expect(e.do("DELETE", "/matches/"+matchID, carl.token, nil), 404)
	e.expect(e.do("GET", "/matches/"+matchID, carl.token, nil), 404)

	// Chat.
	e.expect(e.do("POST", "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": "   "}), 400)
	e.expect(e.do("POST", "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": strings.Repeat("a", 2001)}), 400)
	for i := 1; i <= 3; i++ {
		e.expect(e.do("POST", "/matches/"+matchID+"/messages", bob.token, map[string]string{"body": fmt.Sprintf("Salut %d", i)}), 201)
	}
	ev = readEvent(t, ws, "message.created")
	if !strings.Contains(string(ev), "Salut 1") {
		t.Fatalf("alice should receive the message in real time: %s", ev)
	}

	e.expect(e.do("GET", "/matches/unread-count", alice.token, nil), 200).json(t, &unread)
	if unread.Count != 3 {
		t.Fatalf("alice should have 3 unread messages, got %d", unread.Count)
	}

	type msgPage struct {
		Messages []struct {
			ID       string `json:"id"`
			Body     string `json:"body"`
			SenderID string `json:"senderId"`
		} `json:"messages"`
		NextCursor      *string    `json:"nextCursor"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	var page msgPage
	e.expect(e.do("GET", "/matches/"+matchID+"/messages?limit=2", alice.token, nil), 200).json(t, &page)
	if len(page.Messages) != 2 || page.Messages[1].Body != "Salut 3" || page.NextCursor == nil {
		t.Fatalf("unexpected first page %+v", page)
	}
	var older msgPage
	e.expect(e.do("GET", "/matches/"+matchID+"/messages?limit=2&before="+*page.NextCursor, alice.token, nil), 200).json(t, &older)
	if len(older.Messages) != 1 || older.Messages[0].Body != "Salut 1" || older.NextCursor != nil {
		t.Fatalf("unexpected second page %+v", older)
	}
	e.expect(e.do("GET", "/matches/"+matchID+"/messages?limit=1000", alice.token, nil), 400)

	e.expect(e.do("POST", "/matches/"+matchID+"/read", alice.token, nil), 200)
	e.expect(e.do("GET", "/matches/unread-count", alice.token, nil), 200).json(t, &unread)
	if unread.Count != 0 {
		t.Fatalf("expected 0 unread after read, got %d", unread.Count)
	}
	e.expect(e.do("GET", "/matches/"+matchID+"/messages", bob.token, nil), 200).json(t, &page)
	if page.OtherLastReadAt == nil {
		t.Fatal("bob should see that alice read the conversation")
	}

	// Notifications: list and mark all read.
	var notifs struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
	}
	e.expect(e.do("GET", "/notifications", alice.token, nil), 200).json(t, &notifs)
	if len(notifs.Notifications) == 0 || notifs.Notifications[0].Type != "match" {
		t.Fatalf("alice should have a match notification: %+v", notifs)
	}
	e.expect(e.do("POST", "/notifications/read-all", alice.token, nil), 204)
	e.expect(e.do("GET", "/notifications/unread-count", alice.token, nil), 200).json(t, &unread)
	if unread.Count != 0 {
		t.Fatalf("expected no unread notifications, got %d", unread.Count)
	}

	// Unmatch removes the conversation for both members.
	e.expect(e.do("DELETE", "/matches/"+matchID, bob.token, nil), 204)
	e.expect(e.do("GET", "/matches/"+matchID+"/messages", alice.token, nil), 404)
	e.expect(e.do("GET", "/matches", alice.token, nil), 200).json(t, &ml)
	if len(ml.Matches) != 0 {
		t.Fatal("unmatched conversation must disappear")
	}
	if containsProfile(e.discover(alice.token), bob.id) {
		t.Fatal("unmatched members must not meet again")
	}
}

func TestConcurrentMutualLikesCreateOneMatch(t *testing.T) {
	e := setup(t)
	for i := 0; i < 5; i++ {
		lat, lng := region()
		a := e.onboard("ca", profileSpec{name: "Ana", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
		b := e.onboard("cb", profileSpec{name: "Ben", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
		var wg sync.WaitGroup
		results := make([]resp, 2)
		for j, pair := range [][2]member{{a, b}, {b, a}} {
			wg.Add(1)
			go func(j int, from, to member) {
				defer wg.Done()
				results[j] = e.do("POST", "/swipes", from.token, map[string]string{"targetId": to.id, "direction": "like"})
			}(j, pair[0], pair[1])
		}
		wg.Wait()
		matched := 0
		for _, r := range results {
			var s swipeRes
			r.json(t, &s)
			if s.Matched {
				matched++
			}
		}
		var count int
		_ = e.pool.QueryRow(context.Background(), `
			SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
		`, a.id, b.id).Scan(&count)
		if count != 1 || matched != 1 {
			t.Fatalf("expected exactly one match, got rows=%d matched responses=%d", count, matched)
		}
	}
}

func TestBlockAndReport(t *testing.T) {
	e := setup(t)
	lat, lng := region()
	eve := e.onboard("eve", profileSpec{name: "Eve", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	max := e.onboard("max", profileSpec{name: "Max", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	ian := e.onboard("ian", profileSpec{name: "Ian", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})

	e.expect(e.do("POST", "/swipes", eve.token, map[string]string{"targetId": max.id, "direction": "like"}), 200)
	var s swipeRes
	e.expect(e.do("POST", "/swipes", max.token, map[string]string{"targetId": eve.id, "direction": "like"}), 201).json(t, &s)
	e.expect(e.do("GET", "/profiles/"+max.id, eve.token, nil), 200)

	e.expect(e.do("POST", "/blocks", eve.token, map[string]string{"userId": eve.id}), 400)
	e.expect(e.do("POST", "/blocks", eve.token, map[string]string{"userId": max.id}), 204)
	e.expect(e.do("POST", "/blocks", eve.token, map[string]string{"userId": max.id}), 204) // idempotent
	e.expect(e.do("GET", "/matches/"+s.Match.ID+"/messages", max.token, nil), 404)
	e.expect(e.do("POST", "/matches/"+s.Match.ID+"/messages", max.token, map[string]string{"body": "hello?"}), 404)
	e.expect(e.do("GET", "/profiles/"+eve.id, max.token, nil), 404)
	e.expect(e.do("GET", "/profiles/"+max.id, eve.token, nil), 404)

	var blocks struct {
		Blocks []struct {
			UserID    string `json:"userId"`
			FirstName string `json:"firstName"`
		} `json:"blocks"`
	}
	e.expect(e.do("GET", "/blocks", eve.token, nil), 200).json(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].FirstName != "Max" {
		t.Fatalf("unexpected blocks %+v", blocks)
	}
	e.expect(e.do("DELETE", "/blocks/"+max.id, eve.token, nil), 204)
	e.expect(e.do("DELETE", "/blocks/"+max.id, eve.token, nil), 404)

	// Report: stored for moderation and implies a block in both directions.
	e.expect(e.do("POST", "/reports", eve.token, map[string]string{"userId": ian.id, "reason": "bad"}), 400)
	e.expect(e.do("POST", "/reports", eve.token, map[string]string{"userId": ian.id, "reason": "harassment", "details": "Messages insistants"}), 204)
	e.expect(e.do("POST", "/reports", eve.token, map[string]string{"userId": ian.id, "reason": "spam"}), 204)
	var reports int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2`, eve.id, ian.id).Scan(&reports)
	if reports != 1 {
		t.Fatalf("expected one open report, got %d", reports)
	}
	if containsProfile(e.discover(eve.token), ian.id) || containsProfile(e.discover(ian.token), eve.id) {
		t.Fatal("reported member must disappear from discovery on both sides")
	}
	r := e.expect(e.do("POST", "/swipes", ian.token, map[string]string{"targetId": eve.id, "direction": "like"}), 404)
	if r.code(t) != "not_found" {
		t.Fatalf("unexpected %s", r.body)
	}
}

func TestDeleteAccount(t *testing.T) {
	e := setup(t)
	lat, lng := region()
	una := e.onboard("una", profileSpec{name: "Una", gender: "woman", interestedIn: []string{"man"}, lat: lat, lng: lng})
	tom := e.onboard("tom", profileSpec{name: "Tom", gender: "man", interestedIn: []string{"woman"}, lat: lat, lng: lng})
	e.expect(e.do("POST", "/swipes", una.token, map[string]string{"targetId": tom.id, "direction": "like"}), 200)
	var s swipeRes
	e.expect(e.do("POST", "/swipes", tom.token, map[string]string{"targetId": una.id, "direction": "like"}), 201).json(t, &s)
	e.expect(e.do("POST", "/matches/"+s.Match.ID+"/messages", tom.token, map[string]string{"body": "Coucou"}), 201)

	var keys []string
	rows, _ := e.pool.Query(context.Background(), `SELECT storage_key FROM photos WHERE user_id = $1`, una.id)
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()

	ws := e.dialWS(t, tom.token)
	defer ws.Close()

	e.expect(e.do("DELETE", "/me", una.token, map[string]string{"password": "nope1234"}), 403)
	e.expect(e.do("DELETE", "/me", una.token, map[string]string{"password": "Password123"}), 204)
	if ev := readEvent(t, ws, "match.removed"); !strings.Contains(string(ev), s.Match.ID) {
		t.Fatalf("former match must be told the conversation is gone: %s", ev)
	}
	e.expect(e.do("GET", "/me", una.token, nil), 401)
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": una.email, "password": "Password123"}), 401)

	var ml struct {
		Matches []any `json:"matches"`
	}
	e.expect(e.do("GET", "/matches", tom.token, nil), 200).json(t, &ml)
	if len(ml.Matches) != 0 {
		t.Fatal("deleted member's conversations must be removed")
	}
	var leftovers int
	_ = e.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM profiles WHERE user_id = $1) + (SELECT COUNT(*) FROM photos WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM messages WHERE sender_id = $1) + (SELECT COUNT(*) FROM sessions WHERE user_id = $1)
	`, una.id).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("personal data must be deleted, %d rows left", leftovers)
	}
	for _, k := range keys {
		if _, err := os.Stat(fmt.Sprintf("%s/%s/%s", e.dir, k[:2], k)); !os.IsNotExist(err) {
			t.Fatalf("photo file %s must be deleted", k)
		}
	}
}

func TestRealtimeRejectsInvalidToken(t *testing.T) {
	e := setup(t)
	ws, _, err := websocket.DefaultDialer.Dial(strings.Replace(e.server.URL, "http", "ws", 1)+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.WriteJSON(map[string]string{"type": "auth", "token": "forged"})
	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err = ws.ReadMessage()
	if ce, ok := err.(*websocket.CloseError); !ok || ce.Code != 4401 {
		t.Fatalf("expected close 4401, got %v", err)
	}
}

func (e *env) dialWS(t *testing.T, token string) *websocket.Conn {
	t.Helper()
	ws, _, err := websocket.DefaultDialer.Dial(strings.Replace(e.server.URL, "http", "ws", 1)+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteJSON(map[string]string{"type": "auth", "token": token}); err != nil {
		t.Fatal(err)
	}
	readEvent(t, ws, "ready")
	return ws
}

func readEvent(t *testing.T, ws *websocket.Conn, eventType string) []byte {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		_ = ws.SetReadDeadline(deadline)
		_, data, err := ws.ReadMessage()
		if err != nil {
			t.Fatalf("waiting for %s: %v", eventType, err)
		}
		var ev struct{ Type string }
		_ = json.Unmarshal(data, &ev)
		if ev.Type == eventType {
			return data
		}
	}
}
