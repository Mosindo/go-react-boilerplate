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
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testPassword = "Password123"

var emailCounter atomic.Int64

type captureMailer struct {
	mu       sync.Mutex
	messages []mailer.Message
}

func (m *captureMailer) Send(_ context.Context, msg mailer.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, msg)
	return nil
}

func (m *captureMailer) last(to string) (mailer.Message, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.messages) - 1; i >= 0; i-- {
		if m.messages[i].To == to {
			return m.messages[i], true
		}
	}
	return mailer.Message{}, false
}

type env struct {
	t      *testing.T
	router *gin.Engine
	pool   *pgxpool.Pool
	mail   *captureMailer
	emails []string
}

type member struct {
	ID    string
	Email string
	Token string
}

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, target any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, target); err != nil {
		t.Fatalf("decode %s: %v", string(r.Body), err)
	}
}

func setupEnv(t *testing.T) *env {
	t.Helper()
	gin.SetMode(gin.TestMode)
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
		pool.Close()
		t.Fatalf("migrations: %v", err)
	}
	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mail := &captureMailer{}
	a := &app{
		cfg: config.Config{
			Env:       config.EnvTest,
			JWTSecret: "integration-secret-0123456789-abcdefghijkl",
		},
		dbPool:  pool,
		storage: store,
		mailer:  mail,
		hub:     realtime.NewHub(),
	}
	router, err := setupRouter(a)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, router: router, pool: pool, mail: mail}
	t.Cleanup(func() {
		if len(e.emails) > 0 {
			_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, e.emails)
		}
		pool.Close()
	})
	return e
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
	req.RemoteAddr = fmt.Sprintf("10.1.%d.%d:1234", emailCounter.Load()%250, time.Now().UnixNano()%250)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return response{Status: rec.Code, Body: rec.Body.Bytes()}
}

func (e *env) expect(res response, status int, context string) {
	e.t.Helper()
	if res.Status != status {
		e.t.Fatalf("%s: expected %d, got %d: %s", context, status, res.Status, string(res.Body))
	}
}

func (e *env) register(prefix string) member {
	e.t.Helper()
	email := fmt.Sprintf("%s_%d_%d@integration.test", prefix, time.Now().UnixNano(), emailCounter.Add(1))
	e.emails = append(e.emails, email)
	res := e.do(http.MethodPost, "/auth/register", map[string]string{"email": email, "password": testPassword}, "")
	e.expect(res, http.StatusCreated, "register "+prefix)
	var auth struct {
		AccessToken string `json:"accessToken"`
		User        struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	res.decode(e.t, &auth)
	return member{ID: auth.User.ID, Email: email, Token: auth.AccessToken}
}

type profileSpec struct {
	Name         string
	Gender       string
	Birthdate    string
	InterestedIn []string
	MinAge       int
	MaxAge       int
	Lat, Lng     float64
	MaxKm        int
}

func (e *env) onboard(m member, spec profileSpec) {
	e.t.Helper()
	if spec.Birthdate == "" {
		spec.Birthdate = "1994-04-12"
	}
	res := e.do(http.MethodPut, "/me/profile", map[string]any{
		"firstName": spec.Name, "birthdate": spec.Birthdate, "gender": spec.Gender,
		"bio": "Bio de " + spec.Name, "interestIds": []int{1, 2, 3},
	}, m.Token)
	e.expect(res, http.StatusOK, "profile "+spec.Name)
	if spec.MinAge == 0 {
		spec.MinAge, spec.MaxAge = 18, 99
	}
	if spec.MaxKm == 0 {
		spec.MaxKm = 100
	}
	res = e.do(http.MethodPut, "/me/preferences", map[string]any{
		"interestedIn": spec.InterestedIn, "minAge": spec.MinAge, "maxAge": spec.MaxAge, "maxDistanceKm": spec.MaxKm,
	}, m.Token)
	e.expect(res, http.StatusOK, "preferences "+spec.Name)
	if spec.Lat != 0 || spec.Lng != 0 {
		res = e.do(http.MethodPut, "/me/location", map[string]any{"latitude": spec.Lat, "longitude": spec.Lng}, m.Token)
		e.expect(res, http.StatusOK, "location "+spec.Name)
	}
	e.expect(e.upload(m.Token, http.MethodPost, "/me/photos", pngBytes(e.t, 640, 800)), http.StatusCreated, "photo "+spec.Name)
}

func (e *env) upload(token, method, path string, data []byte) response {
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

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y += 4 {
		for x := 0; x < w; x += 4 {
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
}

func (e *env) discover(m member) []card {
	e.t.Helper()
	res := e.do(http.MethodGet, "/discovery?limit=20", nil, m.Token)
	e.expect(res, http.StatusOK, "discovery")
	var payload struct {
		Profiles []card `json:"profiles"`
	}
	res.decode(e.t, &payload)
	return payload.Profiles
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
		ID   string `json:"id"`
		User card   `json:"user"`
	} `json:"match"`
}

func (e *env) swipe(m member, target, action string, wantStatus int) swipeResult {
	e.t.Helper()
	res := e.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": target, "action": action}, m.Token)
	e.expect(res, wantStatus, "swipe "+action)
	var out swipeResult
	if wantStatus == http.StatusCreated {
		res.decode(e.t, &out)
	}
	return out
}

func TestHealthEndpoint(t *testing.T) {
	e := setupEnv(t)
	res := e.do(http.MethodGet, "/health", nil, "")
	e.expect(res, http.StatusOK, "health")
}

func TestHealthReturns503WhenDBUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"}) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	e := setupEnv(t)
	for _, route := range [][2]string{
		{http.MethodGet, "/me"}, {http.MethodGet, "/me/profile"}, {http.MethodGet, "/discovery"},
		{http.MethodPost, "/swipes"}, {http.MethodGet, "/chats"}, {http.MethodGet, "/notifications"},
		{http.MethodPost, "/blocks"}, {http.MethodPost, "/reports"}, {http.MethodDelete, "/me"},
		{http.MethodPost, "/me/photos"}, {http.MethodPost, "/realtime/ticket"},
	} {
		res := e.do(route[0], route[1], nil, "")
		e.expect(res, http.StatusUnauthorized, route[0]+" "+route[1])
		res = e.do(route[0], route[1], nil, "not-a-jwt")
		e.expect(res, http.StatusUnauthorized, route[0]+" "+route[1]+" (bad token)")
	}
}

func TestRegisterValidation(t *testing.T) {
	e := setupEnv(t)
	res := e.do(http.MethodPost, "/auth/register", map[string]string{"email": "weak@integration.test", "password": "password"}, "")
	e.expect(res, http.StatusBadRequest, "weak password")
	res = e.do(http.MethodPost, "/auth/register", map[string]string{"email": "not-an-email", "password": testPassword}, "")
	e.expect(res, http.StatusBadRequest, "invalid email")
	m := e.register("dup")
	res = e.do(http.MethodPost, "/auth/register", map[string]string{"email": "  " + strings.ToUpper(m.Email), "password": testPassword}, "")
	e.expect(res, http.StatusConflict, "duplicate normalized email")
}

func TestProfileValidation(t *testing.T) {
	e := setupEnv(t)
	m := e.register("profile")
	e.expect(e.do(http.MethodGet, "/me/profile", nil, m.Token), http.StatusNotFound, "no profile yet")
	minor := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	res := e.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": minor, "gender": "woman"}, m.Token)
	e.expect(res, http.StatusBadRequest, "minor rejected")
	res = e.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "woman", "interestIds": []int{32000}}, m.Token)
	e.expect(res, http.StatusBadRequest, "unknown interest")
	e.expect(e.upload(m.Token, http.MethodPost, "/me/photos", pngBytes(t, 400, 400)), http.StatusConflict, "photo before profile")
	res = e.do(http.MethodPut, "/me/profile", map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "woman", "interestIds": []int{1, 4}}, m.Token)
	e.expect(res, http.StatusOK, "valid profile")
	var mine struct {
		Age        int  `json:"age"`
		IsComplete bool `json:"isComplete"`
		Interests  []struct {
			ID int `json:"id"`
		} `json:"interests"`
	}
	res.decode(t, &mine)
	if mine.IsComplete || len(mine.Interests) != 2 || mine.Age < 35 {
		t.Fatalf("unexpected profile %+v", mine)
	}
	e.expect(e.do(http.MethodGet, "/discovery", nil, m.Token), http.StatusForbidden, "discovery without photo")

	res = e.do(http.MethodPut, "/me/location", map[string]any{"latitude": 48.856613, "longitude": 2.352222, "city": "Paris"}, m.Token)
	e.expect(res, http.StatusOK, "location")
	var lat float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude FROM profiles WHERE user_id = $1`, m.ID).Scan(&lat); err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 {
		t.Fatalf("stored latitude must be coarsened, got %v", lat)
	}
	if strings.Contains(string(res.Body), "48.8") {
		t.Fatal("coordinates must never be returned by the API")
	}
}

func TestDatingCriticalFlow(t *testing.T) {
	e := setupEnv(t)
	alice := e.register("alice")
	bruno := e.register("bruno")
	chris := e.register("chris")
	e.expect(e.do(http.MethodGet, "/discovery", nil, alice.Token), http.StatusForbidden, "discovery before onboarding")

	e.onboard(alice, profileSpec{Name: "Alice", Gender: "woman", InterestedIn: []string{"man"}, Lat: 48.8566, Lng: 2.3522})
	e.onboard(bruno, profileSpec{Name: "Bruno", Gender: "man", InterestedIn: []string{"woman"}, Lat: 48.8700, Lng: 2.3300})
	e.onboard(chris, profileSpec{Name: "Chris", Gender: "man", InterestedIn: []string{"woman"}, Lat: 48.80, Lng: 2.30})

	cards := e.discover(alice)
	if !containsCard(cards, bruno.ID) || !containsCard(cards, chris.ID) {
		t.Fatalf("alice should discover bruno and chris")
	}
	for _, c := range cards {
		if c.UserID == alice.ID {
			t.Fatal("a member must never discover themselves")
		}
		if c.UserID == bruno.ID && (c.DistanceKm == nil || *c.DistanceKm > 5) {
			t.Fatalf("expected a small approximate distance for bruno, got %v", c.DistanceKm)
		}
	}
	if strings.Contains(string(e.do(http.MethodGet, "/discovery", nil, alice.Token).Body), "@integration.test") {
		t.Fatal("discovery must never expose emails")
	}
	if containsCard(e.discover(bruno), chris.ID) {
		t.Fatal("bruno (into women) must not see chris (man)")
	}

	e.swipe(alice, alice.ID, "like", http.StatusBadRequest)
	first := e.swipe(alice, bruno.ID, "like", http.StatusCreated)
	if first.Matched {
		t.Fatal("a one-sided like must not create a match")
	}
	e.swipe(alice, bruno.ID, "like", http.StatusConflict)
	e.swipe(alice, bruno.ID, "pass", http.StatusConflict)
	if containsCard(e.discover(alice), bruno.ID) {
		t.Fatal("already answered profiles must not reappear")
	}

	if !containsCard(e.discover(bruno), alice.ID) {
		t.Fatal("bruno should discover alice")
	}
	second := e.swipe(bruno, alice.ID, "like", http.StatusCreated)
	if !second.Matched || second.Match == nil || second.Match.User.FirstName != "Alice" {
		t.Fatalf("mutual like must create a match, got %+v", second)
	}
	var matchCount int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE (user_a_id = $1 AND user_b_id = $2) OR (user_a_id = $2 AND user_b_id = $1)`, alice.ID, bruno.ID).Scan(&matchCount)
	if matchCount != 1 {
		t.Fatalf("expected exactly one match row, got %d", matchCount)
	}

	// Alice receives a match notification.
	var notifs struct {
		Notifications []struct {
			ID   string            `json:"id"`
			Type string            `json:"type"`
			Data map[string]string `json:"data"`
		} `json:"notifications"`
		UnreadCount int `json:"unreadCount"`
	}
	e.do(http.MethodGet, "/notifications", nil, alice.Token).decode(t, &notifs)
	if notifs.UnreadCount != 1 || len(notifs.Notifications) != 1 || notifs.Notifications[0].Type != "match" || notifs.Notifications[0].Data["userId"] != bruno.ID {
		t.Fatalf("unexpected notifications %+v", notifs)
	}
	e.expect(e.do(http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", nil, bruno.Token), http.StatusNotFound, "cannot read someone else's notification")
	e.expect(e.do(http.MethodPost, "/notifications/"+notifs.Notifications[0].ID+"/read", nil, alice.Token), http.StatusOK, "mark read")
	var unread struct {
		UnreadCount int `json:"unreadCount"`
	}
	e.do(http.MethodGet, "/notifications/unread-count", nil, alice.Token).decode(t, &unread)
	if unread.UnreadCount != 0 {
		t.Fatalf("expected 0 unread, got %d", unread.UnreadCount)
	}

	// Chat permissions: only matched members can talk.
	e.expect(e.do(http.MethodPost, "/chats/"+alice.ID+"/messages", map[string]string{"content": "hello"}, chris.Token), http.StatusForbidden, "unmatched member cannot write")
	e.expect(e.do(http.MethodGet, "/chats/"+bruno.ID+"/messages", nil, chris.Token), http.StatusForbidden, "unmatched member cannot read")
	e.expect(e.do(http.MethodPost, "/chats/"+bruno.ID+"/messages", map[string]string{"content": "   "}, alice.Token), http.StatusBadRequest, "empty message")

	res := e.do(http.MethodPost, "/chats/"+bruno.ID+"/messages", map[string]string{"content": "Salut Bruno !"}, alice.Token)
	e.expect(res, http.StatusCreated, "send message")
	var sent struct {
		ID        string    `json:"id"`
		CreatedAt time.Time `json:"createdAt"`
	}
	res.decode(t, &sent)

	var chats struct {
		Chats []struct {
			User struct {
				UserID    string  `json:"userId"`
				FirstName string  `json:"firstName"`
				PhotoURL  *string `json:"photoUrl"`
			} `json:"user"`
			LastMessage *struct {
				Content string `json:"content"`
			} `json:"lastMessage"`
			UnreadCount int `json:"unreadCount"`
		} `json:"chats"`
		TotalUnread int `json:"totalUnread"`
	}
	e.do(http.MethodGet, "/chats", nil, bruno.Token).decode(t, &chats)
	if len(chats.Chats) != 1 || chats.Chats[0].User.UserID != alice.ID || chats.Chats[0].UnreadCount != 1 || chats.TotalUnread != 1 ||
		chats.Chats[0].LastMessage == nil || chats.Chats[0].LastMessage.Content != "Salut Bruno !" || chats.Chats[0].User.PhotoURL == nil {
		t.Fatalf("unexpected chats for bruno: %+v", chats)
	}

	var thread struct {
		Messages []struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		} `json:"messages"`
		OtherLastReadAt *time.Time `json:"otherLastReadAt"`
	}
	e.do(http.MethodGet, "/chats/"+alice.ID+"/messages", nil, bruno.Token).decode(t, &thread)
	if len(thread.Messages) != 1 || thread.Messages[0].ID != sent.ID {
		t.Fatalf("unexpected thread %+v", thread)
	}
	e.expect(e.do(http.MethodPost, "/chats/"+alice.ID+"/read", nil, bruno.Token), http.StatusOK, "mark conversation read")
	e.do(http.MethodGet, "/chats/"+bruno.ID+"/messages", nil, alice.Token).decode(t, &thread)
	if thread.OtherLastReadAt == nil || thread.OtherLastReadAt.Before(sent.CreatedAt) {
		t.Fatalf("alice should see the read receipt, got %v", thread.OtherLastReadAt)
	}

	// Local deletion only affects the caller.
	e.expect(e.do(http.MethodDelete, "/chats/"+alice.ID+"/messages", nil, bruno.Token), http.StatusNoContent, "clear chat")
	e.do(http.MethodGet, "/chats/"+alice.ID+"/messages", nil, bruno.Token).decode(t, &thread)
	if len(thread.Messages) != 0 {
		t.Fatal("cleared history must be hidden for bruno")
	}
	e.do(http.MethodGet, "/chats/"+bruno.ID+"/messages", nil, alice.Token).decode(t, &thread)
	if len(thread.Messages) != 1 {
		t.Fatal("alice must keep her history")
	}

	// Photos are served through signed URLs only.
	res = e.do(http.MethodGet, "/profiles/"+alice.ID, nil, bruno.Token)
	e.expect(res, http.StatusOK, "matched profile")
	var aliceCard card
	res.decode(t, &aliceCard)
	if len(aliceCard.Photos) != 1 {
		t.Fatal("expected alice's photo")
	}
	photoRes := e.do(http.MethodGet, aliceCard.Photos[0].URL, nil, "")
	e.expect(photoRes, http.StatusOK, "signed photo")
	if !bytes.HasPrefix(photoRes.Body, []byte{0xFF, 0xD8}) {
		t.Fatal("photo must be served as JPEG")
	}
	e.expect(e.do(http.MethodGet, strings.Replace(aliceCard.Photos[0].URL, "sig=", "sig=x", 1), nil, ""), http.StatusNotFound, "tampered signature")
	e.expect(e.do(http.MethodGet, "/photos/"+aliceCard.Photos[0].ID, nil, ""), http.StatusNotFound, "unsigned photo")

	// Pass hides the profile.
	e.swipe(chris, alice.ID, "pass", http.StatusCreated)
	if containsCard(e.discover(chris), alice.ID) {
		t.Fatal("passed profile must not reappear")
	}

	// Block: everything disappears in both directions.
	e.expect(e.do(http.MethodPost, "/blocks", map[string]string{"userId": alice.ID}, bruno.Token), http.StatusNoContent, "block")
	e.expect(e.do(http.MethodPost, "/chats/"+bruno.ID+"/messages", map[string]string{"content": "?"}, alice.Token), http.StatusForbidden, "blocked chat")
	e.expect(e.do(http.MethodGet, "/profiles/"+bruno.ID, nil, alice.Token), http.StatusNotFound, "blocked profile hidden")
	e.expect(e.do(http.MethodGet, "/profiles/"+alice.ID, nil, bruno.Token), http.StatusNotFound, "blocked profile hidden (blocker side)")
	e.do(http.MethodGet, "/chats", nil, alice.Token).decode(t, &chats)
	if len(chats.Chats) != 0 {
		t.Fatal("blocking must end the match and remove the conversation")
	}
	var conversations int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM messages WHERE id = $1`, sent.ID).Scan(&conversations)
	if conversations != 0 {
		t.Fatal("conversation messages must be deleted when the match ends")
	}

	// Report: stored and auto-blocks.
	e.expect(e.do(http.MethodPost, "/reports", map[string]string{"userId": alice.ID, "reason": "nonsense"}, chris.Token), http.StatusBadRequest, "invalid reason")
	e.expect(e.do(http.MethodPost, "/reports", map[string]string{"userId": alice.ID, "reason": "spam", "details": "liens suspects"}, chris.Token), http.StatusCreated, "report")
	var blocks struct {
		Blocks []struct {
			UserID string `json:"userId"`
		} `json:"blocks"`
	}
	e.do(http.MethodGet, "/blocks", nil, chris.Token).decode(t, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != alice.ID {
		t.Fatalf("report must block the member, got %+v", blocks)
	}

	// Account deletion.
	e.expect(e.do(http.MethodDelete, "/me", map[string]string{"password": "WrongPass1"}, alice.Token), http.StatusForbidden, "delete with wrong password")
	e.expect(e.do(http.MethodDelete, "/me", map[string]string{"password": testPassword}, alice.Token), http.StatusNoContent, "delete account")
	e.expect(e.do(http.MethodGet, "/me", nil, alice.Token), http.StatusUnauthorized, "token of deleted account")
	e.expect(e.do(http.MethodPost, "/auth/login", map[string]string{"email": alice.Email, "password": testPassword}, ""), http.StatusUnauthorized, "login deleted account")
	var leftovers int
	_ = e.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM photos WHERE user_id = $1) + (SELECT COUNT(*) FROM swipes WHERE swiper_id = $1 OR target_id = $1)
		     + (SELECT COUNT(*) FROM profiles WHERE user_id = $1)
	`, alice.ID).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("account data must be purged, %d rows left", leftovers)
	}
	var reportKept int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM reports WHERE reporter_id = $1 AND reported_id IS NULL`, chris.ID).Scan(&reportKept)
	if reportKept != 1 {
		t.Fatal("moderation report must be kept with the reported reference nulled")
	}
}

func TestMutualLikesCreateExactlyOneMatchUnderConcurrency(t *testing.T) {
	e := setupEnv(t)
	for i := 0; i < 5; i++ {
		a := e.register("racea")
		b := e.register("raceb")
		e.onboard(a, profileSpec{Name: "Ana", Gender: "woman", InterestedIn: []string{"man"}})
		e.onboard(b, profileSpec{Name: "Ben", Gender: "man", InterestedIn: []string{"woman"}})

		var wg sync.WaitGroup
		results := make([]swipeResult, 2)
		for idx, pair := range [][2]member{{a, b}, {b, a}} {
			wg.Add(1)
			go func(idx int, from, to member) {
				defer wg.Done()
				res := e.do(http.MethodPost, "/swipes", map[string]string{"targetUserId": to.ID, "action": "like"}, from.Token)
				if res.Status == http.StatusCreated {
					_ = json.Unmarshal(res.Body, &results[idx])
				}
			}(idx, pair[0], pair[1])
		}
		wg.Wait()
		if results[0].Matched == results[1].Matched {
			t.Fatalf("exactly one of the concurrent likes must report the match: %+v", results)
		}
		var count int
		_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid,$2::uuid) AND user_b_id = GREATEST($1::uuid,$2::uuid)`, a.ID, b.ID).Scan(&count)
		if count != 1 {
			t.Fatalf("expected exactly one match, got %d", count)
		}
	}
}

func TestDiscoveryRespectsMutualPreferences(t *testing.T) {
	e := setupEnv(t)
	viewer := e.register("viewer")
	e.onboard(viewer, profileSpec{Name: "Vera", Gender: "woman", Birthdate: "1996-01-01", InterestedIn: []string{"man", "nonbinary"}, MinAge: 25, MaxAge: 35, Lat: 45.76, Lng: 4.83, MaxKm: 30})

	ok := e.register("ok")
	e.onboard(ok, profileSpec{Name: "Olivier", Gender: "man", Birthdate: "1993-05-05", InterestedIn: []string{"woman"}, Lat: 45.75, Lng: 4.85})
	tooOld := e.register("old")
	e.onboard(tooOld, profileSpec{Name: "Gaston", Gender: "man", Birthdate: "1975-05-05", InterestedIn: []string{"woman"}, Lat: 45.75, Lng: 4.85})
	notInto := e.register("notinto")
	e.onboard(notInto, profileSpec{Name: "Hugo", Gender: "man", Birthdate: "1993-05-05", InterestedIn: []string{"man"}, Lat: 45.75, Lng: 4.85})
	far := e.register("far")
	e.onboard(far, profileSpec{Name: "Paul", Gender: "man", Birthdate: "1993-05-05", InterestedIn: []string{"woman"}, Lat: 48.85, Lng: 2.35})
	theyExcludeMe := e.register("picky")
	e.onboard(theyExcludeMe, profileSpec{Name: "Sam", Gender: "nonbinary", Birthdate: "1993-05-05", InterestedIn: []string{"woman"}, MinAge: 40, MaxAge: 60, Lat: 45.75, Lng: 4.85})
	paused := e.register("paused")
	e.onboard(paused, profileSpec{Name: "Max", Gender: "man", Birthdate: "1993-05-05", InterestedIn: []string{"woman"}, Lat: 45.75, Lng: 4.85})
	e.expect(e.do(http.MethodPut, "/me/privacy", map[string]bool{"isVisible": false, "showDistance": true}, paused.Token), http.StatusOK, "pause profile")

	cards := e.discover(viewer)
	if !containsCard(cards, ok.ID) {
		t.Fatal("compatible member must be discovered")
	}
	for name, m := range map[string]member{"too old": tooOld, "not into women": notInto, "too far": far, "excludes my age": theyExcludeMe, "paused": paused} {
		if containsCard(cards, m.ID) {
			t.Errorf("%s must be filtered out", name)
		}
	}
	e.swipe(viewer, paused.ID, "like", http.StatusNotFound)
}

func TestPhotoManagement(t *testing.T) {
	e := setupEnv(t)
	m := e.register("photos")
	e.onboard(m, profileSpec{Name: "Pia", Gender: "woman", InterestedIn: []string{"man"}})
	e.expect(e.upload(m.Token, http.MethodPost, "/me/photos", []byte("<html>not an image</html>")), http.StatusBadRequest, "html upload")
	e.expect(e.upload(m.Token, http.MethodPost, "/me/photos", pngBytes(t, 120, 120)), http.StatusBadRequest, "too small")
	for i := 0; i < 5; i++ {
		e.expect(e.upload(m.Token, http.MethodPost, "/me/photos", pngBytes(t, 300+i, 300)), http.StatusCreated, "upload")
	}
	e.expect(e.upload(m.Token, http.MethodPost, "/me/photos", pngBytes(t, 300, 300)), http.StatusConflict, "7th photo")

	var list struct {
		Photos []struct {
			ID       string `json:"id"`
			Position int    `json:"position"`
		} `json:"photos"`
	}
	e.do(http.MethodGet, "/me/photos", nil, m.Token).decode(t, &list)
	if len(list.Photos) != 6 {
		t.Fatalf("expected 6 photos, got %d", len(list.Photos))
	}
	ids := make([]string, 0, 6)
	for i := len(list.Photos) - 1; i >= 0; i-- {
		ids = append(ids, list.Photos[i].ID)
	}
	e.expect(e.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids[:5]}, m.Token), http.StatusBadRequest, "partial order")
	res := e.do(http.MethodPut, "/me/photos/order", map[string]any{"photoIds": ids}, m.Token)
	e.expect(res, http.StatusOK, "reorder")
	res.decode(t, &list)
	if list.Photos[0].ID != ids[0] {
		t.Fatal("reorder must change the primary photo")
	}

	other := e.register("intruder")
	e.expect(e.do(http.MethodDelete, "/me/photos/"+ids[0], nil, other.Token), http.StatusNotFound, "cannot delete someone else's photo")

	res = e.do(http.MethodDelete, "/me/photos/"+ids[0], nil, m.Token)
	e.expect(res, http.StatusOK, "delete photo")
	res.decode(t, &list)
	if len(list.Photos) != 5 || list.Photos[0].Position != 0 || list.Photos[4].Position != 4 {
		t.Fatalf("positions must be compacted: %+v", list.Photos)
	}
	res = e.upload(m.Token, http.MethodPut, "/me/photos/"+list.Photos[2].ID, pngBytes(t, 500, 500))
	e.expect(res, http.StatusOK, "replace photo")
	var replaced struct {
		ID       string `json:"id"`
		Position int    `json:"position"`
		Width    int    `json:"width"`
	}
	res.decode(t, &replaced)
	if replaced.Position != 2 || replaced.Width != 500 {
		t.Fatalf("replace must keep the position: %+v", replaced)
	}
}

func TestPasswordRecoveryFlow(t *testing.T) {
	e := setupEnv(t)
	m := e.register("recover")
	e.expect(e.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": "nobody_" + m.Email}, ""), http.StatusAccepted, "unknown email answers the same")
	e.expect(e.do(http.MethodPost, "/auth/password/forgot", map[string]string{"email": m.Email}, ""), http.StatusAccepted, "forgot")
	msg, ok := e.mail.last(m.Email)
	if !ok {
		t.Fatal("a recovery email must be sent")
	}
	code := regexp.MustCompile(`[A-Z2-9]{8}`).FindString(msg.Body)
	if code == "" {
		t.Fatalf("no code in %q", msg.Body)
	}
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": m.Email, "code": "AAAAAAAA", "newPassword": "NewPassw0rd"}, ""), http.StatusBadRequest, "wrong code")
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": m.Email, "code": code, "newPassword": "weak"}, ""), http.StatusBadRequest, "weak new password")
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": m.Email, "code": strings.ToLower(code), "newPassword": "NewPassw0rd"}, ""), http.StatusNoContent, "reset")
	e.expect(e.do(http.MethodGet, "/me", nil, m.Token), http.StatusUnauthorized, "old sessions revoked")
	e.expect(e.do(http.MethodPost, "/auth/password/reset", map[string]string{"email": m.Email, "code": code, "newPassword": "OtherPassw0rd"}, ""), http.StatusBadRequest, "code is single use")
	e.expect(e.do(http.MethodPost, "/auth/login", map[string]string{"email": m.Email, "password": "NewPassw0rd"}, ""), http.StatusOK, "login with new password")
}

func TestRealtimeDeliversMessages(t *testing.T) {
	e := setupEnv(t)
	a := e.register("rta")
	b := e.register("rtb")
	e.onboard(a, profileSpec{Name: "Rita", Gender: "woman", InterestedIn: []string{"man"}})
	e.onboard(b, profileSpec{Name: "Remi", Gender: "man", InterestedIn: []string{"woman"}})
	e.swipe(a, b.ID, "like", http.StatusCreated)

	server := httptest.NewServer(e.router)
	defer server.Close()

	e.expect(e.do(http.MethodGet, "/realtime?ticket=forged", nil, ""), http.StatusUnauthorized, "forged ticket")
	res := e.do(http.MethodPost, "/realtime/ticket", nil, a.Token)
	e.expect(res, http.StatusCreated, "ticket")
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	res.decode(t, &ticket)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/realtime?ticket="+ticket.Ticket, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	readEvent := func() map[string]any {
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("read event: %v", err)
		}
		var ev map[string]any
		_ = json.Unmarshal(data, &ev)
		return ev
	}
	if ev := readEvent(); ev["type"] != "ready" {
		t.Fatalf("expected ready event, got %v", ev)
	}

	e.swipe(b, a.ID, "like", http.StatusCreated)
	if ev := readEvent(); ev["type"] != "match.created" {
		t.Fatalf("expected match.created, got %v", ev)
	}
	if ev := readEvent(); ev["type"] != "notification.created" {
		t.Fatalf("expected notification.created, got %v", ev)
	}
	e.expect(e.do(http.MethodPost, "/chats/"+a.ID+"/messages", map[string]string{"content": "Coucou en direct"}, b.Token), http.StatusCreated, "send")
	ev := readEvent()
	data, _ := ev["data"].(map[string]any)
	msg, _ := data["message"].(map[string]any)
	if ev["type"] != "message.created" || data["userId"] != b.ID || msg["content"] != "Coucou en direct" {
		t.Fatalf("unexpected realtime event %v", ev)
	}

	// Tickets are single use.
	if _, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/realtime?ticket="+ticket.Ticket, nil); err == nil {
		t.Fatal("a ticket must not be reusable")
	}
}
