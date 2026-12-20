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

// An opener whose terminator never arrives is not a sequence, but its bytes are
// not text a terminal would draw either: a terminal that sees the introducer
// consumes what follows it, including whatever is printed after the cell. The
// introducer is therefore dropped and the bytes after it stay visible, so the
// same rule is used by Width and by Truncate.
func TestUnterminatedOpenerDropsItsIntroducer(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		width int
	}{
		{"DCS without ST", "\x1bPtmux;abc", 8},
		{"APC without ST", "\x1b_apc", 3},
		{"PM without ST", "\x1b^private", 7},
		{"SOS without ST", "\x1bXsos", 3},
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

// A bare ESC is not an opener that eats what follows it, and it is not text
// either: left in the output it would make a terminal consume the next bytes,
// including the reset sequence Truncate appends.
func TestBareEscapeIsDropped(t *testing.T) {
	if got := Width("abc\x1b"); got != 3 {
		t.Fatalf("Width(%q) = %d, want 3", "abc\x1b", got)
	}
	if got := Truncate("abc\x1b", 3, "…"); got != "abc" {
		t.Fatalf("Truncate(%q) = %q, want the escape byte dropped", "abc\x1b", got)
	}
	if got := Width("\x1b"); got != 0 {
		t.Fatalf("Width(%q) = %d, want 0", "\x1b", got)
	}
}

// A terminated control string is a sequence however long its body is. The
// filter and the truncation scanner must agree on that: when the scanner gave
// up on a body past 64 KiB it measured the sequence as text, so a long sequence
// ate the whole budget and the text after it was cut, while Width - which
// strips it - said the cell fitted.
func TestTerminatedSequencePastTheOldBodyBound(t *testing.T) {
	const n = 70000
	seq := "\x1bP" + strings.Repeat("x", n) + "\x1b\\"
	in := "abc" + seq + "def"
	if got := Width(in); got != 6 {
		t.Fatalf("Width = %d, want 6", got)
	}
	got := Truncate(in, 5, "…")
	if !strings.Contains(got, seq) {
		t.Fatalf("Truncate dropped a terminated %d-byte sequence: kept %d bytes", n, len(got))
	}
	if !strings.Contains(got, "d") {
		t.Fatalf("Truncate over a %d-byte sequence kept %d bytes and dropped the text after it: the sequence consumed the budget", n, len(got))
	}
	if w := Width(strings.TrimSuffix(got, "…")); w > 4 {
		t.Fatalf("Truncate over budget: width %d", w)
	}
}

// Nothing that reaches the output may carry an introducer with no terminator:
// a terminal would consume whatever follows it.
func TestTruncateEmitsNoDanglingIntroducer(t *testing.T) {
	for _, in := range []string{
		"abc\x1bPtmux;abc",
		"abc\x1b_apc",
		"abc\x1b^private",
		"abc\x1bXsos",
		"abc\x1b",
		"abc\x1b(",
		"\x1bP" + strings.Repeat("x", 70000),
	} {
		out := Truncate(in, 40, "…")
		if i := strings.IndexByte(out, '\x1b'); i >= 0 && !strings.HasPrefix(out[i:], "\x1b[0m") {
			t.Fatalf("Truncate(%q) = %q, which carries a live introducer at byte %d", in, out, i)
		}
	}
}

// The body of a control string may carry escape bytes of its own: tmux wraps a
// whole sequence inside a passthrough, so ESC appears mid-body and is not a
// terminator. Excluding every ESC from the body made the filter give up on the
// sequence and measure its payload as text while the truncation scanner kept
// treating it as one invisible sequence, so the two paths disagreed about the
// same cell.
func TestControlStringBodyKeepsEmbeddedEscape(t *testing.T) {
	tests := []struct {
		name string
		seq  string
	}{
		{"SOS with an embedded ESC", "\x1bXsos\x1besc\x1b\\"},
		{"DCS with an embedded ESC", "\x1bP1;2\x1bqbody\x1b\\"},
		{"tmux passthrough of a colour sequence", "\x1bPtmux;\x1b\x1b[31mred\x1b\\"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.seq + "abc"
			if got := Width(in); got != 3 {
				t.Fatalf("Width(%q) = %d, want 3: the sequence is not drawn", in, got)
			}
			if got := Truncate(in, 3, "…"); got != in+"\x1b[0m" {
				t.Fatalf("Truncate(%q, 3, …) = %q, want the whole cell back", in, got)
			}
			if got := Width(Truncate(in, 3, "…")); got != 3 {
				t.Fatalf("Width of the truncated cell = %d, want 3", got)
			}
		})
	}
}

// An unterminated opener whose body holds an embedded ESC is not a sequence
// either: the introducer goes and the bytes after it stay text, the same rule
// as an unterminated body without one. Both paths have to apply it, or the
// introducer reaches the terminal and eats what follows the cell.
func TestUnterminatedControlStringWithEmbeddedEscape(t *testing.T) {
	for _, in := range []string{
		"abc\x1bP1\x1bq",
		"\x1bXsos\x1besc",
		"abc\x1b_apc\x1b",
	} {
		out := Truncate(in, Width(in))
		for _, opener := range []string{"\x1bP", "\x1bX", "\x1b^", "\x1b_"} {
			if strings.Contains(out, opener) {
				t.Fatalf("Truncate(%q) = %q, which still carries the introducer %q", in, out, opener)
			}
		}
		if got, want := Width(out), Width(in); got != want {
			t.Fatalf("Width(Truncate(%q, %d)) = %d, want %d: the two paths disagree", in, want, got, want)
		}
		for n := 0; n <= Width(in)+1; n++ {
			if got := Width(Truncate(in, n)); got > n {
				t.Fatalf("Truncate(%q, %d) = %q, width %d over budget", in, n, Truncate(in, n), got)
			}
		}
	}
}
