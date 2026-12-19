package tw

import (
	"testing"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
)

// Pad and its three helpers had no test at all, and they decide where every
// cell's text sits. A swap of the left and right cases, a truncation that
// fires one cell early, or centring that leans the wrong way all produce a
// table that still renders and is simply wrong, so nothing downstream fails.
func TestPadAlignment(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"left pads on the right", Pad("ab", ".", 6, AlignLeft), "ab...."},
		{"right pads on the left", Pad("ab", ".", 6, AlignRight), "....ab"},
		{"centre with an even gap", Pad("ab", ".", 6, AlignCenter), "..ab.."},
		{"centre with an odd gap leans left", Pad("ab", ".", 7, AlignCenter), "...ab.."},
		{"an unknown alignment behaves like left", Pad("ab", ".", 6, Align("bogus")), "ab...."},
		{"exact width is untouched", Pad("abcd", ".", 4, AlignLeft), "abcd"},
		{"wider than the width is truncated", Pad("abcdef", ".", 4, AlignLeft), "abcd"},
		{"left helper at exact width", PadLeft("abcd", ".", 4), "abcd"},
		{"right helper at exact width", PadRight("abcd", ".", 4), "abcd"},
		{"left helper narrower than the string", PadLeft("abcdef", ".", 4), "abcdef"},
		{"centre helper narrower than the string", PadCenter("abcdef", ".", 4), "abcdef"},
	}

	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, tc.got, tc.want)
		}
	}

	// padding is measured in display cells, not bytes or runes: a two-cell
	// glyph in a four-cell column gets two padding cells, not three
	wide := Pad("\u6f22", ".", 4, AlignLeft)
	if got := twwidth.Width(wide); got != 4 {
		t.Errorf("wide glyph padded to %d cells, want 4 (%q)", got, wide)
	}

	// the pad string is measured in display cells too: a two-cell pad
	// glyph fills a four-cell gap with two repeats, not four, and a gap
	// it cannot fill evenly is topped up with a space
	padTests := []struct {
		name string
		got  string
		want string
	}{
		{"wide pad glyph", Pad("x", "\u6f22", 5, AlignLeft), "x\u6f22\u6f22"},
		{"wide pad glyph with odd gap", Pad("x", "\u6f22", 6, AlignLeft), "x\u6f22\u6f22 "},
		{"multi-character pad", Pad("x", "--", 5, AlignRight), "----x"},
		{"centred wide pad glyph", PadCenter("x", "\u6f22", 6), "\u6f22 x\u6f22"},
		{"empty pad fills nothing", Pad("x", "", 5, AlignLeft), "x"},
	}
	for _, tc := range padTests {
		if tc.got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}
