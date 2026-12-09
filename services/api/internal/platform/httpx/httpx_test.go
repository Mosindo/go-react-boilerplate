package httpx

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIsUUID(t *testing.T) {
	valid := []string{"123e4567-e89b-12d3-a456-426614174000", "123E4567-E89B-12D3-A456-426614174000"}
	invalid := []string{"", "123e4567e89b12d3a456426614174000", "123e4567-e89b-12d3-a456-42661417400z", "../../etc/passwd"}
	for _, v := range valid {
		if !IsUUID(v) {
			t.Errorf("expected %q to be valid", v)
		}
	}
	for _, v := range invalid {
		if IsUUID(v) {
			t.Errorf("expected %q to be invalid", v)
		}
	}
}

func TestLimitClamps(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := map[string]int{"": 20, "abc": 20, "-3": 20, "0": 20, "5": 5, "500": 50}
	for raw, want := range cases {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/?limit="+raw, nil)
		if got := Limit(c, 20, 50); got != want {
			t.Errorf("limit %q: got %d want %d", raw, got, want)
		}
	}
}

func TestCursorRoundTrip(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC)
	encoded := EncodeCursor(ts, "123e4567-e89b-12d3-a456-426614174000")

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("GET", "/", nil)
	q := req.URL.Query()
	q.Set("before", encoded)
	req.URL.RawQuery = q.Encode()
	c.Request = req

	cursor, ok := ParseCursor(c, "before")
	if !ok || cursor == nil {
		t.Fatalf("expected cursor to parse")
	}
	if !cursor.CreatedAt.Equal(ts) || cursor.ID != "123e4567-e89b-12d3-a456-426614174000" {
		t.Fatalf("unexpected cursor %+v", cursor)
	}

	rec := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(rec)
	c2.Request = httptest.NewRequest("GET", "/?before=garbage", nil)
	if _, ok := ParseCursor(c2, "before"); ok || rec.Code != 400 {
		t.Fatalf("expected malformed cursor to be rejected, got ok=%v code=%d", ok, rec.Code)
	}
}
