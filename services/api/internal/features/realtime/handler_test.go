package realtime

import "testing"

func TestOriginHosts(t *testing.T) {
	got := originHosts([]string{"http://localhost:8081", "https://app.meetsme.example", "bare.example"})
	want := []string{"localhost:8081", "app.meetsme.example", "bare.example"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
