package twwidth

import (
	"strings"
	"testing"
)

// The families below are all non-printing, and only CSI and OSC used to be
// stripped, so every byte of the others was measured as if a terminal would
// draw it: a cell carrying a tmux passthrough sequence measured ten columns
// for three visible characters, and the truncation path dropped the text
// entirely.
func TestWidthIgnoresStringTerminatedFamilies(t *testing.T) {
	tests := []struct {
		name  string
		seq   string
		width int
	}{
		{"DCS tmux passthrough", "\x1bPtmux;\x1b\\", 3},
		{"APC kitty graphics", "\x1b_Gi=1;\x1b\\", 3},
		{"PM", "\x1b^private\x1b\\", 3},
		{"SOS", "\x1bXsos\x1b\\", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.seq + "abc"
			if got := Width(in); got != tt.width {
				t.Fatalf("Width(%q) = %d, want %d", in, got, tt.width)
			}
			if got := Truncate(in, tt.width, "…"); got != in+"\x1b[0m" {
				t.Fatalf("Truncate(%q, %d, …) = %q, want the whole cell back", in, tt.width, got)
			}
		})
	}
}

// A short escape sequence is ESC, any number of intermediates and one final
// byte: ESC ( B is three bytes, ESC 7 is two. Both are one shape, not two, but
// the length differs, which is where an off-by-one shows up.
func TestWidthIgnoresShortEscapeSequences(t *testing.T) {
	tests := []struct {
		name string
		seq  string
	}{
		{"charset designation", "\x1b(B"},
		{"charset with parameter", "\x1b)0"},
		{"DEC alignment", "\x1b#8"},
		{"save cursor", "\x1b7"},
		{"restore cursor", "\x1b8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.seq + "abc"
			if got := Width(in); got != 3 {
				t.Fatalf("Width(%q) = %d, want 3", in, got)
			}
			if got := Truncate(in, 3, "…"); got != in+"\x1b[0m" {
				t.Fatalf("Truncate(%q, 3, …) = %q, want the whole cell back", in, got)
			}
			if got := Truncate(in, 2, "…"); got != tt.seq+"a\x1b[0m…" {
				t.Fatalf("Truncate(%q, 2, …) = %q, want %q", in, got, tt.seq+"a\x1b[0m…")
			}
		})
	}
}

// An opener whose terminator never arrives is not a sequence. The bytes must
// stay visible, so a truncated or hostile input cannot make the rest of a cell
// measure as zero width and then be dropped.
func TestUnterminatedOpenerStaysText(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		width int
	}{
		{"DCS without ST", "\x1bPtmux;abc", 9},
		{"APC without ST", "\x1b_apc", 4},
		{"PM without ST", "\x1b^private", 8},
		{"SOS without ST", "\x1bXsos", 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Width(tt.in); got != tt.width {
				t.Fatalf("Width(%q) = %d, want %d", tt.in, got, tt.width)
			}
			got := Truncate(tt.in, 3, "…")
			if got == "…" || got == "" {
				t.Fatalf("Truncate(%q, 3, …) = %q, want the visible bytes kept", tt.in, got)
			}
			if w := Width(got); w > 3 {
				t.Fatalf("Truncate(%q, 3, …) = %q, width %d over budget", tt.in, got, w)
			}
		})
	}
}

// The body of a string-terminated family is bounded, so a huge unterminated
// opener is text too and cannot swallow what follows it.
func TestOversizedOpenerIsNotASequence(t *testing.T) {
	in := "\x1bP" + strings.Repeat("x", 70000) + "abc"
	if got := Width(in); got < 2000 {
		t.Fatalf("Width of a 70000-byte unterminated DCS = %d, want its bytes counted", got)
	}
	got := Truncate(in, 5, "…")
	if got == "" || got == "…" {
		t.Fatalf("Truncate kept nothing of %q", in)
	}
	if w := Width(got); w > 5 {
		t.Fatalf("Truncate = %q, width %d over budget", got, w)
	}
}

// A bare ESC is not an opener that eats what follows it.
func TestBareEscapeStays(t *testing.T) {
	if got := Width("abc\x1b"); got != 3 {
		t.Fatalf("Width(%q) = %d, want 3", "abc\x1b", got)
	}
	if got := Truncate("abc\x1b", 3, "…"); got != "abc\x1b\x1b[0m" {
		t.Fatalf("Truncate(%q) = %q", "abc\x1b", got)
	}
	if got := Width("\x1b"); got != 0 {
		t.Fatalf("Width(%q) = %d, want 0", "\x1b", got)
	}
}
