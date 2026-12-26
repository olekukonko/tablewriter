package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// A table that has only a footer draws its own top border. When the footer
// starts with a horizontal merge, the border still has to branch where the
// footer's remaining columns begin, exactly as the bottom border does.
func TestFooterOnlyMergedTopBorder(t *testing.T) {
	cases := []struct {
		name   string
		footer []string
		top    string
		bottom string
	}{
		{"merge at the start", []string{"a", "a", "c"}, "┌───────┬───┐", "└───────┴───┘"},
		{"merge at the end", []string{"a", "c", "c"}, "┌───┬───────┐", "└───┴───────┘"},
		{"merge in the middle", []string{"x", "a", "a", "c"}, "┌───┬───────┬───┐", "└───┴───────┴───┘"},
		{"two merges", []string{"a", "a", "c", "c"}, "┌───────┬───────┐", "└───────┴───────┘"},
		{"everything merged", []string{"a", "a", "a"}, "┌───────────┐", "└───────────┘"},
		{"nothing merged", []string{"a", "b", "c"}, "┌───┬───┬───┐", "└───┴───┴───┘"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithFooterMergeMode(tw.MergeHorizontal))
			table.Footer(tc.footer)
			if err := table.Render(); err != nil {
				t.Fatalf("Render: %v", err)
			}
			lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
			if len(lines) != 3 {
				t.Fatalf("expected 3 lines, got %d:\n%s", len(lines), buf.String())
			}
			if lines[0] != tc.top {
				t.Errorf("top border = %q, want %q\n%s", lines[0], tc.top, buf.String())
			}
			if lines[2] != tc.bottom {
				t.Errorf("bottom border = %q, want %q\n%s", lines[2], tc.bottom, buf.String())
			}
		})
	}
}
