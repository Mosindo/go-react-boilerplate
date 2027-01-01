package main

// End-to-end HTTP tests against a real PostgreSQL database.
//
// They run when DATABASE_URL_TEST (preferred) or DATABASE_URL is set and are
// skipped otherwise. Every user created here uses the @it.meetsme.test
// domain and is deleted before and after each test.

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

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/safety"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testDomain = "@it.meetsme.test"

// captureMailer records sent emails so recovery codes can be read.
type captureMailer struct {
	mu   sync.Mutex
	last map[string]string
	gate chan struct{} // when set, delivery waits until it is closed
}

func (m *captureMailer) Send(_ context.Context, to, _, body string) error {
	if m.gate != nil {
		<-m.gate
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.last == nil {
		m.last = map[string]string{}
	}
	m.last[to] = body
	return nil
}

func (m *captureMailer) lastTo(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.last[to]
}

type env struct {
	t         *testing.T
	srv       *httptest.Server
	pool      *pgxpool.Pool
	mail      *captureMailer
	auth      *auth.Service
	uploadDir string
	push      *fakeExpo
	// waitForPushes blocks until the pushes triggered so far are sent.
	waitForPushes func()
}

func setup(t *testing.T) *env {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("integration tests need DATABASE_URL_TEST or DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	cleanup := func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM users WHERE email LIKE '%'||$1`, testDomain); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	}
	cleanup()

	uploadDir := t.TempDir()
	cfg := config.Config{Env: "test", JWTSecret: "integration-secret-0123456789-abcdefghij", UploadDir: uploadDir}
	expo := newFakeExpo(t)
	cfg.Push = config.PushConfig{Enabled: true, Endpoint: expo.srv.URL, MessageDelay: 300 * time.Millisecond}
	mail := &captureMailer{}
	application, err := newApp(cfg, pool, mail)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	srv := httptest.NewServer(application.router)
	t.Cleanup(func() {
		srv.Close()
		application.notifications.WaitForPushes()
		cleanup()
		pool.Close()
	})
	return &env{t: t, srv: srv, pool: pool, mail: mail, auth: application.auth, uploadDir: uploadDir,
		push: expo, waitForPushes: application.notifications.WaitForPushes}
}

type user struct {
	ID      string
	Email   string
	Access  string
	Refresh string
}

type resp struct {
	Status int
	Body   []byte
}

func (r resp) json(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
}

// recoveryCode returns the last code emailed to an address.
func (e *env) recoveryCode(email string) string {
	e.t.Helper()
	e.auth.WaitForMails()
	code := regexp.MustCompile(`\b\d{8}\b`).FindString(e.mail.lastTo(email))
	if code == "" {
		e.t.Fatalf("no recovery code sent: %q", e.mail.lastTo(email))
	}
	return code
}

func (e *env) do(method, path, token string, body any) resp {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.send(req)
}

func (e *env) send(req *http.Request) resp {
	e.t.Helper()
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return resp{Status: res.StatusCode, Body: b}
}

func (e *env) expect(r resp, status int, context string) {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: expected %d, got %d: %s", context, status, r.Status, r.Body)
	}
}

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s_%d%s", prefix, time.Now().UnixNano(), testDomain)
}

func (e *env) register(prefix string) user {
	e.t.Helper()
	email := uniqueEmail(prefix)
	r := e.do("POST", "/auth/register", "", map[string]string{"email": email, "password": "Password123"})
	e.expect(r, 201, "register "+prefix)
	var out struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		User         struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	r.json(e.t, &out)
	return user{ID: out.User.ID, Email: email, Access: out.AccessToken, Refresh: out.RefreshToken}
}

func testPNG(t *testing.T, w, h int, tint uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{tint, uint8(x), uint8(y), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (e *env) upload(method, path, token string, data []byte) resp {
	e.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("photo", "photo.png")
	fw.Write(data)
	mw.Close()
	req, _ := http.NewRequest(method, e.srv.URL+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	return e.send(req)
}

type photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

// onboard creates a complete profile with one photo and preferences.
func (e *env) onboard(u user, name, gender string, interestedIn []string, interests []string) {
	e.t.Helper()
	e.expect(e.do("PUT", "/me/profile", u.Access, map[string]string{
		"firstName": name, "birthdate": "1994-05-17", "gender": gender, "bio": "Bonjour", "city": "Testville",
	}), 200, "profile "+name)
	e.expect(e.do("PUT", "/me/preferences", u.Access, map[string]any{
		"interestedIn": interestedIn, "ageMin": 18, "ageMax": 99, "maxDistanceKm": 100,
	}), 200, "preferences "+name)
	// Place test users together on an otherwise empty spot (South Atlantic).
	e.expect(e.do("PUT", "/me/location", u.Access, map[string]float64{"latitude": -48.123456, "longitude": -30.654321}), 200, "location "+name)
	if interests != nil {
		e.expect(e.do("PUT", "/me/interests", u.Access, map[string]any{"interests": interests}), 200, "interests "+name)
	}
	e.expect(e.upload("POST", "/me/photos", u.Access, testPNG(e.t, 300, 400, 10)), 201, "photo "+name)
}

type card struct {
	UserID          string   `json:"userId"`
	FirstName       string   `json:"firstName"`
	Age             int      `json:"age"`
	DistanceKm      *int     `json:"distanceKm"`
	SharedInterests []string `json:"sharedInterests"`
	Photos          []photo  `json:"photos"`
}

func (e *env) feed(u user) []card {
	e.t.Helper()
	r := e.do("GET", "/discover?limit=20", u.Access, nil)
	e.expect(r, 200, "discover")
	var out struct {
		Profiles []card `json:"profiles"`
	}
	r.json(e.t, &out)
	return out.Profiles
}

func hasCard(cards []card, id string) bool {
	for _, c := range cards {
		if c.UserID == id {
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
		Profile        card   `json:"profile"`
	} `json:"match"`
}

func (e *env) swipe(u user, target, action string) swipeResult {
	e.t.Helper()
	r := e.do("POST", "/swipes", u.Access, map[string]string{"targetUserId": target, "action": action})
	e.expect(r, 200, "swipe "+action)
	var out swipeResult
	r.json(e.t, &out)
	return out
}

// ---------------------------------------------------------------------------

func TestHealthAndUnknownRoute(t *testing.T) {
	e := setup(t)
	e.expect(e.do("GET", "/health", "", nil), 200, "health")
	e.expect(e.do("GET", "/nope", "", nil), 404, "unknown route")
	r := e.do("GET", "/interests", "", nil)
	e.expect(r, 200, "interests")
	if !strings.Contains(string(r.Body), `"travel"`) {
		t.Fatalf("interest catalog missing: %s", r.Body)
	}
}

func TestAuthLifecycle(t *testing.T) {
	e := setup(t)
	u := e.register("auth")

	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": strings.ToUpper(u.Email), "password": "Password123"}), 409, "duplicate email (case-insensitive)")
	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": uniqueEmail("weak"), "password": "short"}), 400, "weak password")
	e.expect(e.do("POST", "/auth/register", "", map[string]string{"email": "not-an-email", "password": "Password123"}), 400, "invalid email")
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "WrongPass1"}), 401, "wrong password")
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": "nobody" + testDomain, "password": "Password123"}), 401, "unknown email")

	login := e.do("POST", "/auth/login", "", map[string]string{"email": "  " + u.Email + " ", "password": "Password123"})
	e.expect(login, 200, "login")

	me := e.do("GET", "/me", u.Access, nil)
	e.expect(me, 200, "me")
	var meBody map[string]any
	me.json(t, &meBody)
	if meBody["email"] != u.Email || meBody["hasProfile"] != false || meBody["profileComplete"] != false {
		t.Fatalf("unexpected /me: %v", meBody)
	}
	if strings.Contains(string(me.Body), "password") {
		t.Fatal("/me must never expose password data")
	}

	e.expect(e.do("GET", "/me", "", nil), 401, "missing token")
	e.expect(e.do("GET", "/me", "forged.token.value", nil), 401, "forged token")

	type tokenPair struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	refresh := func(token, context string) tokenPair {
		t.Helper()
		r := e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": token})
		e.expect(r, 200, context)
		var pair tokenPair
		r.json(t, &pair)
		return pair
	}
	lost := refresh(u.Refresh, "refresh")
	// The client never received that answer: it can only try the same token again.
	received := refresh(u.Refresh, "refresh after a lost response")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": lost.RefreshToken}), 401, "superseded refresh token")
	tokens := refresh(received.RefreshToken, "refresh with the new token")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": u.Refresh}), 401, "refresh token reuse once its successor was used")
	e.expect(e.do("POST", "/auth/logout", "", map[string]string{"refreshToken": tokens.RefreshToken}), 204, "logout")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": tokens.RefreshToken}), 401, "refresh after logout")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": received.RefreshToken}), 401, "previous refresh token after logout")
	e.expect(e.do("GET", "/me", tokens.AccessToken, nil), 401, "access token after logout")

	// The other device signed in above is not affected.
	var other struct {
		AccessToken string `json:"accessToken"`
	}
	login.json(t, &other)
	e.expect(e.do("GET", "/me", other.AccessToken, nil), 200, "other session after logout")
}

// A User-Agent is arbitrary bytes: it must never prevent someone from
// signing in.
func TestLoginAcceptsAnyUserAgent(t *testing.T) {
	e := setup(t)
	u := e.register("agent")
	for name, agent := range map[string]string{
		"invalid utf-8":       "x\xff\xfe",
		"rune cut at the cap": strings.Repeat("a", 511) + "é",
	} {
		body, _ := json.Marshal(map[string]string{"email": u.Email, "password": "Password123"})
		req, _ := http.NewRequest("POST", e.srv.URL+"/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", agent)
		e.expect(e.send(req), 200, name)
	}
}

func TestPasswordRecovery(t *testing.T) {
	e := setup(t)
	u := e.register("reset")

	e.expect(e.do("POST", "/auth/password/forgot", "", map[string]string{"email": "ghost" + testDomain}), 202, "forgot unknown email")
	e.expect(e.do("POST", "/auth/password/forgot", "", map[string]string{"email": u.Email}), 202, "forgot")
	code := e.recoveryCode(u.Email)

	wrong := "00000000"
	if code == wrong {
		wrong = "11111111"
	}
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": u.Email, "code": wrong, "password": "NewPassword9"}), 400, "wrong code")
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": u.Email, "code": code, "password": "NewPassword9"}), 204, "reset")
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": u.Email, "code": code, "password": "OtherPass9"}), 400, "code reuse")

	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": u.Refresh}), 401, "sessions revoked after reset")
	e.expect(e.do("GET", "/me", u.Access, nil), 401, "access token revoked after reset")
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "Password123"}), 401, "old password")
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "NewPassword9"}), 200, "new password")
}

func TestChangePassword(t *testing.T) {
	e := setup(t)
	u := e.register("change")
	login := e.do("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "Password123"})
	e.expect(login, 200, "second device")
	var other struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	login.json(t, &other)
	e.expect(e.do("POST", "/auth/password/forgot", "", map[string]string{"email": u.Email}), 202, "forgot")
	code := e.recoveryCode(u.Email)

	change := func(token, current, next string) resp {
		return e.do("PUT", "/me/password", token, map[string]string{"currentPassword": current, "newPassword": next})
	}
	e.expect(change("", "Password123", "NewPassword9"), 401, "anonymous")
	e.expect(change(u.Access, "WrongPass1", "NewPassword9"), 403, "wrong current password")
	e.expect(change(u.Access, "Password123", "short"), 400, "weak password")
	e.expect(change(u.Access, "Password123", "Password123"), 400, "same password")
	e.expect(e.do("GET", "/me", other.AccessToken, nil), 200, "refused changes sign nobody out")

	e.expect(change(u.Access, "Password123", "NewPassword9"), 204, "change")
	e.expect(e.do("GET", "/me", u.Access, nil), 200, "this device stays signed in")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": u.Refresh}), 200, "this device can refresh")
	e.expect(e.do("GET", "/me", other.AccessToken, nil), 401, "other device signed out")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": other.RefreshToken}), 401, "other device cannot refresh")
	e.expect(e.do("POST", "/auth/password/reset", "", map[string]string{"email": u.Email, "code": code, "password": "OtherPass9"}), 400, "pending recovery code is void")
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "Password123"}), 401, "old password")
	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": u.Email, "password": "NewPassword9"}), 200, "new password")
}

func TestProfileValidationAndPrivacy(t *testing.T) {
	e := setup(t)
	u := e.register("profile")

	e.expect(e.do("GET", "/me/profile", u.Access, nil), 404, "no profile yet")
	e.expect(e.do("GET", "/discover", u.Access, nil), 409, "discover without profile")
	underage := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	r := e.do("PUT", "/me/profile", u.Access, map[string]string{"firstName": "Kid", "birthdate": underage, "gender": "man"})
	e.expect(r, 400, "underage")
	if !strings.Contains(string(r.Body), "underage") {
		t.Fatalf("expected underage code: %s", r.Body)
	}
	e.expect(e.do("PUT", "/me/profile", u.Access, map[string]string{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "alien"}), 400, "invalid gender")
	e.expect(e.do("PUT", "/me/preferences", u.Access, map[string]any{"interestedIn": []string{"man"}, "ageMin": 18, "ageMax": 30, "maxDistanceKm": 10}), 409, "preferences before profile")

	e.onboard(u, "Léa", "woman", []string{"man"}, []string{"travel", "music"})
	e.expect(e.do("PUT", "/me/interests", u.Access, map[string]any{"interests": []string{"travel", "does_not_exist"}}), 400, "unknown interest")
	e.expect(e.do("PUT", "/me/preferences", u.Access, map[string]any{"interestedIn": []string{"man"}, "ageMin": 40, "ageMax": 30, "maxDistanceKm": 10}), 400, "bad age range")

	own := e.do("GET", "/me/profile", u.Access, nil)
	e.expect(own, 200, "own profile")
	var profile struct {
		Age         int  `json:"age"`
		Complete    bool `json:"complete"`
		HasLocation bool `json:"hasLocation"`
		Interests   []struct {
			Slug string `json:"slug"`
		} `json:"interests"`
	}
	own.json(t, &profile)
	if !profile.Complete || !profile.HasLocation || len(profile.Interests) != 2 || profile.Age < 30 {
		t.Fatalf("unexpected own profile: %s", own.Body)
	}

	// Coordinates are stored rounded to ~1 km.
	var lat, lon float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM profiles WHERE user_id = $1`, u.ID).Scan(&lat, &lon); err != nil {
		t.Fatal(err)
	}
	if lat != -48.12 || lon != -30.65 {
		t.Fatalf("coordinates must be rounded, got %v,%v", lat, lon)
	}

	other := e.register("viewer")
	e.onboard(other, "Marc", "man", []string{"woman"}, []string{"music"})
	pub := e.do("GET", "/profiles/"+u.ID, other.Access, nil)
	e.expect(pub, 200, "public profile")
	body := string(pub.Body)
	for _, forbidden := range []string{"birthdate", "latitude", "longitude", "email", "-48.12"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("public profile leaks %q: %s", forbidden, body)
		}
	}
	var pubCard card
	pub.json(t, &pubCard)
	if pubCard.DistanceKm == nil || *pubCard.DistanceKm != 1 || len(pubCard.SharedInterests) != 1 {
		t.Fatalf("expected approximate distance and shared interests: %s", body)
	}

	// Hiding the distance and pausing the profile are honored.
	e.expect(e.do("PUT", "/me/settings", u.Access, map[string]bool{"isVisible": false, "showDistance": false}), 200, "settings")
	e.expect(e.do("GET", "/profiles/"+u.ID, other.Access, nil), 404, "paused profile hidden")
	if hasCard(e.feed(other), u.ID) {
		t.Fatal("paused profile must not appear in discovery")
	}
	e.expect(e.do("PUT", "/me/settings", u.Access, map[string]bool{"isVisible": true, "showDistance": false}), 200, "settings")
	pub = e.do("GET", "/profiles/"+u.ID, other.Access, nil)
	pub.json(t, &pubCard)
	if pubCard.DistanceKm != nil {
		t.Fatal("distance must be hidden when showDistance is false")
	}
	e.expect(e.do("GET", "/profiles/not-a-uuid", other.Access, nil), 400, "invalid id")
}

func TestPhotosLifecycle(t *testing.T) {
	e := setup(t)
	u := e.register("photos")
	e.expect(e.upload("POST", "/me/photos", u.Access, testPNG(t, 300, 300, 1)), 409, "photo before profile")
	e.onboard(u, "Inès", "woman", []string{"man"}, nil)

	e.expect(e.upload("POST", "/me/photos", u.Access, []byte("<?php system($_GET['c']); ?>"+strings.Repeat(" ", 600))), 415, "script upload")
	e.expect(e.upload("POST", "/me/photos", u.Access, testPNG(t, 50, 50, 1)), 400, "too small")

	var list struct {
		Photos []photo `json:"photos"`
	}
	for i := 0; i < 5; i++ {
		r := e.upload("POST", "/me/photos", u.Access, testPNG(t, 250, 250, uint8(i*40)))
		e.expect(r, 201, "upload")
		r.json(t, &list)
	}
	if len(list.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(list.Photos))
	}
	e.expect(e.upload("POST", "/me/photos", u.Access, testPNG(t, 250, 250, 1)), 409, "photo limit")

	// Reorder: move the last photo first (it becomes the primary photo).
	ids := []string{list.Photos[5].ID}
	for _, p := range list.Photos[:5] {
		ids = append(ids, p.ID)
	}
	r := e.do("PUT", "/me/photos/order", u.Access, map[string]any{"photoIds": ids})
	e.expect(r, 200, "reorder")
	r.json(t, &list)
	if list.Photos[0].ID != ids[0] || list.Photos[0].Position != 0 {
		t.Fatalf("reorder not applied: %s", r.Body)
	}
	e.expect(e.do("PUT", "/me/photos/order", u.Access, map[string]any{"photoIds": ids[:3]}), 400, "partial order")

	// Signed media URL works without auth; a tampered one does not.
	media := e.do("GET", list.Photos[0].URL, "", nil)
	e.expect(media, 200, "media")
	if !bytes.HasPrefix(media.Body, []byte{0xFF, 0xD8}) {
		t.Fatal("served photo must be a JPEG")
	}
	e.expect(e.do("GET", strings.Replace(list.Photos[0].URL, "s=", "s=x", 1), "", nil), 403, "tampered media url")
	e.expect(e.do("GET", "/media/photos/"+list.Photos[0].ID, "", nil), 403, "unsigned media url")

	// Replace keeps the position, delete compacts positions.
	r = e.upload("PUT", "/me/photos/"+list.Photos[1].ID, u.Access, testPNG(t, 260, 260, 200))
	e.expect(r, 200, "replace")
	replacedID := list.Photos[1].ID
	r.json(t, &list)
	if list.Photos[1].ID == replacedID {
		t.Fatal("a replaced photo needs a new URL, the previous one is cached by clients")
	}
	r = e.do("DELETE", "/me/photos/"+list.Photos[0].ID, u.Access, nil)
	e.expect(r, 200, "delete")
	r.json(t, &list)
	if len(list.Photos) != 5 {
		t.Fatalf("expected 5 photos, got %d", len(list.Photos))
	}
	for i, p := range list.Photos {
		if p.Position != i {
			t.Fatalf("positions must stay contiguous: %s", r.Body)
		}
	}
	e.expect(e.do("GET", "/media/photos/"+ids[0]+"?"+strings.SplitN(list.Photos[0].URL, "?", 2)[1], "", nil), 403, "deleted photo")

	other := e.register("intruder")
	e.expect(e.do("DELETE", "/me/photos/"+list.Photos[0].ID, other.Access, nil), 409, "foreign photo (no profile)")
	e.onboard(other, "Zoé", "woman", []string{"man"}, nil)
	e.expect(e.do("DELETE", "/me/photos/"+list.Photos[0].ID, other.Access, nil), 404, "foreign photo")
}

func TestMatchingAndChat(t *testing.T) {
	e := setup(t)
	alice := e.register("alice")
	bob := e.register("bob")
	carol := e.register("carol")
	e.onboard(alice, "Alice", "woman", []string{"man"}, []string{"travel", "music"})
	e.onboard(bob, "Bob", "man", []string{"woman"}, []string{"music"})
	e.onboard(carol, "Carol", "woman", []string{"woman"}, nil)

	aliceFeed := e.feed(alice)
	if !hasCard(aliceFeed, bob.ID) || hasCard(aliceFeed, carol.ID) || hasCard(aliceFeed, alice.ID) {
		t.Fatalf("alice feed must contain only compatible people: %+v", aliceFeed)
	}
	if hasCard(e.feed(bob), carol.ID) {
		t.Fatal("carol is not interested in men and must not appear to bob")
	}

	// Realtime: bob listens on the websocket.
	events := e.listen(bob)

	if res := e.swipe(alice, bob.ID, "like"); res.Matched {
		t.Fatal("one-sided like must not match")
	}
	e.expect(e.do("POST", "/swipes", alice.Access, map[string]string{"targetUserId": bob.ID, "action": "like"}), 409, "duplicate like")
	e.expect(e.do("POST", "/swipes", alice.Access, map[string]string{"targetUserId": bob.ID, "action": "pass"}), 409, "change answer")
	e.expect(e.do("POST", "/swipes", alice.Access, map[string]string{"targetUserId": alice.ID, "action": "like"}), 400, "self like")
	e.expect(e.do("POST", "/swipes", alice.Access, map[string]string{"targetUserId": carol.ID, "action": "like"}), 404, "incompatible like")
	if hasCard(e.feed(alice), bob.ID) {
		t.Fatal("answered profiles must not reappear")
	}

	likes := e.do("GET", "/likes", bob.Access, nil)
	e.expect(likes, 200, "likes")
	if !strings.Contains(string(likes.Body), alice.ID) {
		t.Fatalf("bob should see alice's like: %s", likes.Body)
	}
	events.waitFor(t, "notification.new")
	var likeNotifs int
	e.pool.QueryRow(context.Background(), `SELECT count(*) FROM notifications WHERE user_id = $1 AND type = 'like.received'`, bob.ID).Scan(&likeNotifs)
	if likeNotifs != 1 {
		t.Fatalf("expected one like notification, got %d", likeNotifs)
	}

	res := e.swipe(bob, alice.ID, "like")
	if !res.Matched || res.Match == nil || res.Match.ConversationID == "" || res.Match.Profile.UserID != alice.ID {
		t.Fatalf("mutual like must match: %+v", res)
	}
	convID := res.Match.ConversationID
	events.waitFor(t, "match.new")

	var matches int
	e.pool.QueryRow(context.Background(), `SELECT count(*) FROM matches WHERE user_a_id IN ($1::uuid,$2::uuid) AND user_b_id IN ($1::uuid,$2::uuid)`, alice.ID, bob.ID).Scan(&matches)
	if matches != 1 {
		t.Fatalf("expected exactly one match, got %d", matches)
	}
	likes = e.do("GET", "/likes", bob.Access, nil)
	if strings.Contains(string(likes.Body), alice.ID) {
		t.Fatal("answered like must leave the likes list")
	}

	// Conversations for both members.
	for _, u := range []user{alice, bob} {
		r := e.do("GET", "/conversations", u.Access, nil)
		e.expect(r, 200, "conversations")
		if !strings.Contains(string(r.Body), convID) {
			t.Fatalf("conversation missing for %s: %s", u.Email, r.Body)
		}
	}

	// Messaging and permissions.
	e.expect(e.do("POST", "/conversations/"+convID+"/messages", alice.Access, map[string]string{"body": "   "}), 400, "empty message")
	sent := e.do("POST", "/conversations/"+convID+"/messages", alice.Access, map[string]string{"body": "Salut Bob 👋"})
	e.expect(sent, 201, "send")
	events.waitFor(t, "message.new")

	e.expect(e.do("GET", "/conversations/"+convID+"/messages", carol.Access, nil), 404, "outsider read")
	e.expect(e.do("POST", "/conversations/"+convID+"/messages", carol.Access, map[string]string{"body": "intrusion"}), 404, "outsider send")
	e.expect(e.do("GET", "/conversations/"+convID, carol.Access, nil), 404, "outsider get")

	var convs struct {
		Conversations []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			LastMessage *struct {
				Body string `json:"body"`
			} `json:"lastMessage"`
		} `json:"conversations"`
	}
	r := e.do("GET", "/conversations", bob.Access, nil)
	r.json(t, &convs)
	if convs.Conversations[0].UnreadCount != 1 || convs.Conversations[0].LastMessage == nil || convs.Conversations[0].LastMessage.Body != "Salut Bob 👋" {
		t.Fatalf("unexpected conversation summary: %s", r.Body)
	}

	msgs := e.do("GET", "/conversations/"+convID+"/messages", bob.Access, nil)
	e.expect(msgs, 200, "messages")
	e.expect(e.do("POST", "/conversations/"+convID+"/read", bob.Access, nil), 204, "read")
	r = e.do("GET", "/conversations", bob.Access, nil)
	r.json(t, &convs)
	if convs.Conversations[0].UnreadCount != 0 {
		t.Fatalf("expected no unread after read: %s", r.Body)
	}
	var thread struct {
		PeerLastReadAt *time.Time `json:"peerLastReadAt"`
	}
	e.do("GET", "/conversations/"+convID+"/messages", alice.Access, nil).json(t, &thread)
	if thread.PeerLastReadAt == nil {
		t.Fatal("alice should see that bob read the conversation")
	}

	// Pagination over messages.
	for i := 0; i < 4; i++ {
		e.expect(e.do("POST", "/conversations/"+convID+"/messages", bob.Access, map[string]string{"body": fmt.Sprintf("msg %d", i)}), 201, "send page")
	}
	var page struct {
		Messages   []struct{ ID string } `json:"messages"`
		NextCursor *string               `json:"nextCursor"`
	}
	e.do("GET", "/conversations/"+convID+"/messages?limit=3", alice.Access, nil).json(t, &page)
	if len(page.Messages) != 3 || page.NextCursor == nil {
		t.Fatalf("expected a first page of 3 with cursor")
	}
	e.do("GET", "/conversations/"+convID+"/messages?limit=3&cursor="+*page.NextCursor, alice.Access, nil).json(t, &page)
	if len(page.Messages) != 2 || page.NextCursor != nil {
		t.Fatalf("expected a last page of 2, got %d", len(page.Messages))
	}

	// Local deletion hides the conversation only for the caller.
	e.expect(e.do("DELETE", "/conversations/"+convID, alice.Access, nil), 204, "hide")
	if strings.Contains(string(e.do("GET", "/conversations", alice.Access, nil).Body), convID) {
		t.Fatal("hidden conversation must leave alice's list")
	}
	if !strings.Contains(string(e.do("GET", "/conversations", bob.Access, nil).Body), convID) {
		t.Fatal("hiding must not affect bob")
	}
	e.expect(e.do("POST", "/conversations/"+convID+"/messages", bob.Access, map[string]string{"body": "tu es là ?"}), 201, "send after hide")
	if !strings.Contains(string(e.do("GET", "/conversations", alice.Access, nil).Body), convID) {
		t.Fatal("a new message must bring the conversation back")
	}
	var afterHide struct {
		Messages []struct{ Body string } `json:"messages"`
	}
	e.do("GET", "/conversations/"+convID+"/messages", alice.Access, nil).json(t, &afterHide)
	if len(afterHide.Messages) != 1 || afterHide.Messages[0].Body != "tu es là ?" {
		t.Fatalf("history deleted by alice must stay deleted for her, got %d messages", len(afterHide.Messages))
	}
	var bobThread struct {
		Messages []struct{ Body string } `json:"messages"`
	}
	e.do("GET", "/conversations/"+convID+"/messages?limit=50", bob.Access, nil).json(t, &bobThread)
	if len(bobThread.Messages) < 2 {
		t.Fatal("alice's local deletion must not remove bob's history")
	}

	// Notifications.
	var notifs struct {
		Notifications []struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		} `json:"notifications"`
	}
	e.do("GET", "/notifications", alice.Access, nil).json(t, &notifs)
	if len(notifs.Notifications) == 0 || notifs.Notifications[0].Type != "match.new" {
		t.Fatalf("alice should be notified of the match: %+v", notifs)
	}
	e.expect(e.do("POST", "/notifications/"+notifs.Notifications[0].ID+"/read", bob.Access, nil), 404, "foreign notification")
	e.expect(e.do("POST", "/notifications/"+notifs.Notifications[0].ID+"/read", alice.Access, nil), 204, "read notification")
	e.expect(e.do("POST", "/notifications/read-all", bob.Access, nil), 204, "read all")
	var unread struct {
		Unread int `json:"unread"`
	}
	e.do("GET", "/notifications/unread-count", bob.Access, nil).json(t, &unread)
	if unread.Unread != 0 {
		t.Fatalf("expected 0 unread, got %d", unread.Unread)
	}

	// Unmatch closes the conversation for both.
	e.expect(e.do("DELETE", "/matches/"+res.Match.MatchID, carol.Access, nil), 404, "outsider unmatch")
	e.expect(e.do("DELETE", "/matches/"+res.Match.MatchID, alice.Access, nil), 204, "unmatch")
	e.expect(e.do("GET", "/conversations/"+convID+"/messages", bob.Access, nil), 404, "conversation closed")
	events.waitFor(t, "match.removed")
	if hasCard(e.feed(bob), alice.ID) {
		t.Fatal("unmatched people must not reappear in discovery")
	}
}

func TestConcurrentMutualLikesCreateOneMatch(t *testing.T) {
	e := setup(t)
	for round := 0; round < 5; round++ {
		a := e.register("race_a")
		b := e.register("race_b")
		e.onboard(a, "Ana", "woman", []string{"man"}, nil)
		e.onboard(b, "Ben", "man", []string{"woman"}, nil)

		var wg sync.WaitGroup
		results := make([]bool, 2)
		for i, pair := range [][2]user{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i int, from, to user) {
				defer wg.Done()
				r := e.do("POST", "/swipes", from.Access, map[string]string{"targetUserId": to.ID, "action": "like"})
				var out swipeResult
				json.Unmarshal(r.Body, &out)
				results[i] = out.Matched
			}(i, pair[0], pair[1])
		}
		wg.Wait()

		var matches, convs int
		e.pool.QueryRow(context.Background(), `
			SELECT count(*), (SELECT count(*) FROM conversations c JOIN matches m2 ON m2.id = c.match_id
			                  WHERE m2.user_a_id = LEAST($1::uuid,$2::uuid) AND m2.user_b_id = GREATEST($1::uuid,$2::uuid))
			FROM matches WHERE user_a_id = LEAST($1::uuid,$2::uuid) AND user_b_id = GREATEST($1::uuid,$2::uuid)
		`, a.ID, b.ID).Scan(&matches, &convs)
		if matches != 1 || convs != 1 {
			t.Fatalf("round %d: expected 1 match and 1 conversation, got %d/%d", round, matches, convs)
		}
		if results[0] == results[1] {
			t.Fatalf("round %d: exactly one swipe should report the match, got %v", round, results)
		}
	}
}

func TestBlockAndReport(t *testing.T) {
	e := setup(t)
	dana := e.register("dana")
	eric := e.register("eric")
	fred := e.register("fred")
	e.onboard(dana, "Dana", "woman", []string{"man"}, nil)
	e.onboard(eric, "Eric", "man", []string{"woman"}, nil)
	e.onboard(fred, "Fred", "man", []string{"woman"}, nil)

	e.swipe(dana, eric.ID, "like")
	res := e.swipe(eric, dana.ID, "like")
	if !res.Matched {
		t.Fatal("expected match")
	}
	convID := res.Match.ConversationID

	e.expect(e.do("POST", "/blocks", dana.Access, map[string]string{"userId": dana.ID}), 400, "self block")
	e.expect(e.do("POST", "/blocks", dana.Access, map[string]string{"userId": "00000000-0000-0000-0000-000000000000"}), 404, "unknown user")
	e.expect(e.do("POST", "/blocks", dana.Access, map[string]string{"userId": eric.ID}), 204, "block")
	e.expect(e.do("POST", "/blocks", dana.Access, map[string]string{"userId": eric.ID}), 204, "block idempotent")

	e.expect(e.do("GET", "/conversations/"+convID+"/messages", eric.Access, nil), 404, "blocked conversation (blocked side)")
	e.expect(e.do("POST", "/conversations/"+convID+"/messages", eric.Access, map[string]string{"body": "hey"}), 404, "blocked send")
	e.expect(e.do("GET", "/profiles/"+dana.ID, eric.Access, nil), 404, "blocked profile")
	e.expect(e.do("GET", "/profiles/"+eric.ID, dana.Access, nil), 404, "blocker cannot see blocked profile")
	if strings.Contains(string(e.do("GET", "/conversations", dana.Access, nil).Body), convID) {
		t.Fatal("blocked conversation must disappear")
	}

	blocks := e.do("GET", "/blocks", dana.Access, nil)
	e.expect(blocks, 200, "list blocks")
	if !strings.Contains(string(blocks.Body), eric.ID) {
		t.Fatalf("block list should contain eric: %s", blocks.Body)
	}
	e.expect(e.do("DELETE", "/blocks/"+eric.ID, dana.Access, nil), 204, "unblock")
	e.expect(e.do("GET", "/conversations/"+convID+"/messages", eric.Access, nil), 404, "match stays ended after unblock")

	// Reporting validates input, stores the report and blocks.
	e.expect(e.do("POST", "/reports", dana.Access, map[string]string{"userId": fred.ID, "reason": "because"}), 400, "invalid reason")
	e.expect(e.do("POST", "/reports", dana.Access, map[string]string{"userId": fred.ID, "reason": "fake_profile", "details": "photos volées"}), 201, "report")
	e.expect(e.do("POST", "/reports", dana.Access, map[string]string{"userId": fred.ID, "reason": "scam"}), 201, "report again (upsert)")
	var reports int
	e.pool.QueryRow(context.Background(), `SELECT count(*) FROM reports WHERE reporter_id = $1 AND reported_id = $2`, dana.ID, fred.ID).Scan(&reports)
	if reports != 1 {
		t.Fatalf("expected one report row, got %d", reports)
	}
	if hasCard(e.feed(fred), dana.ID) || hasCard(e.feed(dana), fred.ID) {
		t.Fatal("reported users are blocked both ways in discovery")
	}
	e.expect(e.do("POST", "/swipes", fred.Access, map[string]string{"targetUserId": dana.ID, "action": "like"}), 404, "like blocked user")

	// Three distinct reporters hide the profile from discovery automatically.
	viewer := e.register("viewer")
	e.onboard(viewer, "Vera", "woman", []string{"man"}, nil)
	if !hasCard(e.feed(viewer), fred.ID) {
		t.Fatal("fred should be discoverable before reports")
	}
	for i := 0; i < 2; i++ {
		reporter := e.register(fmt.Sprintf("reporter%d", i))
		e.onboard(reporter, "Rita", "woman", []string{"man"}, nil)
		e.expect(e.do("POST", "/reports", reporter.Access, map[string]string{"userId": fred.ID, "reason": "harassment"}), 201, "report")
	}
	if hasCard(e.feed(viewer), fred.ID) {
		t.Fatal("a profile reported by 3 members must be hidden pending review")
	}

	// The reported user cannot lift the hold with their own visibility switch.
	settings := e.do("PUT", "/me/settings", fred.Access, map[string]bool{"isVisible": true, "showDistance": true})
	e.expect(settings, 200, "toggle visibility while held")
	if !strings.Contains(string(settings.Body), `"underReview":true`) {
		t.Fatalf("owner should be told about the review: %s", settings.Body)
	}
	if hasCard(e.feed(viewer), fred.ID) {
		t.Fatal("a held profile must not reappear when its owner toggles visibility")
	}
	e.expect(e.do("GET", "/profiles/"+fred.ID, viewer.Access, nil), 404, "held profile by id")
	e.expect(e.do("POST", "/swipes", viewer.Access, map[string]string{"targetUserId": fred.ID, "action": "like"}), 404, "like held profile")
}

func TestReportEndsMatchInRealtime(t *testing.T) {
	e := setup(t)
	gina := e.register("gina")
	hugo := e.register("hugo")
	e.onboard(gina, "Gina", "woman", []string{"man"}, nil)
	e.onboard(hugo, "Hugo", "man", []string{"woman"}, nil)
	e.swipe(gina, hugo.ID, "like")
	if !e.swipe(hugo, gina.ID, "like").Matched {
		t.Fatal("expected match")
	}
	stream := e.listen(hugo)
	e.expect(e.do("POST", "/reports", gina.Access, map[string]string{"userId": hugo.ID, "reason": "harassment"}), 201, "report")
	stream.waitFor(t, "match.removed")
}

func TestPasswordResetAttemptsAreCapped(t *testing.T) {
	e := setup(t)
	u := e.register("brute")
	ctx := context.Background()
	repo := auth.NewPGRepository(e.pool)
	if ok, err := repo.CreateResetCode(ctx, u.ID, "hash", time.Now().Add(time.Minute), 0); err != nil || !ok {
		t.Fatalf("create code: %v %v", ok, err)
	}
	code, err := repo.ActiveResetCode(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var claimed atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := repo.ClaimResetAttempt(ctx, code.ID, 5); err == nil && ok {
				claimed.Add(1)
			}
		}()
	}
	wg.Wait()
	if claimed.Load() != 5 {
		t.Fatalf("expected exactly 5 attempts, got %d", claimed.Load())
	}
}

func TestPurgeExpiredKeepsActiveSessions(t *testing.T) {
	e := setup(t)
	stale := e.register("stale")
	live := e.register("live")
	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `UPDATE sessions SET expires_at = NOW() - INTERVAL '1 minute' WHERE user_id = $1`, stale.ID); err != nil {
		t.Fatal(err)
	}
	if err := auth.NewPGRepository(e.pool).PurgeExpired(ctx); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, stale.ID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("expired session should be purged: %d %v", left, err)
	}
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": live.Refresh}), 200, "active session survives")
}

func TestDeleteAccountRemovesData(t *testing.T) {
	e := setup(t)
	gina := e.register("gina")
	hugo := e.register("hugo")
	e.onboard(gina, "Gina", "woman", []string{"man"}, []string{"travel"})
	e.onboard(hugo, "Hugo", "man", []string{"woman"}, nil)
	e.swipe(gina, hugo.ID, "like")
	res := e.swipe(hugo, gina.ID, "like")
	e.expect(e.do("POST", "/conversations/"+res.Match.ConversationID+"/messages", gina.Access, map[string]string{"body": "bye"}), 201, "send")

	var key string
	e.pool.QueryRow(context.Background(), `SELECT storage_key FROM photos WHERE user_id = $1`, gina.ID).Scan(&key)
	if _, err := os.Stat(e.uploadDir + "/" + key); err != nil {
		t.Fatalf("photo file should exist: %v", err)
	}

	e.expect(e.do("DELETE", "/me", gina.Access, map[string]string{"password": "nope-wrong1"}), 403, "wrong password")
	e.expect(e.do("DELETE", "/me", gina.Access, map[string]string{"password": "Password123"}), 204, "delete account")

	e.expect(e.do("POST", "/auth/login", "", map[string]string{"email": gina.Email, "password": "Password123"}), 401, "login after delete")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]string{"refreshToken": gina.Refresh}), 401, "refresh after delete")
	e.expect(e.do("GET", "/me", gina.Access, nil), 401, "me after delete")
	e.expect(e.do("GET", "/conversations/"+res.Match.ConversationID+"/messages", hugo.Access, nil), 404, "partner conversation gone")

	var leftovers int
	e.pool.QueryRow(context.Background(), `
		SELECT (SELECT count(*) FROM profiles WHERE user_id = $1)
		     + (SELECT count(*) FROM photos WHERE user_id = $1)
		     + (SELECT count(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT count(*) FROM messages WHERE sender_id = $1)
		     + (SELECT count(*) FROM user_interests WHERE user_id = $1)
		     + (SELECT count(*) FROM sessions WHERE user_id = $1)
	`, gina.ID).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("expected all personal rows deleted, %d remain", leftovers)
	}
	if _, err := os.Stat(e.uploadDir + "/" + key); !os.IsNotExist(err) {
		t.Fatalf("photo file should be deleted, stat err=%v", err)
	}
}

func TestRateLimitOnLogin(t *testing.T) {
	e := setup(t)
	limited := false
	for i := 0; i < 30; i++ {
		r := e.do("POST", "/auth/login", "", map[string]string{"email": "brute" + testDomain, "password": "Password123"})
		if r.Status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("login must be rate limited")
	}
}

// ---------------------------------------------------------------------------
// WebSocket helper

type eventStream struct {
	mu     sync.Mutex
	events []string
	conn   *websocket.Conn
	closed chan struct{} // closed when the server ends the connection
}

func (e *env) listen(u user) *eventStream {
	e.t.Helper()
	url := "ws" + strings.TrimPrefix(e.srv.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		e.t.Fatalf("ws dial: %v", err)
	}
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": u.Access}); err != nil {
		e.t.Fatal(err)
	}
	s := &eventStream{conn: conn, closed: make(chan struct{})}
	go func() {
		defer close(s.closed)
		for {
			var evt struct {
				Type string `json:"type"`
			}
			if err := conn.ReadJSON(&evt); err != nil {
				return
			}
			s.mu.Lock()
			s.events = append(s.events, evt.Type)
			s.mu.Unlock()
		}
	}()
	e.t.Cleanup(func() { conn.Close() })
	s.waitFor(e.t, "ready")
	return s
}

func (s *eventStream) waitFor(t *testing.T, eventType string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		for i, evt := range s.events {
			if evt == eventType {
				s.events = append(s.events[:i], s.events[i+1:]...)
				s.mu.Unlock()
				return
			}
		}
		s.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for realtime event %q", eventType)
}

func TestLikeNotificationsAreCollapsed(t *testing.T) {
	e := setup(t)
	target := e.register("popular")
	e.onboard(target, "Paul", "man", []string{"woman"}, nil)
	for i := 0; i < 3; i++ {
		fan := e.register(fmt.Sprintf("fan%d", i))
		e.onboard(fan, "Fanny", "woman", []string{"man"}, nil)
		e.swipe(fan, target.ID, "like")
	}
	var total, unread int
	e.pool.QueryRow(context.Background(), `
		SELECT count(*), count(*) FILTER (WHERE NOT is_read) FROM notifications WHERE user_id = $1 AND type = 'like.received'
	`, target.ID).Scan(&total, &unread)
	if total != 1 || unread != 1 {
		t.Fatalf("expected a single collapsed like notification, got total=%d unread=%d", total, unread)
	}
	likes := e.do("GET", "/likes", target.Access, nil)
	var body struct {
		Profiles []card `json:"profiles"`
	}
	likes.json(t, &body)
	if len(body.Profiles) != 3 {
		t.Fatalf("all 3 likes must still be listed, got %d", len(body.Profiles))
	}
}

// matchPair onboards two compatible people and matches them.
func (e *env) matchPair() (user, user, string) {
	e.t.Helper()
	a, b := e.register("paira"), e.register("pairb")
	e.onboard(a, "Ada", "woman", []string{"man"}, nil)
	e.onboard(b, "Ben", "man", []string{"woman"}, nil)
	e.swipe(a, b.ID, "like")
	res := e.swipe(b, a.ID, "like")
	if !res.Matched {
		e.t.Fatal("expected match")
	}
	return a, b, res.Match.ConversationID
}

func TestMessageIsRefusedWhenMatchEndsMeanwhile(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	a, _, convID := e.matchPair()

	// End the match in a transaction that commits after the message request
	// has passed its first access check.
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		UPDATE matches SET unmatched_at = NOW() WHERE id = (SELECT match_id FROM conversations WHERE id = $1)
	`, convID); err != nil {
		t.Fatal(err)
	}
	done := make(chan resp, 1)
	go func() {
		done <- e.do("POST", "/conversations/"+convID+"/messages", a.Access, map[string]string{"body": "too late"})
	}()
	select {
	case r := <-done:
		t.Fatalf("message must wait for the match update, got %d %s", r.Status, r.Body)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	e.expect(<-done, 404, "message after unmatch")
	var count int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM messages WHERE conversation_id = $1`, convID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("no message must be stored, got %d (%v)", count, err)
	}
}

func TestDeleteAccountRemovesPhotoUploadedMeanwhile(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	u := e.register("racer")
	e.onboard(u, "Rae", "woman", []string{"man"}, nil)

	// Same steps as an upload in flight: file written, row not committed yet.
	key := "photos/" + u.ID + "/inflight.jpg"
	file := e.uploadDir + "/" + key
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM profiles WHERE user_id = $1 FOR UPDATE`, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
		VALUES ($1, $2, 'image/jpeg', 1, 1, 1, 5)
	`, u.ID, key); err != nil {
		t.Fatal(err)
	}
	done := make(chan resp, 1)
	go func() { done <- e.do("DELETE", "/me", u.Access, map[string]string{"password": "Password123"}) }()
	time.Sleep(500 * time.Millisecond)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	e.expect(<-done, 204, "delete account")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("the photo uploaded meanwhile must be deleted, stat err=%v", err)
	}
}

func TestRestoreDismissesOpenReports(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	target := e.register("cleared")
	e.onboard(target, "Cleo", "woman", []string{"man"}, nil)
	report := func(n int) {
		t.Helper()
		for i := 0; i < n; i++ {
			r := e.register("reporter")
			e.expect(e.do("POST", "/reports", r.Access, map[string]string{"userId": target.ID, "reason": "other"}), 201, "report")
		}
	}
	held := func() bool {
		t.Helper()
		var h bool
		if err := e.pool.QueryRow(ctx, `SELECT moderation_hidden_at IS NOT NULL FROM profiles WHERE user_id = $1`, target.ID).Scan(&h); err != nil {
			t.Fatal(err)
		}
		return h
	}
	report(3)
	if !held() {
		t.Fatal("three reports must hold the profile")
	}
	if err := safety.NewPGRepository(e.pool).Restore(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	report(1)
	if held() {
		t.Fatal("one new report must not hide a cleared profile again")
	}
	report(2)
	if !held() {
		t.Fatal("three new reports must hold the profile again")
	}
}

// A slow mail server must not delay the answer: that would tell registered
// emails from unknown ones.
func TestForgotPasswordDoesNotWaitForMail(t *testing.T) {
	e := setup(t)
	u := e.register("slowmail")
	e.mail.gate = make(chan struct{})

	answered := make(chan int, 1)
	go func() {
		answered <- e.do("POST", "/auth/password/forgot", "", map[string]string{"email": u.Email}).Status
	}()
	select {
	case status := <-answered:
		if status != 202 {
			t.Errorf("expected 202, got %d", status)
		}
	case <-time.After(5 * time.Second):
		t.Error("the answer waited for the mail server")
	}
	close(e.mail.gate)
	e.recoveryCode(u.Email)
}

func TestHiddenProfilesCannotDiscoverOrLike(t *testing.T) {
	e := setup(t)
	iris := e.register("iris")
	hugo := e.register("hugo")
	e.onboard(iris, "Iris", "woman", []string{"man"}, nil)
	e.onboard(hugo, "Hugo", "man", []string{"woman"}, nil)

	like := map[string]string{"targetUserId": iris.ID, "action": "like"}
	expectRefused := func(code string) {
		t.Helper()
		for _, r := range []resp{e.do("POST", "/swipes", hugo.Access, like), e.do("GET", "/discover", hugo.Access, nil)} {
			e.expect(r, 409, code)
			if !strings.Contains(string(r.Body), code) {
				t.Fatalf("expected %s, got %s", code, r.Body)
			}
		}
	}

	e.expect(e.do("PUT", "/me/settings", hugo.Access, map[string]bool{"isVisible": false, "showDistance": true}), 200, "pause")
	expectRefused("profile_paused")
	e.expect(e.do("PUT", "/me/settings", hugo.Access, map[string]bool{"isVisible": true, "showDistance": true}), 200, "resume")

	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `UPDATE profiles SET moderation_hidden_at = NOW() WHERE user_id = $1`, hugo.ID); err != nil {
		t.Fatal(err)
	}
	expectRefused("profile_under_review")
	var notified int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1`, iris.ID).Scan(&notified); err != nil {
		t.Fatal(err)
	}
	if notified != 0 {
		t.Fatalf("a refused like must not notify anyone, got %d notifications", notified)
	}

	if err := safety.NewPGRepository(e.pool).Restore(ctx, hugo.ID); err != nil {
		t.Fatal(err)
	}
	e.swipe(hugo, iris.ID, "like")
}

func TestJSONBodyIsCappedWhateverTheContentType(t *testing.T) {
	e := setup(t)
	body := `{"email":"` + strings.Repeat("a", 2<<20) + `"}`
	for _, contentType := range []string{"application/json", "multipart/form-data; boundary=x"} {
		req, _ := http.NewRequest("POST", e.srv.URL+"/auth/login", strings.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		e.expect(e.send(req), 413, contentType)
	}
}

func TestSignOutClosesOnlyItsOwnRealtimeConnection(t *testing.T) {
	e := setup(t)
	phone := e.register("devices")
	var out struct {
		AccessToken string `json:"accessToken"`
	}
	e.do("POST", "/auth/login", "", map[string]string{"email": phone.Email, "password": "Password123"}).json(t, &out)
	tablet := user{ID: phone.ID, Access: out.AccessToken}
	phoneStream, tabletStream := e.listen(phone), e.listen(tablet)

	e.expect(e.do("POST", "/auth/logout", "", map[string]string{"refreshToken": phone.Refresh}), 204, "logout")
	select {
	case <-phoneStream.closed:
	case <-time.After(3 * time.Second):
		t.Fatal("the signed-out device must stop receiving events")
	}
	select {
	case <-tabletStream.closed:
		t.Fatal("other devices must stay connected")
	case <-time.After(200 * time.Millisecond):
	}
	e.expect(e.do("POST", "/auth/logout", "", map[string]string{"refreshToken": phone.Refresh}), 204, "logout is idempotent")
}

func TestBannedEmailCannotSignUpAgain(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	reporter, banned, _ := e.matchPair()
	leaver := e.register("leaver")
	e.expect(e.do("POST", "/reports", reporter.Access, map[string]string{"userId": banned.ID, "reason": "scam"}), 201, "report")
	var reportID string
	if err := e.pool.QueryRow(ctx, `SELECT id FROM reports WHERE reported_id = $1`, banned.ID).Scan(&reportID); err != nil {
		t.Fatal(err)
	}

	repo := auth.NewPGRepository(e.pool)
	if _, err := repo.BanUser(ctx, banned.ID); err != nil {
		t.Fatal(err)
	}
	signUp := func(email string) resp {
		return e.do("POST", "/auth/register", "", map[string]string{"email": email, "password": "Password123"})
	}
	e.expect(e.do("GET", "/me", banned.Access, nil), 401, "banned session")
	e.expect(signUp(strings.ToUpper(banned.Email)), 403, "banned email, other case")
	var status string
	if err := e.pool.QueryRow(ctx, `SELECT status FROM reports WHERE id = $1`, reportID).Scan(&status); err != nil || status != "actioned" {
		t.Fatalf("report should be actioned, got %q %v", status, err)
	}

	if found, err := repo.UnbanEmail(ctx, banned.Email); err != nil || !found {
		t.Fatalf("unban: %v %v", found, err)
	}
	e.expect(signUp(banned.Email), 201, "sign-up after unban")

	// Leaving by choice is not a ban.
	e.expect(e.do("DELETE", "/me", leaver.Access, map[string]string{"password": "Password123"}), 204, "delete own account")
	e.expect(signUp(leaver.Email), 201, "sign-up after leaving")
}

func TestEndedMatchCanStillBeReported(t *testing.T) {
	e := setup(t)
	victim, harasser, conv := e.matchPair()
	stranger := e.register("stranger")
	type ended struct {
		Matches []struct {
			MatchID   string `json:"matchId"`
			UserID    string `json:"userId"`
			FirstName string `json:"firstName"`
		} `json:"matches"`
	}
	list := func(u user) ended {
		r := e.do("GET", "/matches/ended", u.Access, nil)
		e.expect(r, 200, "ended matches")
		var body ended
		r.json(t, &body)
		return body
	}
	if got := list(victim); len(got.Matches) != 0 {
		t.Fatalf("an active match is not an ended one: %+v", got)
	}

	for _, m := range []struct {
		from user
		body string
	}{{victim, "hello"}, {harasser, "something awful"}} {
		e.expect(e.do("POST", "/conversations/"+conv+"/messages", m.from.Access, map[string]string{"body": m.body}), 201, "send")
	}
	var matchID string
	if err := e.pool.QueryRow(context.Background(), `SELECT match_id FROM conversations WHERE id = $1`, conv).Scan(&matchID); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("DELETE", "/matches/"+matchID, harasser.Access, nil), 204, "harasser unmatches")

	got := list(victim)
	if len(got.Matches) != 1 || got.Matches[0].UserID != harasser.ID || got.Matches[0].FirstName != "Ben" {
		t.Fatalf("victim should see the ended match: %+v", got)
	}
	if other := list(stranger); len(other.Matches) != 0 {
		t.Fatalf("a stranger must not see it: %+v", other)
	}
	e.expect(e.do("POST", "/reports", victim.Access, map[string]string{"userId": harasser.ID, "reason": "harassment"}), 201, "report")
	if got := list(victim); len(got.Matches) != 0 {
		t.Fatalf("a reported person leaves the list: %+v", got)
	}

	var reportID string
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM reports WHERE reporter_id = $1`, victim.ID).Scan(&reportID); err != nil {
		t.Fatal(err)
	}
	messages, err := safety.NewPGRepository(e.pool).ReportedMessages(context.Background(), reportID, 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].FromReported || !messages[1].FromReported || messages[1].Body != "something awful" {
		t.Fatalf("moderators should read the exchange in order: %+v", messages)
	}
}

func TestUndoSwipe(t *testing.T) {
	e := setup(t)
	ana, leo := e.register("undo_a"), e.register("undo_l")
	e.onboard(ana, "Ana", "woman", []string{"man"}, nil)
	e.onboard(leo, "Leo", "man", []string{"woman"}, nil)
	undo := func(u user, target string) resp { return e.do("DELETE", "/swipes/"+target, u.Access, nil) }
	traces := func(u user) (likes, unread int) {
		t.Helper()
		var l struct {
			Profiles []card `json:"profiles"`
		}
		r := e.do("GET", "/likes", u.Access, nil)
		e.expect(r, 200, "likes")
		r.json(t, &l)
		if err := e.pool.QueryRow(context.Background(),
			`SELECT count(*) FROM notifications WHERE user_id = $1 AND type = 'like.received' AND NOT is_read`, u.ID).Scan(&unread); err != nil {
			t.Fatal(err)
		}
		return len(l.Profiles), unread
	}

	e.expect(e.do("DELETE", "/swipes/"+leo.ID, "", nil), 401, "undo without a token")
	e.expect(undo(ana, "not-an-id"), 400, "undo with an invalid id")
	e.expect(undo(ana, leo.ID), 404, "undo without an answer")

	// A pass: the profile comes back and can be answered again.
	e.swipe(ana, leo.ID, "pass")
	if hasCard(e.feed(ana), leo.ID) {
		t.Fatal("passed profile still in the deck")
	}
	e.expect(undo(leo, ana.ID), 404, "undo someone else's answer")
	e.expect(undo(ana, leo.ID), 204, "undo pass")
	if !hasCard(e.feed(ana), leo.ID) {
		t.Fatal("undone profile did not come back")
	}

	// A like: it leaves no trace on the other side, and no longer matches.
	events := e.listen(leo)
	e.swipe(ana, leo.ID, "like")
	if likes, unread := traces(leo); likes != 1 || unread != 1 {
		t.Fatalf("like not received: %d likes, %d notifications", likes, unread)
	}
	e.expect(undo(ana, leo.ID), 204, "undo like")
	events.waitFor(t, "like.removed")
	if likes, unread := traces(leo); likes != 0 || unread != 0 {
		t.Fatalf("withdrawn like still visible: %d likes, %d notifications", likes, unread)
	}
	if e.swipe(leo, ana.ID, "like").Matched {
		t.Fatal("matched on a withdrawn like")
	}

	// Another person's like keeps the shared notification alive.
	zoe := e.register("undo_z")
	e.onboard(zoe, "Zoe", "woman", []string{"man"}, nil)
	sam := e.register("undo_s")
	e.onboard(sam, "Sam", "man", []string{"woman"}, nil)
	e.swipe(ana, sam.ID, "like")
	e.swipe(zoe, sam.ID, "like")
	e.expect(undo(zoe, sam.ID), 204, "undo one like of two")
	if likes, unread := traces(sam); likes != 1 || unread != 1 {
		t.Fatalf("remaining like lost: %d likes, %d notifications", likes, unread)
	}

	// Too old.
	if _, err := e.pool.Exec(context.Background(),
		`UPDATE swipes SET created_at = NOW() - INTERVAL '11 minutes' WHERE swiper_id = $1 AND target_id = $2`, ana.ID, sam.ID); err != nil {
		t.Fatal(err)
	}
	e.expect(undo(ana, sam.ID), 404, "undo an old answer")

	// A match is ended by unmatching, never by undoing, even once it is over.
	match := e.swipe(ana, leo.ID, "like")
	if !match.Matched {
		t.Fatal("expected a match")
	}
	e.expect(undo(ana, leo.ID), 409, "undo a matched like")
	e.expect(e.do("DELETE", "/matches/"+match.Match.MatchID, leo.Access, nil), 204, "unmatch")
	e.expect(undo(ana, leo.ID), 409, "undo after an unmatch")
}

// Someone who already passed never sees the like in their list, so telling
// them "someone liked you" would announce a like they cannot find.
func TestLikeAfterAPassIsNotAnnounced(t *testing.T) {
	e := setup(t)
	ana, leo := e.register("ghost_a"), e.register("ghost_l")
	e.onboard(ana, "Ana", "woman", []string{"man"}, nil)
	e.onboard(leo, "Leo", "man", []string{"woman"}, nil)

	e.swipe(ana, leo.ID, "pass")
	if e.swipe(leo, ana.ID, "like").Matched {
		t.Fatal("matched despite the pass")
	}
	var count int
	if err := e.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM notifications WHERE user_id = $1 AND type = 'like.received'`, ana.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("a like after a pass was announced %d time(s)", count)
	}
}

// A phone that loses the response to a send tries again: the message must be
// stored and delivered once, even when both attempts run at the same time.
func TestRetriedMessageIsStoredOnce(t *testing.T) {
	e := setup(t)
	a, b, convID := e.matchPair()
	path := "/conversations/" + convID + "/messages"
	send := func(u user, body, clientID string) string {
		var msg struct{ ID string }
		r := e.do("POST", path, u.Access, map[string]string{"body": body, "clientId": clientID})
		e.expect(r, 201, "send")
		r.json(t, &msg)
		return msg.ID
	}

	ids := make(chan string, 5)
	for range cap(ids) {
		go func() {
			var msg struct{ ID string }
			_ = json.Unmarshal(e.do("POST", path, a.Access, map[string]string{"body": "salut", "clientId": "m1"}).Body, &msg)
			ids <- msg.ID
		}()
	}
	first := <-ids
	for range cap(ids) - 1 {
		if id := <-ids; id != first || id == "" {
			t.Fatalf("every attempt should return the same message, got %q and %q", first, id)
		}
	}

	if send(a, "salut", "m2") == first {
		t.Fatal("another client id is another message, even with the same text")
	}
	if send(b, "salut", "m1") == first {
		t.Fatal("client ids belong to their sender")
	}
	if send(a, "sans id", "") == send(a, "sans id", "") {
		t.Fatal("messages without a client id are never merged")
	}
	e.expect(e.do("POST", path, a.Access, map[string]string{"body": "x", "clientId": strings.Repeat("x", 65)}), 400, "client id too long")

	var count int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM messages WHERE conversation_id = $1`, convID).Scan(&count); err != nil || count != 5 {
		t.Fatalf("expected 5 stored messages, got %d (%v)", count, err)
	}
}
