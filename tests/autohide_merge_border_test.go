package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestAutoHideVerticalMergeOuterBorders(t *testing.T) {
	renderers := []struct {
		name string
		opts func() []tablewriter.Option
	}{
		{
			name: "Blueprint",
			opts: func() []tablewriter.Option {
				return []tablewriter.Option{
					tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
						Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
					})),
				}
			},
		},
		{
			name: "Ocean",
			opts: func() []tablewriter.Option {
				return []tablewriter.Option{
					tablewriter.WithRenderer(renderer.NewOcean()),
					tablewriter.WithRendition(tw.Rendition{
						Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
					}),
				}
			},
		},
		{
			name: "Colorized",
			opts: func() []tablewriter.Option {
				return []tablewriter.Option{
					tablewriter.WithRenderer(renderer.NewColorized(renderer.ColorizedConfig{
						Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
					})),
				}
			},
		},
	}

	cases := []struct {
		name     string
		headers  []any
		rows     [][]any
		expected string
	}{
		{
			name:    "FirstColumnHidden",
			headers: []any{"Hidden", "Group", "Item"},
			rows: [][]any{
				{"", "Same", "A"},
				{"", "Same", "B"},
			},
			expected: `
┌───────┬──────┐
│ GROUP │ ITEM │
├───────┼──────┤
│ Same  │ A    │
│       ├──────┤
│       │ B    │
└───────┴──────┘
`,
		},
		{
			name:    "LastColumnHidden",
			headers: []any{"Item", "Group", "Hidden"},
			rows: [][]any{
				{"A", "Same", ""},
				{"B", "Same", ""},
			},
			expected: `
┌──────┬───────┐
│ ITEM │ GROUP │
├──────┼───────┤
│ A    │ Same  │
├──────┤       │
│ B    │       │
└──────┴───────┘
`,
		},
		{
			name:    "FirstAndLastColumnsHidden",
			headers: []any{"HiddenLeft", "Group", "Item", "HiddenRight"},
			rows: [][]any{
				{"", "Same", "A", ""},
				{"", "Same", "B", ""},
			},
			expected: `
┌───────┬──────┐
│ GROUP │ ITEM │
├───────┼──────┤
│ Same  │ A    │
│       ├──────┤
│       │ B    │
└───────┴──────┘
`,
		},
	}

	for _, r := range renderers {
		for _, tc := range cases {
			t.Run(r.name+"/"+tc.name, func(t *testing.T) {
				var buf bytes.Buffer
				opts := append([]tablewriter.Option{
					tablewriter.WithAutoHide(tw.On),
					tablewriter.WithConfig(tablewriter.Config{
						Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
					}),
				}, r.opts()...)

				tbl := tablewriter.NewTable(&buf, opts...)
				tbl.Header(tc.headers...)
				for _, row := range tc.rows {
					if err := tbl.Append(row...); err != nil {
						t.Fatal(err)
					}
				}
				if err := tbl.Render(); err != nil {
					t.Fatal(err)
				}

				visualCheck(t, r.name+"/"+tc.name, buf.String(), tc.expected)
			})
		}
	}
}
