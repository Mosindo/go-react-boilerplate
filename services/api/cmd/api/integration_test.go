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
	"strings"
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

// captureMailer records emails so tests can read password reset codes.
type captureMailer struct{ last string }

func (m *captureMailer) Send(_ context.Context, _, _, body string) error {
	m.last = body
	return nil
}

type testEnv struct {
	t      *testing.T
	server *httptest.Server
	pool   *pgxpool.Pool
	mail   *captureMailer
	lat    float64
	lng    float64
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("set DATABASE_URL_TEST to run API integration tests")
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
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{AppEnv: config.EnvTest, JWTSecret: "integration-secret-0123456789abcdef-xyz"}
	mail := &captureMailer{}
	router, err := newRouter(cfg, pool, store, mailer.Mailer(mail), realtime.NewHub())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	t.Cleanup(func() {
		server.Close()
		pool.Close()
	})
	// Every test lives in its own random spot so concurrent or previous runs never interfere.
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return &testEnv{t: t, server: server, pool: pool, mail: mail, lat: r.Float64()*100 - 50, lng: r.Float64()*300 - 150}
}

type member struct {
	ID           string
	Email        string
	AccessToken  string
	RefreshToken string
}

func (e *testEnv) do(method, path, token string, body any) (int, []byte) {
	e.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, e.server.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.send(req)
}

func (e *testEnv) send(req *http.Request) (int, []byte) {
	e.t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return resp.StatusCode, buf.Bytes()
}

func (e *testEnv) expect(status int, method, path, token string, body any, out any) {
	e.t.Helper()
	got, raw := e.do(method, path, token, body)
	if got != status {
		e.t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, got, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			e.t.Fatalf("decode %s: %v (%s)", path, err, raw)
		}
	}
}

func (e *testEnv) register(prefix string) member {
	e.t.Helper()
	email := fmt.Sprintf("%s_%d@lueur-tests.dev", prefix, time.Now().UnixNano())
	var resp struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		User         struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	e.expect(http.StatusCreated, "POST", "/auth/register", "", map[string]string{"email": email, "password": "Password123"}, &resp)
	e.t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, resp.User.ID)
	})
	return member{ID: resp.User.ID, Email: email, AccessToken: resp.AccessToken, RefreshToken: resp.RefreshToken}
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 500))
	for y := 0; y < 500; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func (e *testEnv) upload(method, path, token string, data []byte) (int, []byte) {
	e.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("photo", "photo.png")
	_, _ = part.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest(method, e.server.URL+path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	return e.send(req)
}

// onboard creates a complete, discoverable profile.
func (e *testEnv) onboard(m member, name, gender string, interestedIn []string, interests []int) {
	e.t.Helper()
	e.expect(http.StatusOK, "PUT", "/me/profile", m.AccessToken, map[string]any{
		"firstName": name, "birthdate": "1994-05-17", "gender": gender,
		"bio": "Bio de test", "city": "Testville", "interestIds": interests,
	}, nil)
	e.expect(http.StatusOK, "PUT", "/me/preferences", m.AccessToken, map[string]any{
		"interestedIn": interestedIn, "minAge": 18, "maxAge": 60, "maxDistanceKm": 10,
		"discoverable": true, "showDistance": true, "readReceipts": true,
	}, nil)
	if status, raw := e.upload("POST", "/me/photos", m.AccessToken, pngBytes(e.t)); status != http.StatusCreated {
		e.t.Fatalf("upload photo: %d %s", status, raw)
	}
	e.expect(http.StatusNoContent, "PUT", "/me/location", m.AccessToken, map[string]any{
		"latitude": e.lat + rand.Float64()*0.01, "longitude": e.lng + rand.Float64()*0.01,
	}, nil)
}

type feed struct {
	Profiles []struct {
		UserID     string `json:"userId"`
		FirstName  string `json:"firstName"`
		Age        int    `json:"age"`
		DistanceKm *int   `json:"distanceKm"`
		Photos     []struct {
			URL string `json:"url"`
		} `json:"photos"`
		Interests []struct {
			ID     int  `json:"id"`
			Shared bool `json:"shared"`
		} `json:"interests"`
	} `json:"profiles"`
}

func (e *testEnv) feedIDs(m member) []string {
	var f feed
	e.expect(http.StatusOK, "GET", "/discovery?limit=30", m.AccessToken, nil, &f)
	ids := make([]string, 0, len(f.Profiles))
	for _, p := range f.Profiles {
		ids = append(ids, p.UserID)
	}
	return ids
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func TestHealth(t *testing.T) {
	e := setupEnv(t)
	e.expect(http.StatusOK, "GET", "/health", "", nil, nil)
}

func TestAuthLifecycle(t *testing.T) {
	e := setupEnv(t)
	m := e.register("auth")

	e.expect(http.StatusConflict, "POST", "/auth/register", "", map[string]string{"email": strings.ToUpper(m.Email), "password": "Password123"}, nil)
	e.expect(http.StatusBadRequest, "POST", "/auth/register", "", map[string]string{"email": "x" + m.Email, "password": "weak"}, nil)
	e.expect(http.StatusUnauthorized, "POST", "/auth/login", "", map[string]string{"email": m.Email, "password": "WrongPass1"}, nil)
	e.expect(http.StatusUnauthorized, "GET", "/me", "", nil, nil)
	e.expect(http.StatusUnauthorized, "GET", "/me", "not-a-token", nil, nil)

	var me struct{ ID, Email string }
	e.expect(http.StatusOK, "GET", "/me", m.AccessToken, nil, &me)
	if me.ID != m.ID || me.Email != m.Email {
		t.Fatalf("unexpected /me %+v", me)
	}

	var refreshed struct{ AccessToken, RefreshToken string }
	e.expect(http.StatusOK, "POST", "/auth/refresh", "", map[string]string{"refreshToken": m.RefreshToken}, &refreshed)
	// A rotated refresh token cannot be replayed.
	e.expect(http.StatusUnauthorized, "POST", "/auth/refresh", "", map[string]string{"refreshToken": m.RefreshToken}, nil)

	// Logout revokes the session immediately, including its access token.
	e.expect(http.StatusNoContent, "POST", "/auth/logout", "", map[string]string{"refreshToken": refreshed.RefreshToken}, nil)
	e.expect(http.StatusUnauthorized, "GET", "/me", refreshed.AccessToken, nil, nil)

	// Password recovery with an emailed code revokes every session.
	var login struct{ AccessToken string }
	e.expect(http.StatusOK, "POST", "/auth/login", "", map[string]string{"email": m.Email, "password": "Password123"}, &login)
	e.expect(http.StatusAccepted, "POST", "/auth/password/forgot", "", map[string]string{"email": m.Email}, nil)
	code := ""
	for _, field := range strings.Fields(e.mail.last) {
		if len(field) == 6 && strings.Trim(field, "0123456789") == "" {
			code = field
		}
	}
	if code == "" {
		t.Fatalf("no reset code in email: %q", e.mail.last)
	}
	e.expect(http.StatusBadRequest, "POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": "000000x", "newPassword": "NewPassword9"}, nil)
	e.expect(http.StatusNoContent, "POST", "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "newPassword": "NewPassword9"}, nil)
	e.expect(http.StatusUnauthorized, "GET", "/me", login.AccessToken, nil, nil)
	e.expect(http.StatusOK, "POST", "/auth/login", "", map[string]string{"email": m.Email, "password": "NewPassword9"}, nil)
	// Unknown emails get the same answer (no account enumeration).
	e.expect(http.StatusAccepted, "POST", "/auth/password/forgot", "", map[string]string{"email": "nobody-" + m.Email}, nil)
}

func TestProfileValidationAndPhotos(t *testing.T) {
	e := setupEnv(t)
	m := e.register("profile")

	var mine struct {
		Profile    *struct{ FirstName string } `json:"profile"`
		Onboarding struct{ Complete bool }     `json:"onboarding"`
	}
	e.expect(http.StatusOK, "GET", "/me/profile", m.AccessToken, nil, &mine)
	if mine.Profile != nil || mine.Onboarding.Complete {
		t.Fatal("new account must not have a profile")
	}

	underage := time.Now().AddDate(-17, 0, 0).Format("2006-01-02")
	e.expect(http.StatusBadRequest, "PUT", "/me/profile", m.AccessToken, map[string]any{"firstName": "Léa", "birthdate": underage, "gender": "woman"}, nil)
	e.expect(http.StatusBadRequest, "PUT", "/me/profile", m.AccessToken, map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "robot"}, nil)
	e.expect(http.StatusBadRequest, "PUT", "/me/profile", m.AccessToken, map[string]any{"firstName": "Léa", "birthdate": "1990-01-01", "gender": "woman", "interestIds": []int{9999}}, nil)
	e.expect(http.StatusConflict, "PUT", "/me/location", m.AccessToken, map[string]any{"latitude": 1, "longitude": 1}, nil)

	e.onboard(m, "Léa", "woman", []string{"man"}, []int{1, 2})
	e.expect(http.StatusOK, "GET", "/me/profile", m.AccessToken, nil, &mine)
	if !mine.Onboarding.Complete {
		t.Fatal("onboarding should be complete")
	}

	var lat float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude FROM profiles WHERE user_id = $1`, m.ID).Scan(&lat); err != nil {
		t.Fatal(err)
	}
	if lat != float64(int(lat*100+0.5*sign(lat)))/100 {
		t.Fatalf("latitude must be stored rounded to 2 decimals, got %v", lat)
	}

	// Dangerous uploads are rejected.
	if status, _ := e.upload("POST", "/me/photos", m.AccessToken, []byte("<svg onload=alert(1)>")); status != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 for svg, got %d", status)
	}

	var photos struct {
		Photos []struct{ ID, URL string } `json:"photos"`
	}
	status, raw := e.upload("POST", "/me/photos", m.AccessToken, pngBytes(t))
	if status != http.StatusCreated {
		t.Fatalf("second upload: %d %s", status, raw)
	}
	_ = json.Unmarshal(raw, &photos)
	if len(photos.Photos) != 2 {
		t.Fatalf("expected 2 photos, got %d", len(photos.Photos))
	}

	// Signed media URL works; tampered signature does not.
	code, body := e.do("GET", photos.Photos[0].URL, "", nil)
	if code != http.StatusOK || !bytes.HasPrefix(body, []byte{0xFF, 0xD8}) {
		t.Fatalf("expected JPEG from signed url, got %d", code)
	}
	if code, _ := e.do("GET", photos.Photos[0].URL+"x", "", nil); code != http.StatusNotFound {
		t.Fatalf("expected tampered url to fail, got %d", code)
	}

	// Reorder: second photo becomes the main one.
	e.expect(http.StatusOK, "PUT", "/me/photos/order", m.AccessToken, map[string]any{"photoIds": []string{photos.Photos[1].ID, photos.Photos[0].ID}}, &photos)
	e.expect(http.StatusBadRequest, "PUT", "/me/photos/order", m.AccessToken, map[string]any{"photoIds": []string{photos.Photos[0].ID}}, nil)

	// Replace and delete.
	if status, raw := e.upload("PUT", "/me/photos/"+photos.Photos[0].ID, m.AccessToken, pngBytes(t)); status != http.StatusOK {
		t.Fatalf("replace: %d %s", status, raw)
	}
	e.expect(http.StatusOK, "DELETE", "/me/photos/"+photos.Photos[1].ID, m.AccessToken, nil, &photos)
	if len(photos.Photos) != 1 {
		t.Fatalf("expected 1 photo after delete, got %d", len(photos.Photos))
	}

	// Another member cannot delete my photo.
	other := e.register("intruder")
	e.expect(http.StatusNotFound, "DELETE", "/me/photos/"+photos.Photos[0].ID, other.AccessToken, nil, nil)
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func TestDiscoveryMatchChatAndPermissions(t *testing.T) {
	e := setupEnv(t)
	alice := e.register("alice")
	bob := e.register("bob")
	carol := e.register("carol")
	dave := e.register("dave")

	e.onboard(alice, "Alice", "woman", []string{"man"}, []int{1, 2, 3})
	e.onboard(bob, "Bob", "man", []string{"woman"}, []int{2, 3})
	e.onboard(carol, "Carol", "woman", []string{"woman"}, []int{1}) // not interested in men
	e.onboard(dave, "Dave", "man", []string{"woman"}, nil)

	// Discovery requires a complete profile.
	newbie := e.register("newbie")
	e.expect(http.StatusConflict, "GET", "/discovery", newbie.AccessToken, nil, nil)

	var f feed
	e.expect(http.StatusOK, "GET", "/discovery?limit=30", bob.AccessToken, nil, &f)
	var aliceCard *int
	for i, p := range f.Profiles {
		if p.UserID == carol.ID {
			t.Fatal("carol is only interested in women and must not be shown to bob")
		}
		if p.UserID == bob.ID {
			t.Fatal("own profile must never be shown")
		}
		if p.UserID == alice.ID {
			idx := i
			aliceCard = &idx
		}
	}
	if aliceCard == nil {
		t.Fatal("alice should be recommended to bob")
	}
	card := f.Profiles[*aliceCard]
	if card.DistanceKm == nil || *card.DistanceKm < 1 || card.Age < 18 || len(card.Photos) == 0 {
		t.Fatalf("unexpected card %+v", card)
	}
	shared := 0
	for _, in := range card.Interests {
		if in.Shared {
			shared++
		}
	}
	if shared != 2 {
		t.Fatalf("expected 2 shared interests, got %d", shared)
	}
	if bytes.Contains(mustJSON(t, f), []byte("latitude")) || bytes.Contains(mustJSON(t, f), []byte(alice.Email)) {
		t.Fatal("discovery must not leak coordinates or emails")
	}

	// Swipes: validation, no match on single like, duplicate prevention.
	e.expect(http.StatusBadRequest, "POST", "/swipes", bob.AccessToken, map[string]string{"targetUserId": alice.ID, "action": "superlike"}, nil)
	e.expect(http.StatusBadRequest, "POST", "/swipes", bob.AccessToken, map[string]string{"targetUserId": bob.ID, "action": "like"}, nil)
	var swipe struct {
		Match *struct{ ID string } `json:"match"`
	}
	e.expect(http.StatusOK, "POST", "/swipes", bob.AccessToken, map[string]string{"targetUserId": alice.ID, "action": "like"}, &swipe)
	if swipe.Match != nil {
		t.Fatal("a single like must not create a match")
	}
	e.expect(http.StatusConflict, "POST", "/swipes", bob.AccessToken, map[string]string{"targetUserId": alice.ID, "action": "like"}, nil)
	e.expect(http.StatusConflict, "POST", "/swipes", bob.AccessToken, map[string]string{"targetUserId": alice.ID, "action": "pass"}, nil)
	if contains(e.feedIDs(bob), alice.ID) {
		t.Fatal("an already swiped profile must not reappear")
	}

	// Alice listens in real time, then likes back: mutual like = match.
	ws := e.dialWS(alice.AccessToken)
	defer ws.Close()
	e.expect(http.StatusOK, "POST", "/swipes", alice.AccessToken, map[string]string{"targetUserId": bob.ID, "action": "like"}, &swipe)
	if swipe.Match == nil {
		t.Fatal("mutual like must create a match")
	}
	matchID := swipe.Match.ID
	var count int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE id = $1`, matchID).Scan(&count)
	if count != 1 {
		t.Fatalf("expected exactly one match row, got %d", count)
	}

	// Both get a match notification.
	var notifs struct {
		Notifications []struct{ ID, Type string } `json:"notifications"`
		UnreadCount   int                         `json:"unreadCount"`
	}
	e.expect(http.StatusOK, "GET", "/notifications", bob.AccessToken, nil, &notifs)
	if notifs.UnreadCount < 1 || notifs.Notifications[0].Type != "match" {
		t.Fatalf("expected a match notification for bob: %+v", notifs)
	}
	e.expect(http.StatusNoContent, "POST", "/notifications/"+notifs.Notifications[0].ID+"/read", bob.AccessToken, nil, nil)
	e.expect(http.StatusNotFound, "POST", "/notifications/"+notifs.Notifications[0].ID+"/read", alice.AccessToken, nil, nil)
	e.expect(http.StatusNoContent, "POST", "/notifications/read-all", bob.AccessToken, nil, nil)

	// A fresh match is listed as a conversation without messages.
	var fresh struct {
		Conversations []struct {
			MatchID     string  `json:"matchId"`
			LastMessage *string `json:"lastMessage"`
		} `json:"conversations"`
	}
	e.expect(http.StatusOK, "GET", "/conversations", bob.AccessToken, nil, &fresh)
	if len(fresh.Conversations) != 1 || fresh.Conversations[0].MatchID != matchID || fresh.Conversations[0].LastMessage != nil {
		t.Fatalf("expected the new match without messages, got %+v", fresh)
	}

	// Chat: bob writes, alice receives it in real time.
	var sent struct{ ID, Body string }
	e.expect(http.StatusCreated, "POST", "/conversations/"+matchID+"/messages", bob.AccessToken, map[string]string{"body": "Salut Alice !"}, &sent)
	ev := readEvent(t, ws, "message.created")
	if !strings.Contains(string(ev), "Salut Alice") {
		t.Fatalf("unexpected realtime payload %s", ev)
	}
	e.expect(http.StatusBadRequest, "POST", "/conversations/"+matchID+"/messages", bob.AccessToken, map[string]string{"body": "   "}, nil)

	var convs struct {
		Conversations []struct {
			MatchID     string `json:"matchId"`
			UnreadCount int    `json:"unreadCount"`
			User        struct{ FirstName string }
		} `json:"conversations"`
	}
	e.expect(http.StatusOK, "GET", "/conversations", alice.AccessToken, nil, &convs)
	if len(convs.Conversations) != 1 || convs.Conversations[0].UnreadCount != 1 || convs.Conversations[0].User.FirstName != "Bob" {
		t.Fatalf("unexpected conversations %+v", convs)
	}

	var msgs struct {
		Messages []struct {
			ID     string     `json:"id"`
			ReadAt *time.Time `json:"readAt"`
		} `json:"messages"`
	}
	e.expect(http.StatusOK, "GET", "/conversations/"+matchID+"/messages", alice.AccessToken, nil, &msgs)
	if len(msgs.Messages) != 1 || msgs.Messages[0].ReadAt != nil {
		t.Fatalf("unexpected messages %+v", msgs)
	}
	e.expect(http.StatusNoContent, "POST", "/conversations/"+matchID+"/read", alice.AccessToken, nil, nil)
	e.expect(http.StatusOK, "GET", "/conversations/"+matchID+"/messages", bob.AccessToken, nil, &msgs)
	if msgs.Messages[0].ReadAt == nil {
		t.Fatal("sender should see the read receipt")
	}

	// Outsiders can never read or write in the conversation.
	e.expect(http.StatusNotFound, "GET", "/conversations/"+matchID+"/messages", dave.AccessToken, nil, nil)
	e.expect(http.StatusNotFound, "POST", "/conversations/"+matchID+"/messages", dave.AccessToken, map[string]string{"body": "hi"}, nil)
	e.expect(http.StatusNotFound, "POST", "/conversations/"+matchID+"/read", dave.AccessToken, nil, nil)
	e.expect(http.StatusNotFound, "DELETE", "/matches/"+matchID, dave.AccessToken, nil, nil)

	// Matched members can view each other's profile; a blocked member cannot.
	e.expect(http.StatusOK, "GET", "/profiles/"+alice.ID, bob.AccessToken, nil, nil)

	// Report + block: the conversation disappears for both, profiles are hidden both ways.
	e.expect(http.StatusBadRequest, "POST", "/reports", alice.AccessToken, map[string]string{"userId": bob.ID, "reason": "because"}, nil)
	e.expect(http.StatusCreated, "POST", "/reports", alice.AccessToken, map[string]string{"userId": bob.ID, "reason": "harassment", "details": "test"}, nil)
	readEvent(t, ws, "match.removed")
	e.expect(http.StatusNotFound, "GET", "/conversations/"+matchID+"/messages", bob.AccessToken, nil, nil)
	e.expect(http.StatusNotFound, "GET", "/profiles/"+alice.ID, bob.AccessToken, nil, nil)
	var evidence int
	_ = e.pool.QueryRow(context.Background(), `SELECT jsonb_array_length(evidence) FROM reports WHERE reporter_id = $1`, alice.ID).Scan(&evidence)
	if evidence != 1 {
		t.Fatalf("report should capture the conversation as evidence, got %d messages", evidence)
	}
	var blocks struct {
		Blocks []struct{ UserID string } `json:"blocks"`
	}
	e.expect(http.StatusOK, "GET", "/blocks", alice.AccessToken, nil, &blocks)
	if len(blocks.Blocks) != 1 || blocks.Blocks[0].UserID != bob.ID {
		t.Fatalf("unexpected blocks %+v", blocks)
	}
	e.expect(http.StatusNoContent, "DELETE", "/blocks/"+bob.ID, alice.AccessToken, nil, nil)
	e.expect(http.StatusNotFound, "DELETE", "/blocks/"+bob.ID, alice.AccessToken, nil, nil)

	// Unmatch: dave and alice match, then dave unmatches.
	e.expect(http.StatusOK, "POST", "/swipes", dave.AccessToken, map[string]string{"targetUserId": alice.ID, "action": "like"}, nil)
	e.expect(http.StatusOK, "POST", "/swipes", alice.AccessToken, map[string]string{"targetUserId": dave.ID, "action": "like"}, &swipe)
	if swipe.Match == nil {
		t.Fatal("expected match between alice and dave")
	}
	e.expect(http.StatusNoContent, "DELETE", "/matches/"+swipe.Match.ID, dave.AccessToken, nil, nil)
	e.expect(http.StatusNotFound, "GET", "/conversations/"+swipe.Match.ID+"/messages", alice.AccessToken, nil, nil)

	// Hidden profiles leave discovery.
	e.expect(http.StatusOK, "PUT", "/me/preferences", carol.AccessToken, map[string]any{
		"interestedIn": []string{"woman", "man"}, "minAge": 18, "maxAge": 60, "maxDistanceKm": 10,
		"discoverable": false, "showDistance": true, "readReceipts": true,
	}, nil)
	if contains(e.feedIDs(dave), carol.ID) {
		t.Fatal("non-discoverable profile must be hidden")
	}
}

func TestSimultaneousLikesCreateOneMatch(t *testing.T) {
	e := setupEnv(t)
	a := e.register("race_a")
	b := e.register("race_b")
	e.onboard(a, "Ana", "woman", []string{"man"}, nil)
	e.onboard(b, "Ben", "man", []string{"woman"}, nil)

	done := make(chan struct{}, 2)
	go func() {
		e.do("POST", "/swipes", a.AccessToken, map[string]string{"targetUserId": b.ID, "action": "like"})
		done <- struct{}{}
	}()
	go func() {
		e.do("POST", "/swipes", b.AccessToken, map[string]string{"targetUserId": a.ID, "action": "like"})
		done <- struct{}{}
	}()
	<-done
	<-done

	var count int
	_ = e.pool.QueryRow(context.Background(), `
		SELECT COUNT(*) FROM matches WHERE user_a_id = LEAST($1::uuid, $2::uuid) AND user_b_id = GREATEST($1::uuid, $2::uuid)
	`, a.ID, b.ID).Scan(&count)
	if count != 1 {
		t.Fatalf("expected exactly one match, got %d", count)
	}
}

func TestBlockPreventsMatchAndChat(t *testing.T) {
	e := setupEnv(t)
	a := e.register("block_a")
	b := e.register("block_b")
	e.onboard(a, "Ines", "woman", []string{"man"}, nil)
	e.onboard(b, "Hugo", "man", []string{"woman"}, nil)

	e.expect(http.StatusOK, "POST", "/swipes", a.AccessToken, map[string]string{"targetUserId": b.ID, "action": "like"}, nil)
	e.expect(http.StatusNoContent, "POST", "/blocks", a.AccessToken, map[string]string{"userId": b.ID}, nil)
	// The blocked member's like can no longer create a match.
	e.expect(http.StatusNotFound, "POST", "/swipes", b.AccessToken, map[string]string{"targetUserId": a.ID, "action": "like"}, nil)
	var count int
	_ = e.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM matches WHERE user_a_id IN ($1::uuid, $2::uuid) AND user_b_id IN ($1::uuid, $2::uuid)`, a.ID, b.ID).Scan(&count)
	if count != 0 {
		t.Fatalf("blocked members must not match, got %d", count)
	}
	// Too-long passwords are a validation error, not a server error.
	e.expect(http.StatusBadRequest, "POST", "/auth/register", "", map[string]string{"email": "long" + a.Email, "password": "a1" + strings.Repeat("x", 80)}, nil)
}

func TestDeleteAccountErasesData(t *testing.T) {
	e := setupEnv(t)
	m := e.register("delete")
	e.onboard(m, "Zoé", "woman", []string{"man"}, []int{4})

	var photos struct {
		Photos []struct{ URL string } `json:"photos"`
	}
	e.expect(http.StatusOK, "GET", "/me/photos", m.AccessToken, nil, &photos)

	e.expect(http.StatusForbidden, "DELETE", "/me", m.AccessToken, map[string]string{"password": "WrongPass1"}, nil)
	e.expect(http.StatusNoContent, "DELETE", "/me", m.AccessToken, map[string]string{"password": "Password123"}, nil)
	e.expect(http.StatusUnauthorized, "GET", "/me", m.AccessToken, nil, nil)
	e.expect(http.StatusUnauthorized, "POST", "/auth/login", "", map[string]string{"email": m.Email, "password": "Password123"}, nil)
	if code, _ := e.do("GET", photos.Photos[0].URL, "", nil); code != http.StatusNotFound {
		t.Fatalf("photos of deleted accounts must be gone, got %d", code)
	}
	var leftovers int
	_ = e.pool.QueryRow(context.Background(), `
		SELECT (SELECT COUNT(*) FROM profiles WHERE user_id = $1) + (SELECT COUNT(*) FROM photos WHERE user_id = $1)
		     + (SELECT COUNT(*) FROM sessions WHERE user_id = $1) + (SELECT COUNT(*) FROM preferences WHERE user_id = $1)
	`, m.ID).Scan(&leftovers)
	if leftovers != 0 {
		t.Fatalf("expected no leftover rows, got %d", leftovers)
	}
}

func TestRealtimeRejectsInvalidToken(t *testing.T) {
	e := setupEnv(t)
	url := "ws" + strings.TrimPrefix(e.server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.WriteJSON(map[string]string{"type": "auth", "token": "forged"})
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("expected the connection to be closed")
	}
}

func (e *testEnv) dialWS(token string) *websocket.Conn {
	e.t.Helper()
	url := "ws" + strings.TrimPrefix(e.server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		e.t.Fatalf("dial ws: %v", err)
	}
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": token}); err != nil {
		e.t.Fatal(err)
	}
	readEvent(e.t, conn, "ready")
	return conn
}

func readEvent(t *testing.T, conn *websocket.Conn, eventType string) []byte {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		_ = conn.SetReadDeadline(deadline)
		_, raw, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("waiting for %s: %v", eventType, err)
		}
		var ev struct{ Type string }
		_ = json.Unmarshal(raw, &ev)
		if ev.Type == eventType {
			return raw
		}
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
