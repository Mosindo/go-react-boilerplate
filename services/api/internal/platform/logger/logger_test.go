package logger

import (
	"strings"
	"testing"
)

func TestSanitizeLogValueRedactsSecrets(t *testing.T) {
	in := `refresh_token=abc password: hunter2 Authorization Bearer eyJhbGciOiJIUzI1NiJ9.eyJ1aWQiOiJ4In0.sig` + "\nnext"
	out := sanitizeLogValue(in)
	for _, leaked := range []string{"hunter2", "eyJhbGciOiJIUzI1NiJ9", "\n"} {
		if strings.Contains(out, leaked) {
			t.Fatalf("%q leaked in %q", leaked, out)
		}
	}
}
