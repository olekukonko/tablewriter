package twwidth

import "testing"

func TestStyledSuffixReset(t *testing.T) {
	const suffix = "\x1b[31m."
	for _, input := range []string{"", "a", "abcdef"} {
		want := Truncate(input, 4, suffix+"\x1b[0m")
		if got := Truncate(input, 4, suffix); got != want {
			t.Errorf("Truncate(%q) = %q, want %q", input, got, want)
		}
	}
}
