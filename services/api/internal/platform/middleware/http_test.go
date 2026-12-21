package middleware

import (
	"fmt"
	"net/http/httptest"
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
