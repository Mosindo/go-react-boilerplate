package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBodyLimitIsChosenByRouteNotByContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(BodyLimit(1024, map[string]int64{"POST /upload": 4096}))
	read := func(c *gin.Context) {
		n, err := io.Copy(io.Discard, c.Request.Body)
		if err != nil {
			c.String(http.StatusRequestEntityTooLarge, "%d", n)
			return
		}
		c.String(http.StatusOK, "%d", n)
	}
	r.POST("/json", read)
	r.POST("/upload", read)

	cases := []struct {
		path, contentType string
		size              int
		want              int
	}{
		{"/json", "application/json", 512, http.StatusOK},
		{"/json", "application/json", 2048, http.StatusRequestEntityTooLarge},
		{"/json", "multipart/form-data; boundary=x", 2048, http.StatusRequestEntityTooLarge},
		{"/upload", "multipart/form-data; boundary=x", 2048, http.StatusOK},
		{"/upload", "multipart/form-data; boundary=x", 8192, http.StatusRequestEntityTooLarge},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(strings.Repeat("a", tc.size)))
		req.Header.Set("Content-Type", tc.contentType)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s (%d bytes): got %d, want %d", tc.path, tc.contentType, tc.size, rec.Code, tc.want)
		}
	}
}
