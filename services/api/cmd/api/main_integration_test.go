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
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testSecret = "integration-secret-0123456789abcdef0123"

var emailSeq atomic.Int64

type harness struct {
	t      *testing.T
	pool   *pgxpool.Pool
	router *gin.Engine
	server *httptest.Server
	emails []string
}

func generousLimits() RateLimits {
	return RateLimits{
		Auth:    middleware.NewRateLimiter(10_000, time.Minute),
		Decide:  middleware.NewRateLimiter(10_000, time.Minute),
		Message: middleware.NewRateLimiter(10_000, time.Minute),
		Report:  middleware.NewRateLimiter(10_000, time.Minute),
		Upload:  middleware.NewRateLimiter(10_000, time.Minute),
	}
}

func newHarness(t *testing.T, limits RateLimits) *harness {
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
	if err := db.RunMigrations(context.Background(), pool); err != nil {
		pool.Close()
		t.Fatalf("run migrations: %v", err)
	}
	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := &app{
		dbPool:    pool,
		jwtSecret: []byte(testSecret),
		store:     store,
		mail:      mailer.LogMailer{},
		hub:       realtime.NewHub(),
		limits:    limits,
	}
	h := &harness{t: t, pool: pool, router: setupRouter(a)}
	h.server = httptest.NewServer(h.router)
	t.Cleanup(func() {
		h.server.Close()
		if len(h.emails) > 0 {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, h.emails)
		}
		pool.Close()
	})
	return h
}

type resp struct {
	Status int
	Body   []byte
}

func (r resp) decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func (h *harness) do(method, path, token string, body any) resp {
	h.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			h.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	return resp{Status: rec.Code, Body: rec.Body.Bytes()}
}

func (h *harness) expect(r resp, status int, context string) {
	h.t.Helper()
	if r.Status != status {
		h.t.Fatalf("%s: expected %d, got %d: %s", context, status, r.Status, string(r.Body))
	}
}

type session struct {
	Token  string
	UserID string
	Email  string
}

func (h *harness) register(prefix string) session {
	h.t.Helper()
	email := fmt.Sprintf("%s_%d_%d@hearth.test", prefix, time.Now().UnixNano(), emailSeq.Add(1))
	h.emails = append(h.emails, email)
	r := h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": "Password123"})
	h.expect(r, http.StatusCreated, "register "+prefix)
	var out struct {
		AccessToken string `json:"accessToken"`
		User        struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	r.decode(h.t, &out)
	return session{Token: out.AccessToken, UserID: out.User.ID, Email: email}
}

func pngBytes(t *testing.T, w, h int, tint uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y += 1 {
		for x := 0; x < w; x += 1 {
			img.Set(x, y, color.NRGBA{R: tint, G: uint8(x), B: uint8(y), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (h *harness) upload(method, path, token string, data []byte) resp {
	h.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("photo", "photo.png")
	if err != nil {
		h.t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest(method, path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	return resp{Status: rec.Code, Body: rec.Body.Bytes()}
}

type photoList struct {
	Photos []struct {
		ID       string `json:"id"`
		URL      string `json:"url"`
		Position int    `json:"position"`
	} `json:"photos"`
}

// onboard creates a complete profile with one photo and a location.
func (h *harness) onboard(s session, name, gender string, interestedIn []string, lat, lon float64, interestIDs []int) {
	h.t.Helper()
	h.expect(h.do(http.MethodPut, "/me/profile", s.Token, map[string]any{
		"firstName": name, "birthdate": "1994-05-12", "gender": gender,
		"bio": "Amateur de randonnées et de bons cafés.", "interestIds": interestIDs,
	}), http.StatusOK, "profile "+name)
	h.expect(h.do(http.MethodPut, "/me/preferences", s.Token, map[string]any{
		"interestedIn": interestedIn, "ageMin": 25, "ageMax": 45, "maxDistanceKm": 50,
	}), http.StatusOK, "preferences "+name)
	h.expect(h.upload(http.MethodPost, "/me/photos", s.Token, pngBytes(h.t, 640, 800, 10)), http.StatusCreated, "photo "+name)
	h.expect(h.do(http.MethodPut, "/me/location", s.Token, map[string]any{"latitude": lat, "longitude": lon}), http.StatusOK, "location "+name)
}

type card struct {
	UserID     string `json:"userId"`
	FirstName  string `json:"firstName"`
	Age        int    `json:"age"`
	DistanceKm *int   `json:"distanceKm"`
	Photos     []struct {
		URL string `json:"url"`
	} `json:"photos"`
	SharedInterests int `json:"sharedInterests"`
}

func (h *harness) discover(s session) []card {
	h.t.Helper()
	r := h.do(http.MethodGet, "/discover?limit=30", s.Token, nil)
	h.expect(r, http.StatusOK, "discover")
	for _, forbidden := range []string{"latitude", "longitude", "email", "birthdate", "@hearth.test"} {
		if strings.Contains(string(r.Body), forbidden) {
			h.t.Fatalf("discover payload leaks %q: %s", forbidden, string(r.Body))
		}
	}
	var out struct {
		Profiles []card `json:"profiles"`
	}
	r.decode(h.t, &out)
	return out.Profiles
}

func containsCard(cards []card, userID string) bool {
	for _, c := range cards {
		if c.UserID == userID {
			return true
		}
	}
	return false
}

func interestIDs(t *testing.T, h *harness, token string, n int) []int {
	t.Helper()
	r := h.do(http.MethodGet, "/interests", token, nil)
	h.expect(r, http.StatusOK, "interests")
	var out struct {
		Interests []struct {
			ID int `json:"id"`
		} `json:"interests"`
	}
	r.decode(t, &out)
	if len(out.Interests) < n {
		t.Fatalf("interest catalog too small: %d", len(out.Interests))
	}
	ids := make([]int, n)
	for i := 0; i < n; i++ {
		ids[i] = out.Interests[i].ID
	}
	return ids
}

type wsClient struct {
	conn   *websocket.Conn
	events chan realtime.Event
}

func (h *harness) connectWS(token string) *wsClient {
	h.t.Helper()
	url := "ws" + strings.TrimPrefix(h.server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		h.t.Fatalf("ws dial: %v", err)
	}
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": token}); err != nil {
		h.t.Fatal(err)
	}
	c := &wsClient{conn: conn, events: make(chan realtime.Event, 32)}
	go func() {
		defer close(c.events)
		for {
			var ev realtime.Event
			if err := conn.ReadJSON(&ev); err != nil {
				return
			}
			c.events <- ev
		}
	}()
	c.waitFor(h.t, "ready")
	h.t.Cleanup(func() { _ = conn.Close() })
	return c
}

func (c *wsClient) waitFor(t *testing.T, eventType string) realtime.Event {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev, ok := <-c.events:
			if !ok {
				t.Fatalf("websocket closed while waiting for %s", eventType)
			}
			if ev.Type == eventType {
				return ev
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s", eventType)
		}
	}
}

func TestHealth(t *testing.T) {
	h := newHarness(t, generousLimits())
	h.expect(h.do(http.MethodGet, "/health", "", nil), http.StatusOK, "health")
}

func TestProtectedRoutesRequireAuth(t *testing.T) {
	h := newHarness(t, generousLimits())
	for _, path := range []string{"/me", "/me/profile", "/discover", "/matches", "/likes/received", "/notifications", "/blocks"} {
		h.expect(h.do(http.MethodGet, path, "", nil), http.StatusUnauthorized, path)
		h.expect(h.do(http.MethodGet, path, "not-a-jwt", nil), http.StatusUnauthorized, path+" bad token")
	}
}

func TestAuthRateLimit(t *testing.T) {
	limits := generousLimits()
	limits.Auth = middleware.NewRateLimiter(3, time.Minute)
	h := newHarness(t, limits)
	body := map[string]string{"email": "nobody@hearth.test", "password": "Password123"}
	for i := 0; i < 3; i++ {
		h.expect(h.do(http.MethodPost, "/auth/login", "", body), http.StatusUnauthorized, "login attempt")
	}
	h.expect(h.do(http.MethodPost, "/auth/login", "", body), http.StatusTooManyRequests, "rate limited login")
}

func TestValidationErrors(t *testing.T) {
	h := newHarness(t, generousLimits())
	s := h.register("validation")
	h.expect(h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": "weak@hearth.test", "password": "password"}), http.StatusBadRequest, "weak password")
	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	h.expect(h.do(http.MethodPut, "/me/profile", s.Token, map[string]any{"firstName": "Léa", "birthdate": minor, "gender": "woman"}), http.StatusBadRequest, "minor profile")
	h.expect(h.do(http.MethodPut, "/me/profile", s.Token, map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "robot"}), http.StatusBadRequest, "bad gender")
	h.expect(h.do(http.MethodPut, "/me/preferences", s.Token, map[string]any{"interestedIn": []string{"man"}, "ageMin": 40, "ageMax": 30, "maxDistanceKm": 10}), http.StatusBadRequest, "bad age range")
	h.expect(h.do(http.MethodPut, "/me/location", s.Token, map[string]any{"latitude": 48.8, "longitude": 2.3}), http.StatusConflict, "location before profile")
	h.expect(h.do(http.MethodGet, "/matches?limit=1000", s.Token, nil), http.StatusBadRequest, "limit too large")
	h.expect(h.do(http.MethodGet, "/profiles/not-a-uuid", s.Token, nil), http.StatusBadRequest, "invalid uuid")
	h.expect(h.upload(http.MethodPost, "/me/photos", s.Token, []byte("<?php echo 1; ?>")), http.StatusBadRequest, "non-image upload")
	h.expect(h.do(http.MethodPost, "/likes", s.Token, map[string]any{"userId": s.UserID, "action": "like"}), http.StatusBadRequest, "self like")

	// Discovery explains what is missing instead of failing.
	r := h.do(http.MethodGet, "/discover", s.Token, nil)
	h.expect(r, http.StatusOK, "discover incomplete")
	var out struct {
		Readiness struct {
			Ready      bool `json:"ready"`
			HasProfile bool `json:"hasProfile"`
		} `json:"readiness"`
	}
	r.decode(t, &out)
	if out.Readiness.Ready || out.Readiness.HasProfile {
		t.Fatalf("readiness should report missing profile: %s", string(r.Body))
	}
}

func TestPhotoManagement(t *testing.T) {
	h := newHarness(t, generousLimits())
	s := h.register("photos")

	for i := 0; i < 6; i++ {
		h.expect(h.upload(http.MethodPost, "/me/photos", s.Token, pngBytes(t, 400, 500, uint8(i*30))), http.StatusCreated, "upload")
	}
	h.expect(h.upload(http.MethodPost, "/me/photos", s.Token, pngBytes(t, 400, 500, 1)), http.StatusConflict, "seventh photo")

	r := h.do(http.MethodGet, "/me/photos", s.Token, nil)
	h.expect(r, http.StatusOK, "list photos")
	var list photoList
	r.decode(t, &list)
	if len(list.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(list.Photos))
	}

	// Reorder: move the last photo first (it becomes the main photo).
	ids := []string{list.Photos[5].ID}
	for _, p := range list.Photos[:5] {
		ids = append(ids, p.ID)
	}
	r = h.do(http.MethodPut, "/me/photos/order", s.Token, map[string]any{"photoIds": ids})
	h.expect(r, http.StatusOK, "reorder")
	r.decode(t, &list)
	if list.Photos[0].ID != ids[0] {
		t.Fatalf("reorder not applied")
	}
	h.expect(h.do(http.MethodPut, "/me/photos/order", s.Token, map[string]any{"photoIds": ids[:3]}), http.StatusBadRequest, "partial reorder")

	// Signed media URL works; tampering does not.
	media := h.do(http.MethodGet, list.Photos[0].URL, "", nil)
	h.expect(media, http.StatusOK, "serve photo")
	if !bytes.HasPrefix(media.Body, []byte{0xFF, 0xD8}) {
		t.Fatalf("served photo must be a re-encoded JPEG")
	}
	h.expect(h.do(http.MethodGet, list.Photos[0].URL+"x", "", nil), http.StatusNotFound, "tampered signature")
	h.expect(h.do(http.MethodGet, "/media/photos/"+list.Photos[1].ID+"?exp=9999999999&sig=forged", "", nil), http.StatusNotFound, "forged signature")

	// Replace keeps position; delete compacts positions.
	r = h.upload(http.MethodPut, "/me/photos/"+list.Photos[2].ID, s.Token, pngBytes(t, 500, 500, 200))
	h.expect(r, http.StatusOK, "replace")
	r = h.do(http.MethodDelete, "/me/photos/"+list.Photos[0].ID, s.Token, nil)
	h.expect(r, http.StatusOK, "delete")
	r.decode(t, &list)
	if len(list.Photos) != 5 {
		t.Fatalf("expected 5 photos after delete, got %d", len(list.Photos))
	}
	for i, p := range list.Photos {
		if p.Position != i {
			t.Fatalf("positions must be compact, got %d at %d", p.Position, i)
		}
	}

	// Another user cannot touch these photos.
	other := h.register("photos_other")
	h.expect(h.do(http.MethodDelete, "/me/photos/"+list.Photos[0].ID, other.Token, nil), http.StatusNotFound, "foreign delete")

	// The last photo cannot be deleted.
	for len(list.Photos) > 1 {
		r = h.do(http.MethodDelete, "/me/photos/"+list.Photos[0].ID, s.Token, nil)
		h.expect(r, http.StatusOK, "delete")
		r.decode(t, &list)
	}
	h.expect(h.do(http.MethodDelete, "/me/photos/"+list.Photos[0].ID, s.Token, nil), http.StatusConflict, "last photo")
}

func TestDatingCriticalFlow(t *testing.T) {
	h := newHarness(t, generousLimits())

	alice := h.register("alice")
	bruno := h.register("bruno")
	chloe := h.register("chloe") // nearby woman: not in Alice's preferences
	david := h.register("david") // man too far away
	interests := interestIDs(t, h, alice.Token, 4)

	h.onboard(alice, "Alice", "woman", []string{"man"}, 48.8566, 2.3522, interests[:3])
	h.onboard(bruno, "Bruno", "man", []string{"woman"}, 48.8606, 2.3376, interests[1:4])
	h.onboard(chloe, "Chloé", "woman", []string{"man"}, 48.85, 2.35, nil)
	h.onboard(david, "David", "man", []string{"woman"}, 45.7640, 4.8357, nil) // Lyon, ~390 km

	// Location is stored rounded (privacy).
	var lat float64
	if err := h.pool.QueryRow(context.Background(), `SELECT latitude FROM profiles WHERE user_id = $1`, alice.UserID).Scan(&lat); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 {
		t.Fatalf("latitude must be rounded to 2 decimals, got %v", lat)
	}

	// --- Discovery ---
	aliceCards := h.discover(alice)
	if !containsCard(aliceCards, bruno.UserID) {
		t.Fatalf("Alice should discover Bruno")
	}
	if containsCard(aliceCards, chloe.UserID) || containsCard(aliceCards, david.UserID) || containsCard(aliceCards, alice.UserID) {
		t.Fatalf("discovery must respect gender, distance and exclude self")
	}
	for _, c := range aliceCards {
		if c.UserID == bruno.UserID {
			if c.DistanceKm == nil || *c.DistanceKm < 1 || *c.DistanceKm > 3 {
				t.Fatalf("expected approximate distance ~1-3 km, got %v", c.DistanceKm)
			}
			if c.SharedInterests != 2 {
				t.Fatalf("expected 2 shared interests, got %d", c.SharedInterests)
			}
			if len(c.Photos) != 1 {
				t.Fatalf("card should include photos")
			}
		}
	}

	// --- Realtime connections ---
	aliceWS := h.connectWS(alice.Token)
	brunoWS := h.connectWS(bruno.Token)

	// --- Like (no match yet) ---
	r := h.do(http.MethodPost, "/likes", alice.Token, map[string]any{"userId": bruno.UserID, "action": "like"})
	h.expect(r, http.StatusCreated, "alice likes bruno")
	var decision struct {
		Matched        bool `json:"matched"`
		AlreadyDecided bool `json:"alreadyDecided"`
		Match          *struct {
			ID             string `json:"id"`
			ConversationID string `json:"conversationId"`
			Peer           struct {
				UserID    string `json:"userId"`
				FirstName string `json:"firstName"`
			} `json:"peer"`
		} `json:"match"`
	}
	r.decode(t, &decision)
	if decision.Matched {
		t.Fatalf("single like must not match")
	}
	brunoWS.waitFor(t, realtime.EventNotificationCreated)

	// Duplicate like is idempotent.
	r = h.do(http.MethodPost, "/likes", alice.Token, map[string]any{"userId": bruno.UserID, "action": "pass"})
	h.expect(r, http.StatusOK, "duplicate decision")
	r.decode(t, &decision)
	if !decision.AlreadyDecided {
		t.Fatalf("second decision must be reported as already decided")
	}
	var likeRows int
	_ = h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM likes WHERE liker_user_id = $1 AND liked_user_id = $2 AND action = 'like'`, alice.UserID, bruno.UserID).Scan(&likeRows)
	if likeRows != 1 {
		t.Fatalf("expected exactly one like row, got %d", likeRows)
	}

	// Alice no longer sees Bruno.
	if containsCard(h.discover(alice), bruno.UserID) {
		t.Fatalf("already-liked profile must not reappear")
	}

	// Bruno sees Alice in "likes received" (free, no paywall).
	r = h.do(http.MethodGet, "/likes/received", bruno.Token, nil)
	h.expect(r, http.StatusOK, "likes received")
	var received struct {
		Profiles []card `json:"profiles"`
	}
	r.decode(t, &received)
	if !containsCard(received.Profiles, alice.UserID) {
		t.Fatalf("Bruno should see Alice's like")
	}

	// --- Mutual like => match ---
	r = h.do(http.MethodPost, "/likes", bruno.Token, map[string]any{"userId": alice.UserID, "action": "like"})
	h.expect(r, http.StatusCreated, "bruno likes alice")
	r.decode(t, &decision)
	if !decision.Matched || decision.Match == nil || decision.Match.Peer.UserID != alice.UserID {
		t.Fatalf("mutual like must create a match: %s", string(r.Body))
	}
	conversationID := decision.Match.ConversationID
	matchID := decision.Match.ID
	aliceWS.waitFor(t, realtime.EventMatchCreated)
	brunoWS.waitFor(t, realtime.EventMatchCreated)

	var matchRows int
	_ = h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE (user_a_id = $1 AND user_b_id = $2) OR (user_a_id = $2 AND user_b_id = $1)`, alice.UserID, bruno.UserID).Scan(&matchRows)
	if matchRows != 1 {
		t.Fatalf("expected exactly one match row, got %d", matchRows)
	}

	// Likes received is now empty for Bruno.
	r = h.do(http.MethodGet, "/likes/received", bruno.Token, nil)
	r.decode(t, &received)
	if containsCard(received.Profiles, alice.UserID) {
		t.Fatalf("handled like must leave the received list")
	}

	// --- Chat ---
	r = h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", alice.Token, map[string]string{"content": "  Salut Bruno ! "})
	h.expect(r, http.StatusCreated, "alice sends")
	var msg struct {
		ID       string `json:"id"`
		Content  string `json:"content"`
		SenderID string `json:"senderId"`
	}
	r.decode(t, &msg)
	if msg.Content != "Salut Bruno !" || msg.SenderID != alice.UserID {
		t.Fatalf("unexpected message: %+v", msg)
	}
	ev := brunoWS.waitFor(t, realtime.EventMessageCreated)
	if !strings.Contains(fmt.Sprint(ev.Data), "Salut Bruno") {
		t.Fatalf("realtime message payload mismatch: %v", ev.Data)
	}

	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", alice.Token, map[string]string{"content": "   "}), http.StatusBadRequest, "empty message")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", alice.Token, map[string]string{"content": strings.Repeat("a", 2001)}), http.StatusBadRequest, "long message")

	// Non-members can neither read nor write.
	h.expect(h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", chloe.Token, nil), http.StatusNotFound, "outsider read")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", chloe.Token, map[string]string{"content": "hi"}), http.StatusNotFound, "outsider write")
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/read", chloe.Token, nil), http.StatusNotFound, "outsider read receipt")
	h.expect(h.do(http.MethodGet, "/matches/"+matchID, chloe.Token, nil), http.StatusNotFound, "outsider match")

	// Matches list shows unread count for Bruno.
	r = h.do(http.MethodGet, "/matches", bruno.Token, nil)
	h.expect(r, http.StatusOK, "bruno matches")
	var matches struct {
		Matches []struct {
			ID          string `json:"id"`
			UnreadCount int    `json:"unreadCount"`
			LastMessage *struct {
				Content string `json:"content"`
			} `json:"lastMessage"`
			PeerLastReadAt *time.Time `json:"peerLastReadAt"`
		} `json:"matches"`
	}
	r.decode(t, &matches)
	if len(matches.Matches) != 1 || matches.Matches[0].UnreadCount != 1 || matches.Matches[0].LastMessage == nil {
		t.Fatalf("unexpected matches for bruno: %s", string(r.Body))
	}

	// Bruno reads the thread and marks it read; Alice gets a read receipt.
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", bruno.Token, nil)
	h.expect(r, http.StatusOK, "bruno reads")
	var thread struct {
		Messages []struct {
			Content string `json:"content"`
		} `json:"messages"`
		HasMore bool `json:"hasMore"`
	}
	r.decode(t, &thread)
	if len(thread.Messages) != 1 || thread.HasMore {
		t.Fatalf("unexpected thread: %s", string(r.Body))
	}
	h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/read", bruno.Token, nil), http.StatusOK, "mark read")
	aliceWS.waitFor(t, realtime.EventConversationRead)

	r = h.do(http.MethodGet, "/matches", alice.Token, nil)
	r.decode(t, &matches)
	if matches.Matches[0].PeerLastReadAt == nil {
		t.Fatalf("alice should see bruno's read receipt")
	}

	// Cursor pagination.
	for i := 0; i < 4; i++ {
		h.expect(h.do(http.MethodPost, "/conversations/"+conversationID+"/messages", bruno.Token, map[string]string{"content": fmt.Sprintf("message %d", i)}), http.StatusCreated, "send")
	}
	r = h.do(http.MethodGet, "/conversations/"+conversationID+"/messages?limit=2", alice.Token, nil)
	r.decode(t, &thread)
	if len(thread.Messages) != 2 || !thread.HasMore || thread.Messages[1].Content != "message 3" {
		t.Fatalf("unexpected first page: %s", string(r.Body))
	}

	// --- Profile view permissions ---
	h.expect(h.do(http.MethodGet, "/profiles/"+bruno.UserID, alice.Token, nil), http.StatusOK, "view match profile")

	// --- Notifications ---
	r = h.do(http.MethodGet, "/notifications", bruno.Token, nil)
	h.expect(r, http.StatusOK, "notifications")
	var notifs struct {
		Notifications []struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	r.decode(t, &notifs)
	if notifs.UnreadCount < 2 {
		t.Fatalf("bruno should have like + match notifications: %s", string(r.Body))
	}
	h.expect(h.do(http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", alice.Token, nil), http.StatusNotFound, "foreign notification")
	h.expect(h.do(http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", bruno.Token, nil), http.StatusOK, "mark notification read")
	h.expect(h.do(http.MethodPost, "/notifications/read-all", bruno.Token, nil), http.StatusNoContent, "read all")
	r = h.do(http.MethodGet, "/notifications", bruno.Token, nil)
	r.decode(t, &notifs)
	if notifs.UnreadCount != 0 {
		t.Fatalf("all notifications should be read")
	}

	// --- Privacy: pausing discovery hides the profile from new people ---
	h.expect(h.do(http.MethodPatch, "/me/privacy", chloe.Token, map[string]any{"discoverable": false}), http.StatusOK, "pause chloe")
	h.expect(h.do(http.MethodGet, "/profiles/"+chloe.UserID, bruno.Token, nil), http.StatusNotFound, "hidden profile")
	if containsCard(h.discover(bruno), chloe.UserID) {
		t.Fatalf("paused profile must not be discoverable")
	}

	// --- Report (auto-blocks) ---
	r = h.do(http.MethodPost, "/reports", alice.Token, map[string]any{"userId": david.UserID, "reason": "spam", "details": "Messages publicitaires"})
	h.expect(r, http.StatusCreated, "report")
	h.expect(h.do(http.MethodPost, "/reports", alice.Token, map[string]any{"userId": david.UserID, "reason": "not-a-reason"}), http.StatusBadRequest, "invalid reason")

	// --- Block ends the match and the conversation ---
	h.expect(h.do(http.MethodPost, "/blocks", alice.Token, map[string]any{"userId": bruno.UserID}), http.StatusNoContent, "block")
	brunoWS.waitFor(t, realtime.EventMatchEnded)
	h.expect(h.do(http.MethodGet, "/conversations/"+conversationID+"/messages", bruno.Token, nil), http.StatusNotFound, "blocked conversation")
	h.expect(h.do(http.MethodGet, "/profiles/"+alice.UserID, bruno.Token, nil), http.StatusNotFound, "blocked profile")
	h.expect(h.do(http.MethodPost, "/likes", bruno.Token, map[string]any{"userId": alice.UserID, "action": "like"}), http.StatusNotFound, "like blocked user")
	r = h.do(http.MethodGet, "/blocks", alice.Token, nil)
	h.expect(r, http.StatusOK, "list blocks")
	if !strings.Contains(string(r.Body), bruno.UserID) || !strings.Contains(string(r.Body), david.UserID) {
		t.Fatalf("block list should contain Bruno and David (reported): %s", string(r.Body))
	}
	h.expect(h.do(http.MethodDelete, "/blocks/"+bruno.UserID, alice.Token, nil), http.StatusNoContent, "unblock")
	h.expect(h.do(http.MethodDelete, "/blocks/"+bruno.UserID, alice.Token, nil), http.StatusNotFound, "unblock twice")
}

func TestUnmatchAndAccountDeletion(t *testing.T) {
	h := newHarness(t, generousLimits())
	emma := h.register("emma")
	felix := h.register("felix")
	h.onboard(emma, "Emma", "woman", []string{"man", "woman", "nonbinary"}, 43.6, 1.44, nil)
	h.onboard(felix, "Félix", "nonbinary", []string{"woman"}, 43.61, 1.45, nil)

	h.expect(h.do(http.MethodPost, "/likes", emma.Token, map[string]any{"userId": felix.UserID, "action": "like"}), http.StatusCreated, "like")
	r := h.do(http.MethodPost, "/likes", felix.Token, map[string]any{"userId": emma.UserID, "action": "like"})
	h.expect(r, http.StatusCreated, "like back")
	var decision struct {
		Match struct {
			ID             string `json:"id"`
			ConversationID string `json:"conversationId"`
		} `json:"match"`
	}
	r.decode(t, &decision)
	h.expect(h.do(http.MethodPost, "/conversations/"+decision.Match.ConversationID+"/messages", emma.Token, map[string]string{"content": "Coucou"}), http.StatusCreated, "send")

	// Unmatch removes the conversation for both; they do not reappear.
	h.expect(h.do(http.MethodDelete, "/matches/"+decision.Match.ID, felix.Token, nil), http.StatusNoContent, "unmatch")
	h.expect(h.do(http.MethodGet, "/conversations/"+decision.Match.ConversationID+"/messages", emma.Token, nil), http.StatusNotFound, "after unmatch")
	h.expect(h.do(http.MethodDelete, "/matches/"+decision.Match.ID, emma.Token, nil), http.StatusNotFound, "unmatch twice")
	if containsCard(h.discover(emma), felix.UserID) {
		t.Fatalf("unmatched profile must not reappear in discovery")
	}

	// Account deletion requires the password and removes everything.
	ws := h.connectWS(emma.Token)
	h.expect(h.do(http.MethodDelete, "/me", emma.Token, map[string]string{"password": "WrongPassword1"}), http.StatusForbidden, "delete wrong password")
	h.expect(h.do(http.MethodDelete, "/me", emma.Token, map[string]string{"password": "Password123"}), http.StatusNoContent, "delete account")
	select {
	case _, ok := <-ws.events:
		for ok {
			_, ok = <-ws.events
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("websocket should be closed after account deletion")
	}
	for _, table := range []string{"profiles", "photos", "preferences", "likes", "notifications", "sessions"} {
		var count int
		col := "user_id"
		if table == "likes" {
			col = "liker_user_id"
		}
		if err := h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM `+table+` WHERE `+col+` = $1`, emma.UserID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("%s still has %d rows for the deleted user", table, count)
		}
	}
	h.expect(h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": emma.Email, "password": "Password123"}), http.StatusUnauthorized, "login after delete")
}

func TestConcurrentMutualLikesCreateSingleMatch(t *testing.T) {
	h := newHarness(t, generousLimits())
	gina := h.register("gina")
	hugo := h.register("hugo")
	h.onboard(gina, "Gina", "woman", []string{"man"}, 50.63, 3.06, nil)
	h.onboard(hugo, "Hugo", "man", []string{"woman"}, 50.63, 3.07, nil)

	done := make(chan int, 2)
	go func() {
		done <- h.do(http.MethodPost, "/likes", gina.Token, map[string]any{"userId": hugo.UserID, "action": "like"}).Status
	}()
	go func() {
		done <- h.do(http.MethodPost, "/likes", hugo.Token, map[string]any{"userId": gina.UserID, "action": "like"}).Status
	}()
	for i := 0; i < 2; i++ {
		if status := <-done; status != http.StatusCreated {
			t.Fatalf("concurrent like failed with %d", status)
		}
	}
	var count int
	_ = h.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE (user_a_id = $1 AND user_b_id = $2) OR (user_a_id = $2 AND user_b_id = $1)`, gina.UserID, hugo.UserID).Scan(&count)
	if count != 1 {
		t.Fatalf("expected exactly one match, got %d", count)
	}
}

func TestRevokedSessionsLoseAccessImmediately(t *testing.T) {
	h := newHarness(t, generousLimits())
	email := fmt.Sprintf("revoke_%d@hearth.test", time.Now().UnixNano())
	h.emails = append(h.emails, email)
	r := h.do(http.MethodPost, "/auth/register", "", map[string]string{"email": email, "password": "Password123"})
	h.expect(r, http.StatusCreated, "register")
	var auth struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	r.decode(t, &auth)
	h.expect(h.do(http.MethodGet, "/me", auth.AccessToken, nil), http.StatusOK, "me before logout")

	// A refresh token can be used only once, even concurrently.
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() {
			results <- h.do(http.MethodPost, "/auth/refresh", "", map[string]string{"refreshToken": auth.RefreshToken}).Status
		}()
	}
	ok := 0
	for i := 0; i < 2; i++ {
		if <-results == http.StatusOK {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("refresh token reuse must succeed exactly once, got %d", ok)
	}

	// Logging out revokes the session: its access token stops working at once.
	r = h.do(http.MethodPost, "/auth/login", "", map[string]string{"email": email, "password": "Password123"})
	h.expect(r, http.StatusOK, "login")
	var second struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	r.decode(t, &second)
	h.expect(h.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": second.RefreshToken}), http.StatusNoContent, "logout")
	h.expect(h.do(http.MethodGet, "/me", second.AccessToken, nil), http.StatusUnauthorized, "access token after logout")
}

func TestBlockRemovesNotificationsAboutTheOtherPerson(t *testing.T) {
	h := newHarness(t, generousLimits())
	ines := h.register("ines")
	jules := h.register("jules")
	h.onboard(ines, "Inès", "woman", []string{"man"}, 47.21, -1.55, nil)
	h.onboard(jules, "Jules", "man", []string{"woman"}, 47.22, -1.55, nil)
	h.expect(h.do(http.MethodPost, "/likes", ines.Token, map[string]any{"userId": jules.UserID, "action": "like"}), http.StatusCreated, "like")
	h.expect(h.do(http.MethodPost, "/likes", jules.Token, map[string]any{"userId": ines.UserID, "action": "like"}), http.StatusCreated, "match")
	h.expect(h.do(http.MethodPost, "/blocks", jules.Token, map[string]any{"userId": ines.UserID}), http.StatusNoContent, "block")
	r := h.do(http.MethodGet, "/notifications", ines.Token, nil)
	if strings.Contains(string(r.Body), jules.UserID) || strings.Contains(string(r.Body), "Jules") {
		t.Fatalf("notifications must not mention a person who blocked you: %s", string(r.Body))
	}
	r = h.do(http.MethodGet, "/matches", ines.Token, nil)
	if strings.Contains(string(r.Body), jules.UserID) {
		t.Fatalf("blocked pair must not be listed as a match")
	}
}
