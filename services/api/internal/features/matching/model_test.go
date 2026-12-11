package matching

import "testing"

func TestOrderedPairIsCanonical(t *testing.T) {
	a, b := OrderedPair("b", "a")
	c, d := OrderedPair("a", "b")
	if a != c || b != d || a != "a" {
		t.Fatalf("pair must be order independent: (%s,%s) vs (%s,%s)", a, b, c, d)
	}
}

func TestMatchOtherUser(t *testing.T) {
	m := Match{UserAID: "a", UserBID: "b"}
	if m.OtherUser("a") != "b" || m.OtherUser("b") != "a" {
		t.Fatal("unexpected counterpart")
	}
}
