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
	"testing"
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------- harness ----------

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

func (m *captureMailer) last(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sent[to]
}

type harness struct {
	t      *testing.T
	pool   *pgxpool.Pool
	server *httptest.Server
	mail   *captureMailer
	upload string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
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
		t.Fatalf("migrations: %v", err)
	}
	uploadDir := t.TempDir()
	store, err := storage.NewLocal(uploadDir)
	if err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	mail := &captureMailer{sent: map[string]string{}}
	router, err := setupRouter(deps{
		cfg: config.Config{
			JWTSecret: "integration-secret-0123456789abcdef-0123456789",
		},
		pool:    pool,
		storage: store,
		mailer:  mail,
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return &harness{t: t, pool: pool, server: srv, mail: mail, upload: uploadDir}
}

type resp struct {
	status int
	body   []byte
}

func (r resp) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (r resp) code(t *testing.T) string {
	t.Helper()
	var e struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(r.body, &e)
	return e.Code
}

func (h *harness) do(method, path, token string, body any) resp {
	h.t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, h.server.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return h.send(req)
}

func (h *harness) send(req *http.Request) resp {
	h.t.Helper()
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return resp{status: res.StatusCode, body: b}
}

func (h *harness) expect(r resp, status int, ctx string) {
	h.t.Helper()
	if r.status != status {
		h.t.Fatalf("%s: expected %d, got %d: %s", ctx, status, r.status, r.body)
	}
}

func (h *harness) uploadPhoto(token string, data []byte) resp {
	h.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("photo", "photo.png")
	_, _ = part.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest(http.MethodPost, h.server.URL+"/me/photos", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	return h.send(req)
}

func pngBytes(t *testing.T, w, hgt int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, hgt))
	for x := 0; x < w; x++ {
		img.Set(x, x%hgt, color.NRGBA{G: 180, A: 255})
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

type member struct {
	id, email, token, refresh string
}

var seq int

func uniqueEmail(prefix string) string {
	seq++
	return fmt.Sprintf("%s_%d_%d@integration.test", prefix, time.Now().UnixNano(), seq)
}

func (h *harness) register(prefix string) member {
	h.t.Helper()
	email := uniqueEmail(prefix)
	r := h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": "Password123"})
	h.expect(r, http.StatusCreated, "register")
	var out struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		User         struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	r.decode(h.t, &out)
	h.t.Cleanup(func() {
		_, _ = h.pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email)
	})
	return member{id: out.User.ID, email: email, token: out.AccessToken, refresh: out.RefreshToken}
}

// onboard creates a complete, discoverable profile.
func (h *harness) onboard(m member, name, gender string, interestedIn []string, lat, lon float64) {
	h.t.Helper()
	h.expect(h.do(http.MethodPut, "/me/profile", m.token, map[string]any{
		"firstName": name, "birthdate": "1994-05-10", "gender": gender, "bio": "Bonjour", "interestIds": []int{1, 2},
	}), http.StatusOK, "profile "+name)
	h.expect(h.do(http.MethodPut, "/me/preferences", m.token, map[string]any{
		"interestedIn": interestedIn, "minAge": 18, "maxAge": 99, "maxDistanceKm": 100,
	}), http.StatusOK, "preferences "+name)
	h.expect(h.do(http.MethodPut, "/me/location", m.token, map[string]float64{"latitude": lat, "longitude": lon}), http.StatusNoContent, "location")
	h.expect(h.uploadPhoto(m.token, pngBytes(h.t, 400, 500)), http.StatusCreated, "photo "+name)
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
}

func (h *harness) discover(m member) []card {
	h.t.Helper()
	r := h.do(http.MethodGet, "/discover?limit=30", m.token, nil)
	h.expect(r, http.StatusOK, "discover")
	var out struct {
		Profiles []card `json:"profiles"`
	}
	r.decode(h.t, &out)
	return out.Profiles
}

func contains(cards []card, id string) bool {
	for _, c := range cards {
		if c.UserID == id {
			return true
		}
	}
	return false
}

type swipeResp struct {
	Matched bool `json:"matched"`
	Match   *struct {
		ID             string `json:"id"`
		ConversationID string `json:"conversationId"`
		Profile        *card  `json:"profile"`
	} `json:"match"`
}

func (h *harness) swipe(m member, target, action string) (resp, swipeResp) {
	h.t.Helper()
	r := h.do(http.MethodPost, "/swipes", m.token, map[string]string{"targetUserId": target, "action": action})
	var out swipeResp
	if r.status == http.StatusOK {
		r.decode(h.t, &out)
	}
	return r, out
}

// Isolated coordinates per test run so concurrent data never leaks across tests.
func testCoords() (float64, float64) {
	n := float64(time.Now().UnixNano()%1_000_000) / 1_000_000
	return -60 + n*10, 100 + n*10
}

// ---------- tests ----------

func TestHealth(t *testing.T) {
	h := newHarness(t)
	h.expect(h.do(http.MethodGet, "/health", "", nil), http.StatusOK, "health")
}

func TestAuthFlow(t *testing.T) {
	h := newHarness(t)
	email := uniqueEmail("auth")
	t.Cleanup(func() { _, _ = h.pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email) })

	r := h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": "short"})
	h.expect(r, http.StatusBadRequest, "weak password")
	if r.code(t) != "weak_password" {
		t.Fatalf("expected weak_password, got %s", r.body)
	}
	h.expect(h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "not-an-email", "password": "Password123"}), http.StatusBadRequest, "bad email")

	r = h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "  " + strings.ToUpper(email) + " ", "password": "Password123"})
	h.expect(r, http.StatusCreated, "register")
	var session struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		User         struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	r.decode(t, &session)
	if session.User.Email != email {
		t.Fatalf("email must be normalized, got %q", session.User.Email)
	}
	h.expect(h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": "Password123"}), http.StatusConflict, "duplicate")
	h.expect(h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "Wrong1234"}), http.StatusUnauthorized, "bad login")
	h.expect(h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "Password123"}), http.StatusOK, "login")
	h.expect(h.do(http.MethodGet, "/me", session.AccessToken, nil), http.StatusOK, "me")
	h.expect(h.do(http.MethodGet, "/me", "garbage", nil), http.StatusUnauthorized, "me bad token")
	h.expect(h.do(http.MethodGet, "/me", "", nil), http.StatusUnauthorized, "me no token")

	r = h.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": session.RefreshToken})
	h.expect(r, http.StatusOK, "refresh")
	var rotated struct {
		RefreshToken string `json:"refreshToken"`
	}
	r.decode(t, &rotated)
	h.expect(h.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": session.RefreshToken}), http.StatusUnauthorized, "old refresh token reuse")
	h.expect(h.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": rotated.RefreshToken}), http.StatusNoContent, "logout")
	h.expect(h.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": rotated.RefreshToken}), http.StatusUnauthorized, "refresh after logout")
}

func TestPasswordRecoveryAndChange(t *testing.T) {
	h := newHarness(t)
	m := h.register("recover")

	h.expect(h.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": uniqueEmail("nobody")}), http.StatusAccepted, "unknown email is not revealed")
	h.expect(h.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": m.email}), http.StatusAccepted, "forgot")
	code := regexp.MustCompile(`: ([A-Z0-9]{8})`).FindStringSubmatch(h.mail.last(m.email))
	if code == nil {
		t.Fatalf("expected a code in the e-mail, got %q", h.mail.last(m.email))
	}

	h.expect(h.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.email, "code": "WRONG123", "newPassword": "NewPassword9"}), http.StatusBadRequest, "wrong code")
	r := h.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.email, "code": strings.ToLower(code[1]), "newPassword": "NewPassword9"})
	h.expect(r, http.StatusOK, "reset")
	h.expect(h.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.email, "code": code[1], "newPassword": "Other12345"}), http.StatusBadRequest, "code is single use")
	h.expect(h.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": m.refresh}), http.StatusUnauthorized, "old sessions revoked")
	h.expect(h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": m.email, "password": "Password123"}), http.StatusUnauthorized, "old password")

	var s struct {
		AccessToken string `json:"accessToken"`
	}
	r.decode(t, &s)
	h.expect(h.do(http.MethodPut, "/me/password", s.AccessToken, map[string]string{"currentPassword": "bad", "newPassword": "Another123"}), http.StatusForbidden, "change with wrong current")
	h.expect(h.do(http.MethodPut, "/me/password", s.AccessToken, map[string]string{"currentPassword": "NewPassword9", "newPassword": "Another123"}), http.StatusNoContent, "change")
	h.expect(h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": m.email, "password": "Another123"}), http.StatusOK, "login new password")
}

func TestProfileAndPhotos(t *testing.T) {
	h := newHarness(t)
	m := h.register("profile")

	r := h.do(http.MethodGet, "/me/profile", m.token, nil)
	h.expect(r, http.StatusNotFound, "no profile yet")
	if r.code(t) != "profile_not_found" {
		t.Fatalf("unexpected code %s", r.body)
	}
	h.expect(h.uploadPhoto(m.token, pngBytes(t, 400, 400)), http.StatusConflict, "photo before profile")

	r = h.do(http.MethodPut, "/me/profile", m.token, map[string]any{"firstName": "Zoé", "birthdate": "2012-01-01", "gender": "woman"})
	h.expect(r, http.StatusBadRequest, "minor rejected")
	if r.code(t) != "too_young" {
		t.Fatalf("unexpected code %s", r.body)
	}
	h.expect(h.do(http.MethodPut, "/me/profile", m.token, map[string]any{"firstName": "Zoé", "birthdate": "1990-01-01", "gender": "woman", "interestIds": []int{9999}}), http.StatusBadRequest, "unknown interest")

	r = h.do(http.MethodPut, "/me/profile", m.token, map[string]any{
		"firstName": "Zoé", "birthdate": "1990-01-01", "gender": "woman", "bio": "Amoureuse de randonnée",
		"jobTitle": "Architecte", "city": "Lyon", "relationshipGoal": "long_term", "interestIds": []int{1, 2, 3},
	})
	h.expect(r, http.StatusOK, "create profile")
	var profile struct {
		FirstName  string `json:"firstName"`
		IsComplete bool   `json:"isComplete"`
		Interests  []any  `json:"interests"`
	}
	r.decode(t, &profile)
	if profile.FirstName != "Zoé" || profile.IsComplete || len(profile.Interests) != 3 {
		t.Fatalf("unexpected profile %s", r.body)
	}
	// Birthdate is immutable after creation.
	h.do(http.MethodPut, "/me/profile", m.token, map[string]any{"firstName": "Zoé", "birthdate": "2000-01-01", "gender": "woman"})
	var bd string
	_ = h.pool.QueryRow(context.Background(), `SELECT birthdate::text FROM profiles WHERE user_id = $1`, m.id).Scan(&bd)
	if bd != "1990-01-01" {
		t.Fatalf("birthdate must not change, got %s", bd)
	}

	h.expect(h.do(http.MethodPut, "/me/preferences", m.token, map[string]any{"interestedIn": []string{"man"}, "minAge": 30, "maxAge": 20, "maxDistanceKm": 10}), http.StatusBadRequest, "bad age range")
	h.expect(h.do(http.MethodPut, "/me/preferences", m.token, map[string]any{"interestedIn": []string{"man"}, "minAge": 25, "maxAge": 45, "maxDistanceKm": 30, "notifyMessages": false}), http.StatusOK, "prefs")
	h.expect(h.do(http.MethodPut, "/me/location", m.token, map[string]float64{"latitude": 95, "longitude": 0}), http.StatusBadRequest, "bad lat")
	h.expect(h.do(http.MethodPut, "/me/location", m.token, map[string]float64{"latitude": 45.764043, "longitude": 4.835659}), http.StatusNoContent, "location")
	var lat float64
	_ = h.pool.QueryRow(context.Background(), `SELECT latitude FROM profiles WHERE user_id = $1`, m.id).Scan(&lat)
	if lat != 45.76 {
		t.Fatalf("location must be stored coarsely, got %v", lat)
	}
	h.expect(h.do(http.MethodPut, "/me/privacy", m.token, map[string]bool{"hideDistance": true}), http.StatusOK, "privacy")

	r = h.do(http.MethodGet, "/interests", m.token, nil)
	h.expect(r, http.StatusOK, "interests")

	// Photos: validation, upload, limit, reorder, replace, delete, signed serving.
	r = h.uploadPhoto(m.token, []byte("<html><script>alert(1)</script></html>"))
	h.expect(r, http.StatusUnsupportedMediaType, "html upload")
	ids := []string{}
	for i := 0; i < 6; i++ {
		r = h.uploadPhoto(m.token, pngBytes(t, 300+i, 300))
		h.expect(r, http.StatusCreated, "upload")
	}
	h.expect(h.uploadPhoto(m.token, pngBytes(t, 300, 300)), http.StatusConflict, "7th photo")
	var photos struct {
		Photos []struct {
			ID       string `json:"id"`
			URL      string `json:"url"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	r.decode(t, &photos)
	for _, p := range photos.Photos {
		ids = append(ids, p.ID)
	}
	res, err := http.Get(photos.Photos[0].URL)
	if err != nil || res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("signed photo url must serve a jpeg: %v %v", err, res)
	}
	res.Body.Close()
	tampered := strings.Replace(photos.Photos[0].URL, "sig=", "sig=x", 1)
	res, _ = http.Get(tampered)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("tampered signature must be rejected, got %d", res.StatusCode)
	}
	res.Body.Close()

	reversed := []string{ids[5], ids[4], ids[3], ids[2], ids[1], ids[0]}
	r = h.do(http.MethodPut, "/me/photos/order", m.token, map[string]any{"photoIds": reversed})
	h.expect(r, http.StatusOK, "reorder")
	r.decode(t, &photos)
	if photos.Photos[0].ID != ids[5] {
		t.Fatalf("expected %s to become the main photo", ids[5])
	}
	h.expect(h.do(http.MethodPut, "/me/photos/order", m.token, map[string]any{"photoIds": ids[:2]}), http.StatusBadRequest, "partial order")

	r = h.do(http.MethodDelete, "/me/photos/"+ids[5], m.token, nil)
	h.expect(r, http.StatusOK, "delete photo")
	r.decode(t, &photos)
	if len(photos.Photos) != 5 || photos.Photos[0].Position != 0 || photos.Photos[4].Position != 4 {
		t.Fatalf("positions must be compacted: %s", r.body)
	}

	other := h.register("intruder")
	h.expect(h.do(http.MethodDelete, "/me/photos/"+ids[0], other.token, nil), http.StatusNotFound, "cannot delete others' photos")
}

func TestDiscoveryMatchingChatAndSafety(t *testing.T) {
	h := newHarness(t)
	lat, lon := testCoords()

	alice := h.register("alice")
	bob := h.register("bob")
	carl := h.register("carl")
	dana := h.register("dana")
	h.onboard(alice, "Alice", "woman", []string{"man"}, lat, lon)
	h.onboard(bob, "Bob", "man", []string{"woman"}, lat+0.05, lon)
	h.onboard(carl, "Carl", "man", []string{"man"}, lat, lon)       // not interested in women
	h.onboard(dana, "Dana", "woman", []string{"man"}, lat+5, lon+5) // far away

	incomplete := h.register("incomplete")
	r := h.do(http.MethodGet, "/discover", incomplete.token, nil)
	h.expect(r, http.StatusConflict, "incomplete profile discover")
	if r.code(t) != "profile_incomplete" {
		t.Fatalf("unexpected code %s", r.body)
	}

	deck := h.discover(alice)
	if !contains(deck, bob.id) {
		t.Fatal("Alice should discover Bob")
	}
	if contains(deck, carl.id) || contains(deck, alice.id) || contains(deck, dana.id) {
		t.Fatal("deck must respect mutual preferences, distance and exclude self")
	}
	for _, c := range deck {
		if c.UserID == bob.id && (c.DistanceKm == nil || *c.DistanceKm < 1 || *c.DistanceKm > 10) {
			t.Fatalf("expected an approximate distance for Bob, got %v", c.DistanceKm)
		}
	}
	if strings.Contains(string(h.do(http.MethodGet, "/discover", alice.token, nil).body), "latitude") {
		t.Fatal("coordinates must never be exposed")
	}

	// Like, duplicate protection, reciprocity.
	r, res := h.swipe(alice, bob.id, "like")
	h.expect(r, http.StatusOK, "alice likes bob")
	if res.Matched {
		t.Fatal("one-sided like must not match")
	}
	r, _ = h.swipe(alice, bob.id, "like")
	h.expect(r, http.StatusConflict, "duplicate like")
	r, _ = h.swipe(alice, alice.id, "like")
	h.expect(r, http.StatusBadRequest, "self like")
	r, _ = h.swipe(alice, bob.id, "superlike")
	h.expect(r, http.StatusBadRequest, "invalid action")
	if contains(h.discover(alice), bob.id) {
		t.Fatal("already swiped profiles must not reappear")
	}
	bobDeck := h.discover(bob)
	if len(bobDeck) == 0 || bobDeck[0].UserID != alice.id {
		t.Fatal("members who liked you are ranked first")
	}

	r, res = h.swipe(bob, alice.id, "like")
	h.expect(r, http.StatusOK, "bob likes alice")
	if !res.Matched || res.Match == nil || res.Match.ConversationID == "" || res.Match.Profile == nil || res.Match.Profile.FirstName != "Alice" {
		t.Fatalf("reciprocal like must create a match with a conversation: %+v", res)
	}
	conversationID := res.Match.ConversationID
	var matches int
	_ = h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid,$2::uuid) AND user_b_id = GREATEST($1::uuid,$2::uuid)`, alice.id, bob.id).Scan(&matches)
	if matches != 1 {
		t.Fatalf("expected exactly one match row, got %d", matches)
	}

	// Realtime: Alice listens while Bob writes.
	wsURL := "ws" + strings.TrimPrefix(h.server.URL, "http") + "/ws"
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.WriteJSON(map[string]string{"type": "auth", "token": alice.token})
	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	var ev map[string]any
	if err := ws.ReadJSON(&ev); err != nil || ev["type"] != "ready" {
		t.Fatalf("expected ready event, got %v %v", ev, err)
	}

	// Chat permissions.
	h.expect(h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", carl.token, nil), http.StatusNotFound, "outsider cannot read")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", carl.token, map[string]string{"content": "hi"}), http.StatusNotFound, "outsider cannot write")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.token, map[string]string{"content": "   "}), http.StatusBadRequest, "empty message")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.token, map[string]string{"content": strings.Repeat("a", 2001)}), http.StatusBadRequest, "long message")

	for i := 0; i < 3; i++ {
		h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.token, map[string]string{"content": fmt.Sprintf("Salut Alice %d", i)}), http.StatusCreated, "bob sends")
	}
	for {
		ev = nil
		if err := ws.ReadJSON(&ev); err != nil {
			t.Fatalf("expected realtime message event: %v", err)
		}
		if ev["type"] == "message" {
			break
		}
	}

	r = h.do(http.MethodGet, "/conversations", alice.token, nil)
	h.expect(r, http.StatusOK, "alice conversations")
	var convs struct {
		Conversations []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			Peer        struct {
				FirstName string  `json:"firstName"`
				PhotoURL  *string `json:"photoUrl"`
			} `json:"peer"`
			LastMessage *struct {
				Content string `json:"content"`
			} `json:"lastMessage"`
		} `json:"conversations"`
	}
	r.decode(t, &convs)
	if len(convs.Conversations) != 1 || convs.Conversations[0].UnreadCount != 3 || convs.Conversations[0].Peer.FirstName != "Bob" ||
		convs.Conversations[0].LastMessage == nil || convs.Conversations[0].LastMessage.Content != "Salut Alice 2" || convs.Conversations[0].Peer.PhotoURL == nil {
		t.Fatalf("unexpected conversations: %s", r.body)
	}

	// Pagination with a cursor.
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages?limit=2", alice.token, nil)
	h.expect(r, http.StatusOK, "messages page 1")
	var page struct {
		Messages []struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		} `json:"messages"`
		HasMore        bool       `json:"hasMore"`
		PeerLastReadAt *time.Time `json:"peerLastReadAt"`
	}
	r.decode(t, &page)
	if len(page.Messages) != 2 || !page.HasMore || page.Messages[1].Content != "Salut Alice 2" {
		t.Fatalf("unexpected first page: %s", r.body)
	}
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages?limit=2&before="+page.Messages[0].ID, alice.token, nil)
	r.decode(t, &page)
	if len(page.Messages) != 1 || page.HasMore || page.Messages[0].Content != "Salut Alice 0" {
		t.Fatalf("unexpected second page: %s", r.body)
	}

	// Read receipts + notifications.
	r = h.do(http.MethodGet, "/notifications", alice.token, nil)
	var notifs struct {
		Notifications []struct {
			Type string `json:"type"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	r.decode(t, &notifs)
	if notifs.UnreadCount != 2 { // one match + one (deduplicated) message notification
		t.Fatalf("expected 2 unread notifications, got %s", r.body)
	}
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/read", alice.token, nil), http.StatusOK, "mark read")
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", bob.token, nil)
	r.decode(t, &page)
	if page.PeerLastReadAt == nil {
		t.Fatal("bob should see alice's read receipt")
	}
	r = h.do(http.MethodGet, "/notifications/unread-count", alice.token, nil)
	r.decode(t, &notifs)
	if notifs.UnreadCount != 0 {
		t.Fatalf("reading the thread clears its match and message notifications, got %s", r.body)
	}
	h.expect(h.do(http.MethodPost, "/notifications/read-all", alice.token, nil), http.StatusNoContent, "read all")

	// Local deletion hides history for Alice only.
	h.expect(h.do(http.MethodDelete, "/conversations/"+conversationID, alice.token, nil), http.StatusNoContent, "clear")
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", alice.token, nil)
	r.decode(t, &page)
	if len(page.Messages) != 0 {
		t.Fatal("cleared history must be hidden for Alice")
	}
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", bob.token, nil)
	r.decode(t, &page)
	if len(page.Messages) != 3 {
		t.Fatal("Bob keeps his history")
	}

	// Profiles are viewable while matched, then blocking cuts everything.
	h.expect(h.do(http.MethodGet, "/profiles/"+bob.id, alice.token, nil), http.StatusOK, "view match profile")
	h.expect(h.do(http.MethodPost, "/blocks", alice.token, map[string]string{"userId": bob.id}), http.StatusNoContent, "block")
	h.expect(h.do(http.MethodPost, "/blocks", alice.token, map[string]string{"userId": bob.id}), http.StatusNoContent, "block is idempotent")
	h.expect(h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", bob.token, nil), http.StatusNotFound, "blocked conversation")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", bob.token, map[string]string{"content": "?"}), http.StatusNotFound, "blocked send")
	h.expect(h.do(http.MethodGet, "/profiles/"+alice.id, bob.token, nil), http.StatusNotFound, "blocked profile")
	r = h.do(http.MethodGet, "/blocks", alice.token, nil)
	if !strings.Contains(string(r.body), bob.id) {
		t.Fatalf("block list must contain bob: %s", r.body)
	}
	h.expect(h.do(http.MethodDelete, "/blocks/"+bob.id, alice.token, nil), http.StatusNoContent, "unblock")
	h.expect(h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", bob.token, nil), http.StatusNotFound, "blocking ended the match for good")

	// Reports always block too.
	r = h.do(http.MethodPost, "/reports", carl.token, map[string]string{"userId": alice.id, "reason": "nope"})
	h.expect(r, http.StatusBadRequest, "invalid reason")
	r = h.do(http.MethodPost, "/reports", carl.token, map[string]string{"userId": alice.id, "reason": "spam", "details": "liens suspects"})
	h.expect(r, http.StatusCreated, "report")
	var blocked bool
	_ = h.pool.QueryRow(context.Background(), `SELECT EXISTS (SELECT 1 FROM blocks WHERE blocker_user_id = $1 AND blocked_user_id = $2)`, carl.id, alice.id).Scan(&blocked)
	if !blocked {
		t.Fatal("reporting must block the reported member")
	}
}

func TestUnmatchAndConcurrentLikes(t *testing.T) {
	h := newHarness(t)
	lat, lon := testCoords()
	eve := h.register("eve")
	finn := h.register("finn")
	h.onboard(eve, "Eve", "woman", []string{"man"}, lat, lon)
	h.onboard(finn, "Finn", "man", []string{"woman"}, lat, lon)

	// Both like each other at the same time: exactly one match.
	var wg sync.WaitGroup
	results := make([]swipeResp, 2)
	statuses := make([]int, 2)
	for i, pair := range [][2]member{{eve, finn}, {finn, eve}} {
		wg.Add(1)
		go func(i int, from, to member) {
			defer wg.Done()
			body, _ := json.Marshal(map[string]string{"targetUserId": to.id, "action": "like"})
			req, _ := http.NewRequest(http.MethodPost, h.server.URL+"/swipes", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+from.token)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				return
			}
			defer res.Body.Close()
			statuses[i] = res.StatusCode
			_ = json.NewDecoder(res.Body).Decode(&results[i])
		}(i, pair[0], pair[1])
	}
	wg.Wait()
	if statuses[0] != 200 || statuses[1] != 200 || results[0].Matched == results[1].Matched {
		t.Fatalf("exactly one of the concurrent likes must report the match: %v %+v", statuses, results)
	}
	match := results[0].Match
	if match == nil {
		match = results[1].Match
	}

	h.expect(h.do(http.MethodDelete, "/matches/"+match.ID, h.register("stranger").token, nil), http.StatusNotFound, "stranger cannot unmatch")
	h.expect(h.do(http.MethodDelete, "/matches/"+match.ID, eve.token, nil), http.StatusNoContent, "unmatch")
	h.expect(h.do(http.MethodGet, "/conversations/"+match.ConversationID+"/messages", finn.token, nil), http.StatusNotFound, "conversation closed after unmatch")
	r, _ := h.swipe(eve, finn.id, "like")
	h.expect(r, http.StatusConflict, "no re-swipe after unmatch")
}

func TestAccountDeletion(t *testing.T) {
	h := newHarness(t)
	lat, lon := testCoords()
	gina := h.register("gina")
	hugo := h.register("hugo")
	h.onboard(gina, "Gina", "woman", []string{"man"}, lat, lon)
	h.onboard(hugo, "Hugo", "man", []string{"woman"}, lat, lon)
	h.swipe(gina, hugo.id, "like")
	_, res := h.swipe(hugo, gina.id, "like")
	h.expect(h.do(http.MethodPost, "/conversations/"+res.Match.ConversationID+"/messages", gina.token, map[string]string{"content": "coucou"}), http.StatusCreated, "message")

	var keys []string
	rows, _ := h.pool.Query(context.Background(), `SELECT storage_key FROM photos WHERE user_id = $1`, gina.id)
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()

	h.expect(h.do(http.MethodDelete, "/me", gina.token, map[string]string{"password": "WrongPass1"}), http.StatusForbidden, "wrong password")
	h.expect(h.do(http.MethodDelete, "/me", gina.token, map[string]string{"password": "Password123"}), http.StatusNoContent, "delete account")
	h.expect(h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": gina.email, "password": "Password123"}), http.StatusUnauthorized, "login after deletion")

	for _, table := range []string{"profiles", "photos", "swipes", "notifications", "sessions"} {
		var n int
		col := "user_id"
		if table == "swipes" {
			col = "swiper_user_id"
		}
		_ = h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM `+table+` WHERE `+col+` = $1`, gina.id).Scan(&n)
		if n != 0 {
			t.Fatalf("%s rows must be deleted, found %d", table, n)
		}
	}
	var msgs int
	_ = h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM messages WHERE conversation_id = $1`, res.Match.ConversationID).Scan(&msgs)
	if msgs != 0 {
		t.Fatal("messages of a deleted account must be erased")
	}
	for _, k := range keys {
		if _, err := os.Stat(h.upload + "/" + k); !os.IsNotExist(err) {
			t.Fatalf("photo file %s must be deleted", k)
		}
	}
	r := h.do(http.MethodGet, "/conversations", hugo.token, nil)
	if strings.Contains(string(r.body), res.Match.ConversationID) {
		t.Fatal("the other member must not see the conversation anymore")
	}
}
