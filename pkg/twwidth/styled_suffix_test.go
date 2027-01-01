package twwidth

import "testing"

func TestStyledSuffixReset(t *testing.T) {
	for _, tc := range []struct {
		input, suffix, want string
		width               int
	}{
		{"", "\x1b[31m.", "\x1b[31m.\x1b[0m", 1},
		{"a", "\x1b[31m.", "a\x1b[31m.\x1b[0m", 2},
		{"abcdef", "\x1b[31m.", "abc\x1b[31m.\x1b[0m", 4},
		{"abcdef", "\x1b[1;32m.\x1b[0m", "abc\x1b[1;32m.\x1b[0m", 4},
		{"a", "\x1b[31m.\x1b[m", "a\x1b[31m.\x1b[m", 2},
		{"abcdef", "\x1b[2K.", "abc\x1b[2K.", 4},
		{"a", "\x1b[2Cm", "a\x1b[2Cm", 2},
	} {
		got := Truncate(tc.input, 4, tc.suffix)
		if got != tc.want || Width(got) != tc.width {
			t.Errorf("Truncate(%q, 4, %q) = %q (width %d), want %q (width %d)",
				tc.input, tc.suffix, got, Width(got), tc.want, tc.width)
		}
	}
}
