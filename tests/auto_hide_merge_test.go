package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// A merged header or footer cell can cover columns that AutoHide removes. It has
// to keep its text and be as wide as the visible columns it covers.
func TestAutoHideMergedCells(t *testing.T) {
	renderers := map[string]func() tw.Renderer{
		"Blueprint": func() tw.Renderer { return renderer.NewBlueprint() },
		"Colorized": func() tw.Renderer { return renderer.NewColorized(renderer.ColorizedConfig{}) },
		"Ocean":     func() tw.Renderer { return renderer.NewOcean() },
	}
	middleHidden := [][]string{{"1", "", "3"}, {"4", "", "6"}}

	tests := []struct {
		name     string
		header   []string
		footer   []string
		rows     [][]string
		expected string
		ocean    string // when it differs: Ocean draws no line above the footer
	}{
		{
			name:   "StartsInHiddenColumn",
			header: []string{"Name", "Contact", "Contact"},
			rows:   middleHidden,
			expected: `
┌──────┬─────────┐
│ Name │ Contact │
├──────┼─────────┤
│ 1    │ 3       │
│ 4    │ 6       │
└──────┴─────────┘
`,
		},
		{
			name:   "EndsInHiddenColumn",
			header: []string{"Contact", "Contact", "Name"},
			rows:   middleHidden,
			expected: `
┌─────────┬──────┐
│ Contact │ Name │
├─────────┼──────┤
│ 1       │ 3    │
│ 4       │ 6    │
└─────────┴──────┘
`,
		},
		{
			name:   "HiddenColumnInside",
			header: []string{"Contact", "Contact", "Contact"},
			rows:   middleHidden,
			expected: `
┌───────────────────┐
│      Contact      │
├─────────┬─────────┤
│ 1       │ 3       │
│ 4       │ 6       │
└─────────┴─────────┘
`,
		},
		{
			name:   "OnlyHiddenColumns",
			header: []string{"Contact", "Contact", "Name"},
			rows:   [][]string{{"", "", "3"}, {"", "", "6"}},
			expected: `
┌──────┐
│ Name │
├──────┤
│ 3    │
│ 6    │
└──────┘
`,
		},
		{
			name:   "Footer",
			header: []string{"A", "B", "C"},
			footer: []string{"Total", "sum of all", "sum of all"},
			rows:   middleHidden,
			expected: `
┌───────┬────────────┐
│   A   │     C      │
├───────┼────────────┤
│ 1     │ 3          │
│ 4     │ 6          │
├───────┼────────────┤
│ Total │ sum of all │
└───────┴────────────┘
`,
			ocean: `
┌───────┬────────────┐
│   A   │     C      │
├───────┼────────────┤
│ 1     │ 3          │
│ 4     │ 6          │
│ Total │ sum of all │
└───────┴────────────┘
`,
		},
		{
			name:   "NeighboringMerges",
			header: []string{"Name", "Name", "Contact", "Contact"},
			footer: []string{"sum", "sum", "total", "total"},
			rows:   [][]string{{"1", "", "", "4"}, {"5", "", "", "8"}},
			expected: `
┌──────┬─────────┐
│ Name │ Contact │
├──────┼─────────┤
│ 1    │ 4       │
│ 5    │ 8       │
├──────┼─────────┤
│  sum │   total │
└──────┴─────────┘
`,
			ocean: `
┌──────┬─────────┐
│ Name │ Contact │
├──────┼─────────┤
│ 1    │ 4       │
│ 5    │ 8       │
│  sum │   total │
└──────┴─────────┘
`,
		},
		{
			// The footer text stands in the hidden column.
			name:   "FooterTextInHiddenColumn",
			header: []string{"ID", "Note", "Qty"},
			footer: []string{"", "Total", "99"},
			rows:   [][]string{{"1", "", "40"}, {"2", "", "59"}},
			expected: `
┌───────┬─────┐
│  ID   │ Qty │
├───────┼─────┤
│ 1     │ 40  │
│ 2     │ 59  │
├───────┼─────┤
│ Total │  99 │
└───────┴─────┘
`,
			ocean: `
┌───────┬─────┐
│  ID   │ Qty │
├───────┼─────┤
│ 1     │ 40  │
│ 2     │ 59  │
│ Total │  99 │
└───────┴─────┘
`,
		},
	}

	for _, tt := range tests {
		for name, newRenderer := range renderers {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf,
					tablewriter.WithRenderer(newRenderer()),
					tablewriter.WithAutoHide(tw.On),
					tablewriter.WithHeaderAutoFormat(tw.Off),
					tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
					tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
				)
				table.Header(tt.header)
				if err := table.Bulk(tt.rows); err != nil {
					t.Fatal(err)
				}
				if tt.footer != nil {
					table.Footer(tt.footer)
				}
				if err := table.Render(); err != nil {
					t.Fatal(err)
				}
				expected := tt.expected
				if name == "Ocean" && tt.ocean != "" {
					expected = tt.ocean
				}
				visualCheck(t, t.Name(), buf.String(), expected)
			})
		}
	}
}

// The text of a hidden column does not widen a column with a fixed width, and
// does not make the table wider than MaxWidth.
func TestAutoHideMergeTextKeepsLimits(t *testing.T) {
	tests := []struct {
		name     string
		option   tablewriter.Option
		header   []string
		row      []string
		footer   []string
		expected string
	}{
		{
			name:   "ColumnWidth",
			option: tablewriter.WithColumnWidths(tw.NewMapper[int, int]().Set(0, 4)),
			header: []string{"ID", "Note", "Qty"},
			row:    []string{"1", "", "40"},
			footer: []string{"", "Total", "40"},
			expected: `
┌────┬─────┐
│ ID │ Qty │
├────┼─────┤
│ 1  │ 40  │
├────┼─────┤
│ To │  40 │
└────┴─────┘
`,
		},
		{
			name:   "MaxWidth",
			option: tablewriter.WithMaxWidth(12),
			header: []string{"A", "B", "C", "D", "E"},
			row:    []string{"1", "2", "3", "4", ""},
			footer: []string{"", "", "", "", "Total amount"},
			expected: `
┌──┬─┬─┬───┐
│  │ │ │ D │
├──┼─┼─┼───┤
│  │ │ │ 4 │
├──┴─┴─┴───┤
│ Total am │
└──────────┘
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithAutoHide(tw.On),
				tablewriter.WithHeaderAutoFormat(tw.Off),
				tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
				tt.option,
			)
			table.Header(tt.header)
			if err := table.Append(tt.row); err != nil {
				t.Fatal(err)
			}
			table.Footer(tt.footer)
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			visualCheck(t, t.Name(), buf.String(), tt.expected)
		})
	}
}
