package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// An empty (non-nil) ByColumnIndex mapper must behave like nil and merge all columns.
func TestMergeEmptyColumnIndexMapper(t *testing.T) {
	data := [][]string{
		{"A", "X", "1"},
		{"A", "X", "2"},
		{"B", "Y", "3"},
	}

	render := func(mode int, mapper tw.Mapper[int, bool]) string {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
				Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
			})),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{
					Merging: tw.CellMerging{Mode: mode, ByColumnIndex: mapper},
				},
			}),
		)
		table.Header([]string{"Grp", "Sub", "N"})
		if err := table.Bulk(data); err != nil {
			t.Fatalf("Bulk failed: %v", err)
		}
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}
		return buf.String()
	}

	tests := []struct {
		name     string
		mode     int
		expected string
	}{
		{
			name: "Vertical",
			mode: tw.MergeVertical,
			expected: `
        ┌─────┬─────┬───┐
        │ GRP │ SUB │ N │
        ├─────┼─────┼───┤
        │ A   │ X   │ 1 │
        │     │     ├───┤
        │     │     │ 2 │
        ├─────┼─────┼───┤
        │ B   │ Y   │ 3 │
        └─────┴─────┴───┘
`,
		},
		{
			name: "Hierarchical",
			mode: tw.MergeHierarchical,
			expected: `
        ┌─────┬─────┬───┐
        │ GRP │ SUB │ N │
        ├─────┼─────┼───┤
        │ A   │ X   │ 1 │
        │     │     ├───┤
        │     │     │ 2 │
        ├─────┼─────┼───┤
        │ B   │ Y   │ 3 │
        └─────┴─────┴───┘
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(tt.mode, tw.NewMapper[int, bool]())
			visualCheck(t, tt.name+"EmptyMapper", got, tt.expected)
			if want := render(tt.mode, nil); got != want {
				t.Errorf("empty mapper output differs from nil mapper output\nempty:\n%s\nnil:\n%s", got, want)
			}
		})
	}
}
