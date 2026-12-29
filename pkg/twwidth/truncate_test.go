package twwidth

import (
	"testing"
)

func TestTruncateClosesHyperlink(t *testing.T) {
	tests := []struct {
		name  string
		input string
		width int
		want  string
	}{
		{
			name:  "ST terminator",
			input: "\x1b]8;;https://example.com\x1b\\example.com\x1b]8;;\x1b\\",
			width: 4,
			want:  "\x1b]8;;https://example.com\x1b\\exam\x1b]8;;\x1b\\\x1b[0m",
		},
		{
			name:  "BEL terminator",
			input: "\x1b]8;;https://example.com\x07example.com\x1b]8;;\x07",
			width: 4,
			want:  "\x1b]8;;https://example.com\x07exam\x1b]8;;\x07\x1b[0m",
		},
		{
			name:  "link closed before the cut",
			input: "\x1b]8;;https://example.com\x1b\\ex\x1b]8;;\x1b\\ample",
			width: 4,
			want:  "\x1b]8;;https://example.com\x1b\\ex\x1b]8;;\x1b\\am\x1b[0m",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.input, tt.width)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTruncateClosesLastOfConsecutiveHyperlinks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		width int
		want  string
	}{
		{
			name:  "same terminator",
			input: "\x1b]8;id=a;https://a.example\x1b\\ab\x1b]8;;\x1b\\\x1b]8;id=b;https://b.example\x1b\\cdef\x1b]8;;\x1b\\",
			width: 3,
			want:  "\x1b]8;id=a;https://a.example\x1b\\ab\x1b]8;;\x1b\\\x1b]8;id=b;https://b.example\x1b\\c\x1b]8;;\x1b\\\x1b[0m",
		},
		{
			// The first link uses BEL and the second ST, so the appended close
			// must take its terminator from the second (still open) link.
			name:  "mixed terminators",
			input: "\x1b]8;;https://a.example\x07ab\x1b]8;;\x07\x1b]8;;https://b.example\x1b\\cdef\x1b]8;;\x1b\\",
			width: 3,
			want:  "\x1b]8;;https://a.example\x07ab\x1b]8;;\x07\x1b]8;;https://b.example\x1b\\c\x1b]8;;\x1b\\\x1b[0m",
		},
		{
			name:  "mixed terminators reversed",
			input: "\x1b]8;;https://a.example\x1b\\ab\x1b]8;;\x1b\\\x1b]8;;https://b.example\x07cdef\x1b]8;;\x07",
			width: 3,
			want:  "\x1b]8;;https://a.example\x1b\\ab\x1b]8;;\x1b\\\x1b]8;;https://b.example\x07c\x1b]8;;\x07\x1b[0m",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.input, tt.width)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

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

func TestTruncateGraphemeClusters(t *testing.T) {
	for _, cluster := range []string{"👨‍👩‍👧‍👦", "🇬🇧", "❤️", "1️⃣"} {
		t.Run(cluster, func(t *testing.T) {
			if got := Truncate(cluster+"abc", Width(cluster)); got != cluster {
				t.Fatalf("got %q, want %q", got, cluster)
			}
			if got := Truncate(cluster+"abc", Width(cluster)+1, "."); got != cluster+"." {
				t.Fatalf("with suffix: got %q, want %q", got, cluster+".")
			}
			want := "\x1b[31m" + cluster + "\x1b[0m"
			if got := Truncate("\x1b[31m"+cluster+"abc", Width(cluster)); got != want {
				t.Fatalf("with ANSI: got %q, want %q", got, want)
			}
		})
	}
}

func TestTruncateHyperlinkSuffix(t *testing.T) {
	mu.Lock()
	original := globalOptions
	mu.Unlock()
	t.Cleanup(func() { SetOptions(original) })

	const open = "\x1b]8;id=1;https://example.com\x1b\\"
	const closeLink = "\x1b]8;;\x1b\\"
	const input = open + "example.com" + closeLink

	// The ellipsis takes one column in narrow mode and two in East Asian
	// mode. In both cases it must follow the link terminator and reset.
	for _, tt := range []struct {
		eastAsian bool
		prefix    string
	}{
		{false, "exam"},
		{true, "exa"},
	} {
		SetEastAsian(tt.eastAsian)
		want := open + tt.prefix + closeLink + "\x1b[0m…"
		if got := Truncate(input, 5, "…"); got != want {
			t.Errorf("EastAsianWidth=%t: got %q, want %q", tt.eastAsian, got, want)
		}
	}
}

func TestTruncateOSCStringTerminator(t *testing.T) {
	const osc = "\x1b]0;title\x1b\\"
	const want = osc + "abc\x1b[0m"
	if got := Truncate(osc+"abcdef", 3); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
