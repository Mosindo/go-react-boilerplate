package discovery

import "testing"

func TestParseExclude(t *testing.T) {
	ids, err := parseExclude(" 2B1F6A8E-1111-4222-8333-444455556666 ,2b1f6a8e-1111-4222-8333-444455556667")
	if err != nil || len(ids) != 2 || ids[0] != "2b1f6a8e-1111-4222-8333-444455556666" {
		t.Fatalf("unexpected %v %v", ids, err)
	}
	if _, err := parseExclude("not-a-uuid"); err == nil {
		t.Fatal("expected invalid id to be rejected")
	}
	if ids, err := parseExclude(""); err != nil || ids != nil {
		t.Fatal("expected empty exclude to be accepted")
	}
}
