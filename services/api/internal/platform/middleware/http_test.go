package middleware

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMetricsDoNotGrowWithUnknownRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestMetrics())
	size := func() int {
		httpMetrics.mu.Lock()
		defer httpMetrics.mu.Unlock()
		return len(httpMetrics.data)
	}
	before := size()
	for i := 0; i < 50; i++ {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(fmt.Sprintf("M%d", i), fmt.Sprintf("/random/%d", i), nil))
	}
	if grown := size() - before; grown > 1 {
		t.Fatalf("unknown routes must share one metric entry, got %d", grown)
	}
}

func TestRequestIDRejectsUnsafeValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/", func(c *gin.Context) {})
	for sent, kept := range map[string]bool{
		"abc-123_x.y":            true,
		"has space":              false,
		strings.Repeat("a", 65):  false,
		`quote","event":"forged`: false,
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Request-ID", sent)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if got := w.Header().Get("X-Request-ID"); got == "" || (got == sent) != kept {
			t.Errorf("sent %q, got %q", sent, got)
		}
	}
}
