package twwidth

import "testing"

// Truncate documents that a string whose visual width is less than or equal to
// maxWidth is returned unchanged. The cases below pin the equality side of that
// boundary, where a string exactly fills the budget. Changing the comparison in
// Truncate from <= to < leaves the rest of the suite green while every one of
// these starts truncating instead.
func TestTruncateExactFit(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		width  int
		suffix string
		want   string
	}{
		{"ascii exact fit", "abcde", 5, "", "abcde"},
		{"ascii exact fit, suffix does not fit", "abcde", 5, "...", "abcde"},
		{"ascii exact fit, one char suffix does not fit", "abcde", 5, "~", "abcde"},
		{"ascii one over, suffix still does not fit", "abcde", 6, "...", "abcde"},
		{"ascii one under truncates", "abcde", 3, "", "abc"},
		{"ascii one under with suffix", "abcde", 3, "~", "ab~"},
		{"ascii exact fit, six chars", "abcdef", 6, "...", "abcdef"},
		{"ascii exact fit, spaced", "hello world", 11, "...", "hello world"},
		{"wide exact fit", "日本語", 6, "", "日本語"},
		{"wide exact fit, suffix does not fit", "日本語", 6, "...", "日本語"},
		{"wide one under with suffix", "日本語", 3, "~", "日~"},
		{"ansi exact fit", "\x1b[31mred\x1b[0m", 3, "", "\x1b[31mred\x1b[0m"},
		{"ansi exact fit, suffix does not fit", "\x1b[31mred\x1b[0m", 3, "...", "\x1b[31mred\x1b[0m"},
		{"single char exact fit", "a", 1, "...", "a"},
		{"empty input with suffix", "", 3, "...", "..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Truncate(tt.in, tt.width, tt.suffix); got != tt.want {
				t.Errorf("Truncate(%q, %d, %q) = %q, want %q", tt.in, tt.width, tt.suffix, got, tt.want)
			}
		})
	}
}
