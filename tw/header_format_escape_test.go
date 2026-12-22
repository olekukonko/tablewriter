package tw

import "testing"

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
