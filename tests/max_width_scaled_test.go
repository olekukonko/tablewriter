package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
)

// When the headers cannot wrap and do not fit the limit, their widths are
// scaled down and rounded. The rounding difference was then taken from the
// columns in index order, and a column that was already one cell wide was
// skipped without trying another, so the table stayed wider than MaxWidth.
func TestMaxWidthHoldsWhenScaledHeaderWidthsRoundUp(t *testing.T) {
	tests := []struct {
		name     string
		maxWidth int
		header   []string
		row      []string
	}{
		{"narrow columns first", 11, []string{"A", "B", "Description of the item"}, []string{"1", "2", "tea"}},
		{"narrow columns last", 11, []string{"Description of the item", "A", "B"}, []string{"tea", "1", "2"}},
		{"narrow column in the middle", 12, []string{"Description", "A", "Another long header"}, []string{"tea", "1", "x"}},
		{"four columns", 14, []string{"A", "B", "C", "Description of the item"}, []string{"1", "2", "3", "tea"}},
		{"header only", 11, []string{"A", "B", "Description of the item"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithMaxWidth(tc.maxWidth))
			table.Header(tc.header)
			if tc.row != nil {
				if err := table.Append(tc.row); err != nil {
					t.Fatal(err)
				}
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
				if w := twwidth.Width(line); w != tc.maxWidth {
					t.Fatalf("line %q is %d wide, want %d\n%s", line, w, tc.maxWidth, buf.String())
				}
			}
		})
	}
}

// The rounding difference can also be positive. It still goes to the columns,
// so the table uses the whole limit.
func TestMaxWidthScaledHeaderWidthsRoundDown(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithMaxWidth(16))
	table.Header("Quantity", "Description", "Unit price")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if w := twwidth.Width(line); w != 16 {
			t.Fatalf("line %q is %d wide, want 16\n%s", line, w, buf.String())
		}
	}
}
