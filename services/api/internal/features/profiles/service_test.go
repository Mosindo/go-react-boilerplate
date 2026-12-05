package profiles

import "testing"

func TestCleanLine(t *testing.T) {
	got, err := cleanLine("  Marie   Claire ", 40)
	if err != nil || got != "Marie Claire" {
		t.Fatalf("unexpected %q %v", got, err)
	}
	if _, err := cleanLine("bad\x00value", 40); err == nil {
		t.Fatal("expected control characters to be rejected")
	}
}

func TestCleanMultilineCollapsesBlankLines(t *testing.T) {
	got, err := cleanMultiline("Hello\r\n\r\n\r\n\r\nWorld", 500)
	if err != nil || got != "Hello\n\nWorld" {
		t.Fatalf("unexpected %q %v", got, err)
	}
}

func TestValidName(t *testing.T) {
	for _, n := range []string{"Zoé", "Jean-Luc", "N'Golo", "Anne Sophie"} {
		if !validName(n) {
			t.Fatalf("expected %q to be valid", n)
		}
	}
	for _, n := range []string{"R2D2", "<script>", "a@b"} {
		if validName(n) {
			t.Fatalf("expected %q to be invalid", n)
		}
	}
}
