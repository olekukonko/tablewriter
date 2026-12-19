package twwidth

import "testing"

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
