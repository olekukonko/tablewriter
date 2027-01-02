package twwidth

import (
	"strings"
	"testing"
	"time"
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
			// A dot takes one column in both width modes, leaving room for "a".
			if got := Truncate(in, 2, "."); got != tt.seq+"a\x1b[0m." {
				t.Fatalf("Truncate(%q, 2, %q) = %q, want %q", in, ".", got, tt.seq+"a\x1b[0m.")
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
	// Reserve one column for the suffix so "d" fits in either width mode.
	got := Truncate(in, 5, ".")
	if !strings.Contains(got, seq) {
		t.Fatalf("Truncate dropped a terminated %d-byte sequence: kept %d bytes", n, len(got))
	}
	if !strings.Contains(got, "d") {
		t.Fatalf("Truncate over a %d-byte sequence kept %d bytes and dropped the text after it: the sequence consumed the budget", n, len(got))
	}
	if !strings.HasSuffix(got, ".") {
		t.Fatal("Truncate dropped the suffix")
	}
	if w := Width(strings.TrimSuffix(got, ".")); w > 4 {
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

// The filter and the truncation scanner have to apply one parsing rule: a
// sequence is a sequence to both of them, so the width of a cell and the width
// of that same cell truncated must agree, and no truncation may return more
// columns than it was given. Each input below disagreed while the two rules
// drifted apart - a bare ST read as text by the filter and as a sequence by the
// scanner, an introducer left behind after another one was dropped, and the
// unterminated bodies that hold an ESC of their own.
func TestFilterAndTruncateAgreeOnOneParsingRule(t *testing.T) {
	for _, in := range []string{
		"abc\x1bPa\x1bXb",
		"\x1b\x1bPP",
		"a\x1b\\",
		"abc\x1bXsos\x1besc",
		"abc\x1bP1\x1bq",
		"\x1bXsos\x1besc\x1b\\abc",
		"\x1bP1;2\x1bqbody\x1b\\xyz",
		"\x1b]8;;http://x\n\x07abc",
		"\x1bXa\x07b\x1b\\abc",
	} {
		w := Width(in)
		if got := Width(Truncate(in, 1000)); got != w {
			t.Fatalf("Width(%q) = %d but Truncate agrees on %d: the two paths read the cell differently", in, w, got)
		}
		for n := 0; n <= w; n++ {
			if got := Width(Truncate(in, n)); got > n {
				t.Fatalf("Truncate(%q, %d) = %q, width %d over budget", in, n, Truncate(in, n), got)
			}
		}
	}
}

// The same rule, checked exhaustively over every string of up to three bytes
// from the alphabet that makes the two paths disagree, so a future change to
// either side fails here instead of in a cell somebody is looking at.
func TestFilterAndTruncateAgreeOverShortStrings(t *testing.T) {
	alphabet := []string{"a", "\x1b", "\\", "[", "P", "X", "^", "_", "\x07", "1", "]", "\n", " "}
	var walk func(prefix string, depth int)
	walk = func(prefix string, depth int) {
		if prefix != "" {
			w := Width(prefix)
			if got := Width(Truncate(prefix, 1000)); got != w {
				t.Fatalf("Width(%q) = %d but Truncate agrees on %d", prefix, w, got)
			}
			for n := 0; n <= w; n++ {
				if got := Width(Truncate(prefix, n)); got > n {
					t.Fatalf("Truncate(%q, %d) = %q, width %d over budget", prefix, n, Truncate(prefix, n), got)
				}
			}
		}
		if depth == 0 {
			return
		}
		for _, a := range alphabet {
			walk(prefix+a, depth-1)
		}
	}
	walk("", 3)
}

// The cleanup used to run a fixed four passes, so an introducer chain longer
// than that survived: six ESC bytes followed by P still emitted an ESC, and a
// terminal would then eat whatever the cell printed next. Every chain length
// has to come out clean, whatever it is.
func TestIntroducerChainIsCleanedWithoutALimit(t *testing.T) {
	for n := 1; n <= 12; n++ {
		in := strings.Repeat("\x1b", n) + "P"
		if out := stripDanglingOpeners(in); out != "" {
			t.Fatalf("%d introducers then P: stripDanglingOpeners(%q) = %q, want it empty", n, in, out)
		}
		if out := Truncate(in, 1000); out != "" {
			t.Fatalf("%d introducers then P: Truncate(%q, 1000) = %q, want it empty", n, in, out)
		}
		if got := Width(in); got != 0 {
			t.Fatalf("%d introducers then P: Width(%q) = %d, want 0", n, in, got)
		}
	}
}

// The same chain in front of an unterminated control string whose body holds an
// ESC of its own, so the chain rule and the unterminated-body rule are checked
// together the way the SOS case checks them for a single introducer: the
// introducer goes, and both paths still read the cell the same way.
func TestUnterminatedControlStringBehindAnIntroducerChain(t *testing.T) {
	for _, in := range []string{
		"\x1b\x1b\x1b\x1b\x1b\x1bP1\x1bq",
		"\x1b\x1b\x1b\x1b\x1b\x1b\x1bXsos\x1besc",
		"\x1b\x1b\x1b\x1b\x1b\x1b\x1b\x1b_apc\x1b",
	} {
		out := stripDanglingOpeners(in)
		for _, opener := range []string{"\x1bP", "\x1bX", "\x1b^", "\x1b_"} {
			if strings.Contains(out, opener) {
				t.Fatalf("stripDanglingOpeners(%q) = %q, which still carries the introducer %q", in, out, opener)
			}
		}
		if got, want := Width(Truncate(in, 1000)), Width(in); got != want {
			t.Fatalf("Width(%q) = %d but Truncate agrees on %d: the two paths read the cell differently", in, want, got)
		}
		for n := 0; n <= Width(in)+1; n++ {
			if got := Width(Truncate(in, n)); got > n {
				t.Fatalf("Truncate(%q, %d) = %q, width %d over budget", in, n, Truncate(in, n), got)
			}
		}
	}
}

// Five introducers were the last the old four-pass cap cleaned and six was the
// first it left behind, so this is the boundary the cap broke: the six case is
// the one that failed before the limit went.
func TestIntroducerChainPastTheOldFourPassLimit(t *testing.T) {
	five := strings.Repeat("\x1b", 5) + "P"
	six := strings.Repeat("\x1b", 6) + "P"
	if got := stripDanglingOpeners(five); got != "" {
		t.Fatalf("five introducers: stripDanglingOpeners(%q) = %q, want it empty", five, got)
	}
	if got := stripDanglingOpeners(six); got != "" {
		t.Fatalf("six introducers: stripDanglingOpeners(%q) = %q, want it empty - one introducer was left dangling", six, got)
	}
	if got := Width(six); got != 0 {
		t.Fatalf("Width(%q) = %d, want 0", six, got)
	}
}

// A short escape sequence may carry intermediates before its final byte, and
// when it does every final byte is legal - P, X, ^ and _ introduce their
// families only when they follow ESC with no intermediate in between. The
// final-byte class excluded them unconditionally, so "ESC SP P" was one
// sequence to the scanner and text to the filter, and the two paths disagreed
// about the same cell.
func TestShortEscapeWithIntermediateBeforeAnIntroducerFinal(t *testing.T) {
	for _, final := range []string{"P", "X", "^", "_", "[", "]", "A", "7"} {
		in := "\x1b " + final + "abc"
		if got, want := Filter().ReplaceAllString(in, ""), "abc"; got != want {
			t.Fatalf("Filter(%q) = %q, want %q: the sequence was read as text", in, got, want)
		}
		if got, want := Width(in), 3; got != want {
			t.Fatalf("Width(%q) = %d, want %d", in, got, want)
		}
		if got, want := Width(Truncate(in, 1000)), Width(in); got != want {
			t.Fatalf("Width(%q) = %d but Truncate agrees on %d: the two paths read the cell differently", in, want, got)
		}
		for n := 0; n <= Width(in); n++ {
			if got := Width(Truncate(in, n)); got > n {
				t.Fatalf("Truncate(%q, %d) = %q, width %d over budget", in, n, Truncate(in, n), got)
			}
		}
	}
}

// The introducer rule is unchanged: with no intermediate, P, X, ^ and _ still
// open their family, so "ESC P" with no ST stays an unterminated control
// string whose body is text, not a complete two-byte sequence.
func TestIntroducerWithoutIntermediateStillOpensItsFamily(t *testing.T) {
	for _, in := range []string{"\x1bP", "\x1bX", "\x1b^", "\x1b_"} {
		if got := strip(in); got != "" {
			t.Fatalf("strip(%q) = %q, want it dropped as an unterminated introducer", in, got)
		}
		if got := Width(in); got != 0 {
			t.Fatalf("Width(%q) = %d, want 0", in, got)
		}
		if body := in + "abc"; Width(body) != 3 {
			t.Fatalf("Width(%q) = %d, want 3: the body is text", body, Width(body))
		}
	}
}

// A run of introducers has to be cleaned in one pass. The loop this replaced
// rescanned and rebuilt the string once per removed byte, which is quadratic on
// a long run: 200000 ESC bytes took minutes. A single pass finishes it at once,
// and the bound below is loose enough that only a rescanning cleanup misses it.
func TestDanglingOpenersAreCleanedInOnePass(t *testing.T) {
	const n = 200000
	in := strings.Repeat("\x1b", n)
	done := make(chan string, 1)
	go func() { done <- stripDanglingOpeners(in) }()
	select {
	case out := <-done:
		if out != "" {
			t.Fatalf("stripDanglingOpeners of %d ESC bytes = %q, want it empty", n, out)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("stripDanglingOpeners did not finish %d ESC bytes in 5s: the cleanup is rescanning the input", n)
	}
	if got := Width(in); got != 0 {
		t.Fatalf("Width of %d ESC bytes = %d, want 0", n, got)
	}
}

// Ordinary CSI sequences have no string terminator to look up, so cleaning
// them must not allocate the O(len(s)) terminator table.
func TestStripDanglingOpenersSkipsTerminatorTableForOrdinaryEscapes(t *testing.T) {
	in := strings.Repeat("\x1b[31mtext\x1b[0m", 16)
	allocs := testing.AllocsPerRun(100, func() {
		_ = stripDanglingOpeners(in)
	})
	if allocs > 2 {
		t.Fatalf("stripDanglingOpeners allocated %.0f times for ordinary escapes, want at most 2", allocs)
	}
}
