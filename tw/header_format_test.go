package tw

import (
	"testing"
)

// FormatHeaderCell had no test at all, and it is what decides how a header
// reads once auto-formatting is on. Two things can go wrong quietly here: the
// text can come out unformatted, and an ANSI sequence can be moved, split or
// dropped, which changes the colour of the rest of the line rather than
// failing anything.
func TestFormatHeaderCell(t *testing.T) {
	plain := []struct{ in, want string }{
		{"userName", "USER NAME"},
		{"UserName", "USER NAME"},
		{"user_name", "USER NAME"},
		{"USER NAME", "USER NAME"},
		{"size (MB)", "SIZE (MB)"},
		{"e-mail", "E-MAIL"},
		{"id", "ID"},
		{"", ""},
	}
	for _, tc := range plain {
		if got := FormatHeaderCell(tc.in); got != tc.want {
			t.Errorf("FormatHeaderCell(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// escape sequences are carried through byte for byte, and the text on
	// both sides of them is still formatted
	styled := []struct{ in, want string }{
		{"\x1b[1muserName\x1b[0m", "\x1b[1mUSER NAME\x1b[0m"},
		{"\x1b[31mredText\x1b[0m and plain", "\x1b[31mRED TEXT\x1b[0m AND PLAIN"},
		{"\x1b[1m\x1b[31mmultiWord\x1b[0m", "\x1b[1m\x1b[31mMULTI WORD\x1b[0m"},
	}
	for _, tc := range styled {
		if got := FormatHeaderCell(tc.in); got != tc.want {
			t.Errorf("FormatHeaderCell(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// a cell that already carries the private-use placeholder runes takes the
	// per-run path instead of the masking one, and the text after the last
	// sequence is still formatted
	perRun := []struct{ in, want string }{
		{"\x1b[1mpre\uE0000\uE001post\x1b[0m", "\x1b[1mPRE\uE0000\uE001POST\x1b[0m"},
		// both paths keep the space between a styled run and the word after it;
		// the per-run path used to trim it and join the two (review on #406)
		{"\uE0000\uE001camelCase\x1b[0m tailText", "\uE0000\uE001CAMEL CASE\x1b[0m TAIL TEXT"},
	}
	for _, tc := range perRun {
		if got := FormatHeaderCell(tc.in); got != tc.want {
			t.Errorf("FormatHeaderCell(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// FormatHeaderCell masks the sequences twwidth.Filter finds and restores them
// afterwards. The families the filter did not know were not masked, so the
// formatter rewrote their bytes as if they were words: a tmux passthrough
// became ESC P TMUX; and ESC 7 grew a space before the text.
func TestFormatHeaderCellKeepsEscapeFamilies(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"DCS passthrough", "\x1bPtmux;\x1b\\hello_world", "\x1bPtmux;\x1b\\HELLO WORLD"},
		{"charset designation", "\x1b(Bhello_world", "\x1b(BHELLO WORLD"},
		{"save cursor", "\x1b7hello_world", "\x1b7HELLO WORLD"},
		{"APC", "\x1b_apc\x1b\\hello_world", "\x1b_apc\x1b\\HELLO WORLD"},
		{"CSI unchanged", "\x1b[31mhello_world\x1b[0m", "\x1b[31mHELLO WORLD\x1b[0m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatHeaderCell(tt.in); got != tt.want {
				t.Fatalf("FormatHeaderCell(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
