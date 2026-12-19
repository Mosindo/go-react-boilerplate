package photos

import "testing"

func TestSameSet(t *testing.T) {
	if !sameSet([]string{"a", "b", "c"}, []string{"c", "a", "b"}) {
		t.Fatal("expected same set")
	}
	if sameSet([]string{"a", "b"}, []string{"a", "a"}) {
		t.Fatal("duplicates must not match")
	}
	if sameSet([]string{"a", "b"}, []string{"a", "b", "c"}) {
		t.Fatal("different sizes must not match")
	}
}
