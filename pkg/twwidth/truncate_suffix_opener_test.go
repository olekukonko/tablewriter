package twwidth

import "testing"

func TestTruncateDanglingSuffix(t *testing.T) {
	for _, input := range []string{"", "a", "abcdef"} {
		want := Truncate(input, 4, ".")
		if got := Truncate(input, 4, ".\x1b"); got != want {
			t.Errorf("Truncate(%q) = %q, want %q", input, got, want)
		}
	}
	if got := Truncate("a", 4, "\x1b", "[31m.\x1b[0m"); got != "a\x1b[31m.\x1b[0m" {
		t.Errorf("complete suffix changed to %q", got)
	}
}
