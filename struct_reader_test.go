package tablewriter

import (
	"io"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter/tw"
)

func TestAutoHeaderPreservesReader(t *testing.T) {
	type Details struct{ Message *strings.Reader }
	type Row struct{ Details }
	table := NewTable(nil)
	table.Configure(func(cfg *Config) { cfg.Behavior.Structs.AutoHeader = tw.On })
	if err := table.Bulk([]Row{{Details{strings.NewReader("first")}}, {Details{strings.NewReader("second")}}}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"first", "second"} {
		if got := table.rows[i][0]; got != want {
			t.Errorf("row %d = %q, want %q", i, got, want)
		}
	}
}

func TestReaderCellTruncationKeepsValidUTF8(t *testing.T) {
	table := NewTable(io.Discard)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"cut inside a two-byte character", "a" + strings.Repeat("é", 300), "a" + strings.Repeat("é", 255) + tw.CharEllipsis},
		{"cut inside a three-byte character", "a" + strings.Repeat("日", 300), "a" + strings.Repeat("日", 170) + tw.CharEllipsis},
		{"cut inside a four-byte character", "a" + strings.Repeat("😀", 200), "a" + strings.Repeat("😀", 127) + tw.CharEllipsis},
		{"cut between characters", strings.Repeat("é", 300), strings.Repeat("é", 256) + tw.CharEllipsis},
		{"ascii", strings.Repeat("x", 600), strings.Repeat("x", 512) + tw.CharEllipsis},
		{"short", "héllo", "héllo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := table.convertToString(strings.NewReader(tt.input))
			if !utf8.ValidString(got) {
				t.Errorf("cell is not valid UTF-8: %q", got)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			// A truncated cell ends in exactly one ellipsis.
			if n := strings.Count(got, tw.CharEllipsis); n > 1 {
				t.Errorf("cell has %d ellipses, want at most one: %q", n, got)
			}
		})
	}

	t.Run("bytes that are not UTF-8 are kept", func(t *testing.T) {
		input := strings.Repeat("\xff", 600)
		want := strings.Repeat("\xff", 512) + tw.CharEllipsis
		if got := table.convertToString(strings.NewReader(input)); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
