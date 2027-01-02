package tests

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func horizontalMergeTable(t *testing.T, columns tw.Mapper[int, bool], streaming bool) string {
	t.Helper()
	merging := tw.CellMerging{Mode: tw.MergeHorizontal, ByColumnIndex: columns}
	opts := []tablewriter.Option{tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Merging: merging},
		Row:    tw.CellConfig{Merging: merging},
		Footer: tw.CellConfig{Merging: merging},
	})}
	if streaming {
		opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	}
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, opts...)
	if streaming {
		if err := table.Start(); err != nil {
			t.Fatal(err)
		}
	}
	table.Header("Team", "Team", "Score", "Score")
	table.Append("red", "red", "7", "7")
	table.Append("blue", "green", "3", "4")
	table.Footer("all", "all", "10", "10")
	var err error
	if streaming {
		err = table.Close()
	} else {
		err = table.Render()
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestAutoHideWithHorizontalMerge(t *testing.T) {
	data := [][]string{
		{"Group", "", "Value"},
		{"Group", "", "Result"},
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(
		&buf,
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Merging: tw.CellMerging{
					Mode: tw.MergeHorizontal,
				},
			},
			Debug: true,
		}),
		tablewriter.WithAutoHide(tw.On),
	)

	table.Header([]string{"Group", "", "Value"})
	table.Bulk(data)
	table.Render()

	expected := `
┌───────┬────────┐
│ GROUP │ VALUE  │
├───────┼────────┤
│ Group │ Value  │
│ Group │ Result │
└───────┴────────┘
`

	if !visualCheck(t, "AutoHideWithHorizontalMerge", buf.String(), expected) {
		fmt.Println(buf.String())
	}
}

// TestFooterLeadMergeMultiLine verifies that a footer cell merged with the empty cells
// before it keeps all of its lines.
func TestFooterLeadMergeMultiLine(t *testing.T) {
	tests := []struct {
		name     string
		opts     []tablewriter.Option
		footer   []string
		expected string
	}{
		{
			name:   "line break",
			footer: []string{"", "Total\ntax", "5"},
			expected: `
┌────────────┬────────────┬────────────┐
│    ITEM    │    QTY     │   PRICE    │
├────────────┼────────────┼────────────┤
│ Milk       │ 2          │ 3          │
├────────────┴────────────┼────────────┤
│                   Total │          5 │
│                     tax │            │
└─────────────────────────┴────────────┘
`,
		},
		{
			name:   "all columns",
			footer: []string{"", "", "5\n6"},
			expected: `
┌────────────┬────────────┬────────────┐
│    ITEM    │    QTY     │   PRICE    │
├────────────┼────────────┼────────────┤
│ Milk       │ 2          │ 3          │
├────────────┴────────────┴────────────┤
│                                    5 │
│                                    6 │
└──────────────────────────────────────┘
`,
		},
		{
			name:   "wrapped",
			opts:   []tablewriter.Option{tablewriter.WithFooterMaxWidth(12)},
			footer: []string{"", "Total with taxes", "5"},
			expected: `
┌────────────┬────────────┬────────────┐
│    ITEM    │    QTY     │   PRICE    │
├────────────┼────────────┼────────────┤
│ Milk       │ 2          │ 3          │
├────────────┴────────────┼────────────┤
│              Total with │          5 │
│                   taxes │            │
└─────────────────────────┴────────────┘
`,
		},
		{
			name:   "first line empty",
			opts:   []tablewriter.Option{tablewriter.WithTrimSpace(tw.Off)},
			footer: []string{"\nnote", "Total", "5"},
			expected: `
┌────────────┬────────────┬────────────┐
│    ITEM    │    QTY     │   PRICE    │
├────────────┼────────────┼────────────┤
│ Milk       │ 2          │ 3          │
├────────────┼────────────┼────────────┤
│            │      Total │          5 │
│       note │            │            │
└────────────┴────────────┴────────────┘
`,
		},
		{
			name:   "placeholder",
			footer: []string{"", "-", "5\n6"},
			expected: `
┌────────────┬────────────┬────────────┐
│    ITEM    │    QTY     │   PRICE    │
├────────────┼────────────┼────────────┤
│ Milk       │ 2          │ 3          │
├────────────┼────────────┼────────────┤
│            │          - │          5 │
│            │            │          6 │
└────────────┴────────────┴────────────┘
`,
		},
		{
			name:   "dash with more text",
			footer: []string{"", "-\nunpaid", "5"},
			expected: `
┌────────────┬────────────┬────────────┐
│    ITEM    │    QTY     │   PRICE    │
├────────────┼────────────┼────────────┤
│ Milk       │ 2          │ 3          │
├────────────┴────────────┼────────────┤
│                       - │          5 │
│                  unpaid │            │
└─────────────────────────┴────────────┘
`,
		},
	}
	for _, tt := range tests {
		for _, streaming := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/streaming=%v", tt.name, streaming), func(t *testing.T) {
				widths := tw.NewMapper[int, int]()
				for col := 0; col < 3; col++ {
					widths.Set(col, 12)
				}
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf, append([]tablewriter.Option{
					tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
					tablewriter.WithColumnWidths(widths),
					tablewriter.WithStreaming(tw.StreamConfig{Enable: streaming}),
				}, tt.opts...)...)
				if streaming {
					if err := table.Start(); err != nil {
						t.Fatal(err)
					}
				}
				table.Header([]string{"Item", "Qty", "Price"})
				if err := table.Append([]string{"Milk", "2", "3"}); err != nil {
					t.Fatal(err)
				}
				table.Footer(tt.footer)
				finish := table.Render
				if streaming {
					finish = table.Close
				}
				if err := finish(); err != nil {
					t.Fatal(err)
				}
				if !visualCheck(t, t.Name(), buf.String(), tt.expected) {
					t.Error(table.Debug())
				}
			})
		}
	}
}

// TestFooterLineBelowMergedRow verifies that the line above the footer fits both the
// merged cells of the last row and the cells of the footer.
func TestFooterLineBelowMergedRow(t *testing.T) {
	tests := []struct {
		name     string
		row      []string
		footer   []string
		expected string
	}{
		{
			name:   "all columns merged",
			row:    []string{"Sold out", "Sold out", "Sold out"},
			footer: []string{"Total", "1", "3"},
			expected: `
┌──────────┬──────────┬──────────┐
│   ITEM   │   QTY    │  PRICE   │
├──────────┼──────────┼──────────┤
│ Milk     │ 1        │ 3        │
│ Sold out                       │
├──────────┬──────────┬──────────┤
│ Total    │ 1        │ 3        │
└──────────┴──────────┴──────────┘
`,
		},
		{
			name:   "first columns merged",
			row:    []string{"Sold out", "Sold out", "0"},
			footer: []string{"Total", "1", "3"},
			expected: `
┌──────────┬──────────┬───────┐
│   ITEM   │   QTY    │ PRICE │
├──────────┼──────────┼───────┤
│ Milk     │ 1        │ 3     │
│ Sold out            │ 0     │
├──────────┬──────────┼───────┤
│ Total    │ 1        │ 3     │
└──────────┴──────────┴───────┘
`,
		},
		{
			name:   "same columns merged in the footer",
			row:    []string{"Sold out", "Sold out", "0"},
			footer: []string{"", "Total", "3"},
			expected: `
┌──────────┬──────────┬───────┐
│   ITEM   │   QTY    │ PRICE │
├──────────┼──────────┼───────┤
│ Milk     │ 1        │ 3     │
│ Sold out            │ 0     │
├─────────────────────┼───────┤
│ Total               │ 3     │
└─────────────────────┴───────┘
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRowMergeMode(tw.MergeHorizontal),
				tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
				tablewriter.WithFooterAlignmentConfig(tw.CellAlignment{Global: tw.AlignLeft}),
			)
			table.Header([]string{"Item", "Qty", "Price"})
			table.Append([]string{"Milk", "1", "3"})
			table.Append(tt.row)
			table.Footer(tt.footer)
			table.Render()

			if !visualCheck(t, tt.name, buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

func TestHorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignCenter, tw.AlignCenter, tw.AlignCenter, tw.AlignCenter}},
		},
	}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenRows: tw.Off,
			},
		},
	})),
	)
	table.Header([]string{"Col1", "Col2", "Col2"})
	table.Append([]string{"A", "B", "B"})
	table.Append([]string{"A", "A", "C"})
	table.Append([]string{"A", "B", "C"})
	table.Append([]string{"B", "C", "C"})
	table.Append([]string{"B", "C", "D"})
	table.Append([]string{"D", "D", "D"})
	table.Render()

	expected := `
     ┌───────┬───────┬───────┐
     │ COL 1 │ COL 2 │ COL 2 │
     ├───────┼───────┴───────┤
     │   A   │       B       │
     │       A       │   C   │
     │   A   │   B   │   C   │
     │   B   │       C       │
     │   B   │   C   │   D   │
     │           D           │
     └───────────────────────┘

`

	if !visualCheck(t, "TestHorizontalMerge", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestHorizontalMergeAlignFooter(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
		},
		Footer: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignLeft}},
		},
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})),
	)
	table.Header([]string{"Date", "Description", "Status", "Conclusion"})
	table.Append([]string{"1/1/2014", "Domain name", "Successful", "Successful"})
	table.Append([]string{"1/1/2014", "Domain name", "Pending", "Waiting"})
	table.Append([]string{"1/1/2014", "Domain name", "Successful", "Rejected"})
	table.Footer([]string{"", "", "TOTAL", "$145.93"}) // Fixed from Append
	table.Render()

	expected := `
  ┌──────────┬─────────────┬────────────┬────────────┐
  │   DATE   │ DESCRIPTION │   STATUS   │ CONCLUSION │
  ├──────────┼─────────────┼────────────┴────────────┤
  │ 1/1/2014 │ Domain name │ Successful              │
  ├──────────┼─────────────┼────────────┬────────────┤
  │ 1/1/2014 │ Domain name │ Pending    │ Waiting    │
  ├──────────┼─────────────┼────────────┼────────────┤
  │ 1/1/2014 │ Domain name │ Successful │ Rejected   │
  ├──────────┴─────────────┴────────────┼────────────┤
  │                               TOTAL │ $145.93    │
  └─────────────────────────────────────┴────────────┘
`
	check := visualCheck(t, "HorizontalMergeAlignFooter", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

func TestHorizontalMergeEachLine(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
		},
		Footer: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignLeft}},
		},
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			// Symbols: tw.NewSymbols(tw.StyleMerger),
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})),
	)
	table.Header([]string{"Date", "Section A", "Section B", "Section C", "Section D", "Section E"})
	table.Append([]string{"1/1/2014", "apple", "boy", "cat", "dog", "elephant"})
	table.Append([]string{"1/1/2014", "apple", "apple", "boy", "dog", "elephant"})
	table.Append([]string{"1/1/2014", "apple", "boy", "boy", "cat", "dog"})
	table.Append([]string{"1/1/2014", "apple", "boy", "cat", "cat", "dog"})
	table.Render()

	expected := `
	┌──────────┬───────────┬───────────┬───────────┬───────────┬───────────┐
	│   DATE   │ SECTION A │ SECTION B │ SECTION C │ SECTION D │ SECTION E │
	├──────────┼───────────┼───────────┼───────────┼───────────┼───────────┤
	│ 1/1/2014 │ apple     │ boy       │ cat       │ dog       │ elephant  │
	├──────────┼───────────┴───────────┼───────────┼───────────┼───────────┤
	│ 1/1/2014 │ apple                 │ boy       │ dog       │ elephant  │
	├──────────┼───────────┬───────────┴───────────┼───────────┼───────────┤
	│ 1/1/2014 │ apple     │ boy                   │ cat       │ dog       │
	├──────────┼───────────┼───────────┬───────────┴───────────┼───────────┤
	│ 1/1/2014 │ apple     │ boy       │ cat                   │ dog       │
	└──────────┴───────────┴───────────┴───────────────────────┴───────────┘


`
	check := visualCheck(t, "HorizontalMergeEachLine", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

func TestHorizontalMergeEachLineCenter(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
			Alignment: tw.CellAlignment{Global: tw.AlignCenter},
		},
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			// Symbols: tw.NewSymbols(tw.StyleMerger),
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})),
	)
	table.Header([]string{"Date", "Section A", "Section B", "Section C", "Section D", "Section E"})
	table.Append([]string{"1/1/2014", "apple", "boy", "cat", "dog", "elephant"})
	table.Append([]string{"1/1/2014", "apple", "apple", "boy", "dog", "elephant"})
	table.Append([]string{"1/1/2014", "apple", "boy", "boy", "cat", "dog"})
	table.Append([]string{"1/1/2014", "apple", "boy", "cat", "cat", "dog"})
	table.Render()

	expected := `
		┌──────────┬───────────┬───────────┬───────────┬───────────┬───────────┐
		│   DATE   │ SECTION A │ SECTION B │ SECTION C │ SECTION D │ SECTION E │
		├──────────┼───────────┼───────────┼───────────┼───────────┼───────────┤
		│ 1/1/2014 │   apple   │    boy    │    cat    │    dog    │ elephant  │
		├──────────┼───────────┴───────────┼───────────┼───────────┼───────────┤
		│ 1/1/2014 │         apple         │    boy    │    dog    │ elephant  │
		├──────────┼───────────┬───────────┴───────────┼───────────┼───────────┤
		│ 1/1/2014 │   apple   │          boy          │    cat    │    dog    │
		├──────────┼───────────┼───────────┬───────────┴───────────┼───────────┤
		│ 1/1/2014 │   apple   │    boy    │          cat          │    dog    │
		└──────────┴───────────┴───────────┴───────────────────────┴───────────┘

`
	check := visualCheck(t, "HorizontalMergeEachLineCenter", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

func TestMergeBoth(t *testing.T) {
	var buf bytes.Buffer

	c := tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeBoth,
			},
		},
		Footer: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignRight, tw.AlignRight, tw.AlignRight, tw.AlignLeft}},
		},
	}

	r := renderer.NewBlueprint(tw.Rendition{
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenRows: tw.On,
			},
		},
	})

	t.Run("mixed-1", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(c), tablewriter.WithRenderer(r))
		table.Header([]string{"Date", "Description", "Status", "Conclusion"})
		table.Append([]string{"1/1/2014", "Domain name", "Successful", "Successful"})
		table.Append([]string{"1/1/2014", "Domain name", "Pending", "Waiting"})
		table.Append([]string{"1/1/2014", "Domain name", "Successful", "Rejected"})
		table.Footer([]string{"TOTAL", "TOTAL", "TOTAL", "$145.93"})
		table.Render()

		expected := `
        ┌──────────┬─────────────┬────────────┬────────────┐
        │   DATE   │ DESCRIPTION │   STATUS   │ CONCLUSION │
        ├──────────┼─────────────┼────────────┴────────────┤
        │ 1/1/2014 │ Domain name │ Successful              │
        │          │             ├────────────┬────────────┤
        │          │             │ Pending    │ Waiting    │
        │          │             ├────────────┼────────────┤
        │          │             │ Successful │ Rejected   │
        ├──────────┴─────────────┴────────────┼────────────┤
        │                               TOTAL │ $145.93    │
        └─────────────────────────────────────┴────────────┘

`
		check := visualCheck(t, "TestMergeBoth-mixed-1", buf.String(), expected)
		if !check {
			t.Log(table.Debug())
		}
	})

	t.Run("mixed-2", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(c), tablewriter.WithRenderer(r))
		table.Header([]string{"Date", "Description", "Status", "Conclusion"})
		table.Append([]string{"1/1/2014", "Domain name", "Successful", "Successful"})
		table.Append([]string{"1/1/2014", "Domain name", "Pending", "Waiting"})
		table.Append([]string{"1/1/2015", "Domain name", "Successful", "Rejected"})
		table.Footer([]string{"TOTAL", "TOTAL", "TOTAL", "$145.93"})
		table.Render()

		expected := `
        ┌──────────┬─────────────┬────────────┬────────────┐
        │   DATE   │ DESCRIPTION │   STATUS   │ CONCLUSION │
        ├──────────┼─────────────┼────────────┴────────────┤
        │ 1/1/2014 │ Domain name │ Successful              │
        │          │             ├────────────┬────────────┤
        │          │             │ Pending    │ Waiting    │
        ├──────────┤             ├────────────┼────────────┤
        │ 1/1/2015 │             │ Successful │ Rejected   │
        ├──────────┴─────────────┴────────────┼────────────┤
        │                               TOTAL │ $145.93    │
        └─────────────────────────────────────┴────────────┘
		`
		check := visualCheck(t, "TestMergeBoth-mixed-2", buf.String(), expected)
		if !check {
			t.Log(table.Debug())
		}
	})
}

// TestMergeBothBlock checks that cells merged across columns are merged down
// as one block, and only with cells covering the same columns.
func TestMergeBothBlock(t *testing.T) {
	var buf bytes.Buffer

	c := tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeBoth,
			},
		},
	}

	r := renderer.NewBlueprint(tw.Rendition{
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenRows: tw.On,
			},
		},
	})

	t.Run("block", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(c), tablewriter.WithRenderer(r))
		table.Header([]string{"Date", "Description", "Status"})
		table.Append([]string{"Holiday", "Holiday", "Closed"})
		table.Append([]string{"Holiday", "Holiday", "Open"})
		table.Append([]string{"1/2/2014", "Domain name", "Open"})
		table.Append([]string{"1/2/2014", "Hosting", "Paid"})
		table.Render()

		expected := `
        ┌──────────┬─────────────┬────────┐
        │   DATE   │ DESCRIPTION │ STATUS │
        ├──────────┴─────────────┼────────┤
        │ Holiday                │ Closed │
        │                        ├────────┤
        │                        │ Open   │
        ├──────────┬─────────────┤        │
        │ 1/2/2014 │ Domain name │        │
        │          ├─────────────┼────────┤
        │          │ Hosting     │ Paid   │
        └──────────┴─────────────┴────────┘
`
		if !visualCheck(t, "TestMergeBothBlock-block", buf.String(), expected) {
			t.Log(table.Debug())
		}
	})

	// The block wins over a covered column's own run of the same value:
	// the run above or below the block stays a cell of its own.
	t.Run("covered-column-run-above", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(c), tablewriter.WithRenderer(r))
		table.Header([]string{"Date", "Description", "Status"})
		table.Append([]string{"1/1/2014", "Holiday", "Closed"})
		table.Append([]string{"Holiday", "Holiday", "Open"})
		table.Append([]string{"Holiday", "Holiday", "Paid"})
		table.Render()

		expected := `
        ┌──────────┬─────────────┬────────┐
        │   DATE   │ DESCRIPTION │ STATUS │
        ├──────────┼─────────────┼────────┤
        │ 1/1/2014 │ Holiday     │ Closed │
        ├──────────┴─────────────┼────────┤
        │ Holiday                │ Open   │
        │                        ├────────┤
        │                        │ Paid   │
        └────────────────────────┴────────┘
`
		if !visualCheck(t, "TestMergeBothBlock-covered-column-run-above", buf.String(), expected) {
			t.Log(table.Debug())
		}
	})

	t.Run("covered-column-run-below", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(c), tablewriter.WithRenderer(r))
		table.Header([]string{"Date", "Description", "Status"})
		table.Append([]string{"Holiday", "Holiday", "Closed"})
		table.Append([]string{"Holiday", "Holiday", "Open"})
		table.Append([]string{"1/2/2014", "Holiday", "Open"})
		table.Append([]string{"1/3/2014", "Holiday", "Paid"})
		table.Render()

		expected := `
        ┌──────────┬─────────────┬────────┐
        │   DATE   │ DESCRIPTION │ STATUS │
        ├──────────┴─────────────┼────────┤
        │ Holiday                │ Closed │
        │                        ├────────┤
        │                        │ Open   │
        ├──────────┬─────────────┤        │
        │ 1/2/2014 │ Holiday     │        │
        ├──────────┤             ├────────┤
        │ 1/3/2014 │             │ Paid   │
        └──────────┴─────────────┴────────┘
`
		if !visualCheck(t, "TestMergeBothBlock-covered-column-run-below", buf.String(), expected) {
			t.Log(table.Debug())
		}
	})

	t.Run("different-widths", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(c), tablewriter.WithRenderer(r))
		table.Header([]string{"Date", "Description", "Status"})
		table.Append([]string{"Holiday", "Holiday", "Closed"})
		table.Append([]string{"Holiday", "Domain name", "Open"})
		table.Append([]string{"1/3/2014", "Hosting", "Paid"})
		table.Append([]string{"Holiday", "Holiday", "Closed"})
		table.Render()

		expected := `
        ┌──────────┬─────────────┬────────┐
        │   DATE   │ DESCRIPTION │ STATUS │
        ├──────────┴─────────────┼────────┤
        │ Holiday                │ Closed │
        ├──────────┬─────────────┼────────┤
        │ Holiday  │ Domain name │ Open   │
        ├──────────┼─────────────┼────────┤
        │ 1/3/2014 │ Hosting     │ Paid   │
        ├──────────┴─────────────┼────────┤
        │ Holiday                │ Closed │
        └────────────────────────┴────────┘
`
		if !visualCheck(t, "TestMergeBothBlock-different-widths", buf.String(), expected) {
			t.Log(table.Debug())
		}
	})
}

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

func TestMergeHierarchical(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHierarchical,
			},
		},
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Symbols: tw.NewSymbols(tw.StyleASCII),
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})),
	)
	table.Header([]string{"0", "1", "2", "3"})
	table.Append([]string{"A", "a", "c", "-"})
	table.Append([]string{"A", "b", "c", "-"})
	table.Append([]string{"A", "b", "d", "-"})
	table.Append([]string{"B", "b", "d", "-"})
	table.Render()

	expected := `
	+---+---+---+---+
	| 0 | 1 | 2 | 3 |
	+---+---+---+---+
	| A | a | c | - |
	|   +---+---+---+
	|   | b | c | - |
	|   |   +---+---+
	|   |   | d | - |
	+---+---+---+---+
	| B | b | d | - |
	+---+---+---+---+
`
	check := visualCheck(t, "MergeHierarchical", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

// TestMergeHierarchicalByColumnIndex verifies that hierarchical merging
// correctly respects the column index filter.
func TestMergeHierarchicalByColumnIndex(t *testing.T) {
	var buf bytes.Buffer

	data := [][]string{
		{"Engineering", "Backend", "API Team", "Alice"},
		{"Engineering", "Backend", "Database Team", "Bob"},
		{"Engineering", "Frontend", "UI Team", "Charlie"},
		{"Marketing", "Digital", "SEO Team", "Dave"},
		{"Marketing", "Digital", "Content Team", "Eve"},
		{"Marketing", "Brand", "PR Team", "Frank"},
	}

	// Use the new fluent builder to enable hierarchical merging for columns 0 and 1 only.
	b := tablewriter.NewConfigBuilder()
	b.Row().Merging().
		WithMode(tw.MergeHierarchical).
		ByColumnIndex([]int{0, 1}).
		Build()

	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(b.Build()),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})))

	table.Header([]string{"Department", "Division", "Team", "Lead"})
	table.Bulk(data)
	table.Render()

	// EXPECTED:
	// - Column 0 ("Department") SHOULD merge.
	// - Column 1 ("Division") SHOULD merge hierarchically (e.g., "Backend" and "Digital").
	// - Column 2 ("Team") should NOT merge because it's not in the index list.
	//   This will break the hierarchical chain for column 3.
	// - Column 3 ("Lead") should NOT merge.
	expected := `
		┌─────────────┬──────────┬───────────────┬─────────┐
		│ DEPARTMENT  │ DIVISION │     TEAM      │  LEAD   │
		├─────────────┼──────────┼───────────────┼─────────┤
		│ Engineering │ Backend  │ API Team      │ Alice   │
		│             │          ├───────────────┼─────────┤
		│             │          │ Database Team │ Bob     │
		│             ├──────────┼───────────────┼─────────┤
		│             │ Frontend │ UI Team       │ Charlie │
		├─────────────┼──────────┼───────────────┼─────────┤
		│ Marketing   │ Digital  │ SEO Team      │ Dave    │
		│             │          ├───────────────┼─────────┤
		│             │          │ Content Team  │ Eve     │
		│             ├──────────┼───────────────┼─────────┤
		│             │ Brand    │ PR Team       │ Frank   │
		└─────────────┴──────────┴───────────────┴─────────┘
`
	if !visualCheck(t, "MergeHierarchicalByColumnIndex", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMergeHierarchicalCombined(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
		Row: tw.CellConfig{
			Merging:   tw.CellMerging{Mode: tw.MergeHierarchical},
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
		},
		Footer: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
		},
		Debug: true,
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
		})),
	)

	data := [][]string{
		{"Engineering", "Backend", "API Team", "Alice"},
		{"Engineering", "Backend", "Database Team", "Bob"},
		{"Engineering", "Frontend", "UI Team", "Charlie"},
		{"Marketing", "Digital", "SEO Team", "Dave"},
		{"Marketing", "Digital", "Content Team", "Eve"},
	}

	table.Header([]string{"Department", "Division", "Team", "Lead"})
	table.Bulk(data)
	table.Footer([]string{"Total Teams", "5", "5", "5"})
	table.Render()

	expected := `
		┌─────────────┬──────────┬───────────────┬─────────┐
		│ DEPARTMENT  │ DIVISION │     TEAM      │  LEAD   │
		├─────────────┼──────────┼───────────────┼─────────┤
		│ Engineering │ Backend  │ API Team      │ Alice   │
		│             │          ├───────────────┼─────────┤
		│             │          │ Database Team │ Bob     │
		│             ├──────────┼───────────────┼─────────┤
		│             │ Frontend │ UI Team       │ Charlie │
		├─────────────┼──────────┼───────────────┼─────────┤
		│ Marketing   │ Digital  │ SEO Team      │ Dave    │
		│             │          ├───────────────┼─────────┤
		│             │          │ Content Team  │ Eve     │
		├─────────────┼──────────┴───────────────┴─────────┤
		│ Total Teams │ 5                                  │
		└─────────────┴────────────────────────────────────┘

`
	check := visualCheck(t, "MergeHierarchical", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

func TestMergeHierarchicalUnicode(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHierarchical,
			},
		},
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			// Symbols: tw.NewSymbols(tw.StyleRounded),
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})),
	)
	table.Header([]string{"0", "1", "2", "3"})
	table.Append([]string{"A", "a", "c", "-"})
	table.Append([]string{"A", "b", "c", "-"})
	table.Append([]string{"A", "b", "d", "-"})
	table.Append([]string{"B", "b", "d", "-"})
	table.Render()

	expected := `
        ┌───┬───┬───┬───┐
        │ 0 │ 1 │ 2 │ 3 │
        ├───┼───┼───┼───┤
        │ A │ a │ c │ - │
        │   ├───┼───┼───┤
        │   │ b │ c │ - │
        │   │   ├───┼───┤
        │   │   │ d │ - │
        ├───┼───┼───┼───┤
        │ B │ b │ d │ - │
        └───┴───┴───┴───┘
`
	check := visualCheck(t, "MergeHierarchicalUnicode", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

// A column that AutoHide hides is not in the table, so it does not stop the
// column after it from merging under the column before it.
func TestMergeHierarchicalAutoHide(t *testing.T) {
	tests := []struct {
		name     string
		header   []string
		rows     [][]string
		expected string
	}{
		{
			name:   "middle column hidden",
			header: []string{"Department", "Note", "Division", "Lead"},
			rows: [][]string{
				{"Engineering", "", "Backend", "Alice"},
				{"Engineering", "", "Backend", "Bob"},
				{"Engineering", "", "Frontend", "Charlie"},
			},
			expected: `
┌─────────────┬──────────┬─────────┐
│ DEPARTMENT  │ DIVISION │  LEAD   │
├─────────────┼──────────┼─────────┤
│ Engineering │ Backend  │ Alice   │
│             │          ├─────────┤
│             │          │ Bob     │
│             ├──────────┼─────────┤
│             │ Frontend │ Charlie │
└─────────────┴──────────┴─────────┘
`,
		},
		{
			name:   "first column hidden",
			header: []string{"Note", "Department", "Division", "Lead"},
			rows: [][]string{
				{"", "Engineering", "Backend", "Alice"},
				{"", "Engineering", "Backend", "Bob"},
				{"", "Engineering", "Frontend", "Charlie"},
			},
			expected: `
┌─────────────┬──────────┬─────────┐
│ DEPARTMENT  │ DIVISION │  LEAD   │
├─────────────┼──────────┼─────────┤
│ Engineering │ Backend  │ Alice   │
│             │          ├─────────┤
│             │          │ Bob     │
│             ├──────────┼─────────┤
│             │ Frontend │ Charlie │
└─────────────┴──────────┴─────────┘
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithConfig(tablewriter.Config{
					Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHierarchical}},
				}),
				tablewriter.WithAutoHide(tw.On),
				tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
					Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
				})),
			)
			table.Header(tt.header)
			table.Bulk(tt.rows)
			table.Render()

			if !visualCheck(t, "MergeHierarchicalAutoHide", buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

// ByColumnIndex limits vertical and hierarchical merges to the columns it
// lists. Horizontal merges did not read it and merged every column.
func TestMergeHorizontalByColumnIndex(t *testing.T) {
	visualCheck(t, "columns 0 and 1", horizontalMergeTable(t, tw.NewBoolMapper(0, 1), false), `
┌──────────────┬───────┬───────┐
│     TEAM     │ SCORE │ SCORE │
├──────────────┼───────┼───────┤
│ red          │ 7     │ 7     │
│ blue │ green │ 3     │ 4     │
├──────┴───────┼───────┼───────┤
│          all │    10 │    10 │
└──────────────┴───────┴───────┘
`)
}

// A listed column does not merge into one that is not listed.
func TestMergeHorizontalByColumnIndexStopsAtUnlistedColumn(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal, ByColumnIndex: tw.NewBoolMapper(0, 1)}},
	}))
	table.Append("same", "same", "same", "same")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "span ends at column 1", buf.String(), `
┌─────────────┬──────┬──────┐
│ same        │ same │ same │
└─────────────┴──────┴──────┘
`)
}

func TestMergeHorizontalByColumnIndexStreaming(t *testing.T) {
	visualCheck(t, "columns 0 and 1", horizontalMergeTable(t, tw.NewBoolMapper(0, 1), true), `
┌─────────────────┬─────────┬─────────┐
│      TEAM       │  SCORE  │  SCORE  │
├─────────────────┼─────────┼─────────┤
│ red             │ 7       │ 7       │
│ blue   │ green  │ 3       │ 4       │
├────────┴────────┼─────────┼─────────┤
│             all │      10 │      10 │
└─────────────────┴─────────┴─────────┘
`)
}

// Without ByColumnIndex, or with an empty one, every column merges as before.
func TestMergeHorizontalWithoutColumnIndex(t *testing.T) {
	want := `
┌──────────────┬───────────────┐
│     TEAM     │     SCORE     │
├──────────────┼───────────────┤
│ red          │ 7             │
│ blue │ green │ 3     │ 4     │
├──────┴───────┼───────┴───────┤
│          all │            10 │
└──────────────┴───────────────┘
`
	visualCheck(t, "nil", horizontalMergeTable(t, nil, false), want)
	visualCheck(t, "empty", horizontalMergeTable(t, tw.NewMapper[int, bool](), false), want)
}

// Cells whose lines differ only in where they break must not be merged.
func TestMergeMultiLineCellsWithDifferentBreaks(t *testing.T) {
	tests := []struct {
		name     string
		mode     int
		rows     [][]string
		expected string
	}{
		{
			name: "Horizontal",
			mode: tw.MergeHorizontal,
			rows: [][]string{{"ab\nc", "a\nbc"}},
			expected: `
	┌────┬────┐
	│ A  │ B  │
	├────┼────┤
	│ ab │ a  │
	│ c  │ bc │
	└────┴────┘
`,
		},
		{
			name: "Vertical",
			mode: tw.MergeVertical,
			rows: [][]string{{"ab\nc", "1"}, {"a\nbc", "2"}},
			expected: `
	┌────┬───┐
	│ A  │ B │
	├────┼───┤
	│ ab │ 1 │
	│ c  │   │
	│ a  │ 2 │
	│ bc │   │
	└────┴───┘
`,
		},
		{
			name: "Hierarchical",
			mode: tw.MergeHierarchical,
			rows: [][]string{{"ab\nc", "1"}, {"a\nbc", "2"}},
			expected: `
	┌────┬───┐
	│ A  │ B │
	├────┼───┤
	│ ab │ 1 │
	│ c  │   │
	│ a  │ 2 │
	│ bc │   │
	└────┴───┘
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{
					Merging: tw.CellMerging{Mode: tt.mode},
				},
			}))
			table.Header([]string{"A", "B"})
			table.Bulk(tt.rows)
			table.Render()

			if !visualCheck(t, "MergeMultiLineCellsWithDifferentBreaks"+tt.name, buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

// TestMergeVerticalByColumnIndex verifies that vertical merging
// only applies to the columns specified by the new API.
func TestMergeVerticalByColumnIndex(t *testing.T) {
	var buf bytes.Buffer

	// Data where columns 0, 1, and 3 have duplicates that could be merged.
	data := [][]string{
		{"A", "The Good", "500", "OK"},
		{"A", "The Bad", "288", "OK"},
		{"B", "The Ugly", "120", "FAIL"},
		{"B", "The Ugly", "200", "FAIL"},
		{"B", "The Ugly", "300", "OK"},
	}

	// Use the new fluent builder to configure column-specific merging.
	b := tablewriter.NewConfigBuilder()
	b.Row().Merging().
		WithMode(tw.MergeVertical). // Enable Vertical Merging
		ByColumnIndex([]int{0, 3}). // ONLY apply it to column 0 and 3
		Build()

	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(b.Build()),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})))

	table.Header([]string{"Name", "Sign", "Rating", "Status"})
	table.Bulk(data)
	table.Render()

	// EXPECTED:
	// - Column 0 ("Name") SHOULD be merged.
	// - Column 1 ("Sign") should NOT be merged, even though "The Ugly" repeats.
	// - Column 3 ("Status") SHOULD be merged.
	expected := `
			┌──────┬──────────┬────────┬────────┐
			│ NAME │   SIGN   │ RATING │ STATUS │
			├──────┼──────────┼────────┼────────┤
			│ A    │ The Good │ 500    │ OK     │
			│      ├──────────┼────────┤        │
			│      │ The Bad  │ 288    │        │
			├──────┼──────────┼────────┼────────┤
			│ B    │ The Ugly │ 120    │ FAIL   │
			│      ├──────────┼────────┤        │
			│      │ The Ugly │ 200    │        │
			│      ├──────────┼────────┼────────┤
			│      │ The Ugly │ 300    │ OK     │
			└──────┴──────────┴────────┴────────┘
`

	if !visualCheck(t, "MergeVerticalByColumnIndex", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMergeWithMultipleLines(t *testing.T) {
	var buf bytes.Buffer

	data := [][]string{
		{"Module", "Description", "Version", "Status"},
		{"core\nutils", "Utility\nfunctions", "v1.0.0", "stable"},
		{"core\nutils", "Helper\nroutines", "v1.1.0", "beta"},
		{"web\nserver", "HTTP\nserver", "v2.0.0", "stable"},
		{"web\nserver", "", "v2.1.0", "testing"},
		{"db\nclient", "Database\naccess", "v3.0.0", ""},
	}

	t.Run("Horizontal", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Merging: tw.CellMerging{
					Mode: tw.MergeHorizontal,
				},
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignLeft, tw.AlignLeft, tw.AlignLeft}},
			},
		}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})))
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
┌────────┬─────────────┬─────────┬─────────┐
│ MODULE │ DESCRIPTION │ VERSION │ STATUS  │
├────────┼─────────────┼─────────┼─────────┤
│ core   │ Utility     │ v1.0.0  │ stable  │
│ utils  │ functions   │         │         │
├────────┼─────────────┼─────────┼─────────┤
│ core   │ Helper      │ v1.1.0  │ beta    │
│ utils  │ routines    │         │         │
├────────┼─────────────┼─────────┼─────────┤
│ web    │ HTTP        │ v2.0.0  │ stable  │
│ server │ server      │         │         │
├────────┼─────────────┼─────────┼─────────┤
│ web    │             │ v2.1.0  │ testing │
│ server │             │         │         │
├────────┼─────────────┼─────────┼─────────┤
│ db     │ Database    │ v3.0.0  │         │
│ client │ access      │         │         │
└────────┴─────────────┴─────────┴─────────┘
`
		// t.Log("====== LOG", table.Logger().Enabled())
		if !visualCheck(t, "Horizontal", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("Vertical", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Merging: tw.CellMerging{
					Mode: tw.MergeVertical,
				},
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignLeft, tw.AlignLeft, tw.AlignLeft}},
			},
			Debug: true,
		}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})))
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
┌────────┬─────────────┬─────────┬─────────┐
│ MODULE │ DESCRIPTION │ VERSION │ STATUS  │
├────────┼─────────────┼─────────┼─────────┤
│ core   │ Utility     │ v1.0.0  │ stable  │
│ utils  │ functions   │         │         │
│        ├─────────────┼─────────┼─────────┤
│        │ Helper      │ v1.1.0  │ beta    │
│        │ routines    │         │         │
├────────┼─────────────┼─────────┼─────────┤
│ web    │ HTTP        │ v2.0.0  │ stable  │
│ server │ server      │         │         │
│        ├─────────────┼─────────┼─────────┤
│        │             │ v2.1.0  │ testing │
├────────┼─────────────┼─────────┼─────────┤
│ db     │ Database    │ v3.0.0  │         │
│ client │ access      │         │         │
└────────┴─────────────┴─────────┴─────────┘
`
		if !visualCheck(t, "Vertical", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("Hierarch", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Merging: tw.CellMerging{
					Mode: tw.MergeHierarchical,
				},
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignLeft, tw.AlignLeft, tw.AlignLeft}},
			},
		}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})))
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
        ┌────────┬─────────────┬─────────┬─────────┐
        │ MODULE │ DESCRIPTION │ VERSION │ STATUS  │
        ├────────┼─────────────┼─────────┼─────────┤
        │ core   │ Utility     │ v1.0.0  │ stable  │
        │ utils  │ functions   │         │         │
        │        ├─────────────┼─────────┼─────────┤
        │        │ Helper      │ v1.1.0  │ beta    │
        │        │ routines    │         │         │
        ├────────┼─────────────┼─────────┼─────────┤
        │ web    │ HTTP        │ v2.0.0  │ stable  │
        │ server │ server      │         │         │
        │        ├─────────────┼─────────┼─────────┤
        │        │             │ v2.1.0  │ testing │
        ├────────┼─────────────┼─────────┼─────────┤
        │ db     │ Database    │ v3.0.0  │         │
        │ client │ access      │         │         │
        └────────┴─────────────┴─────────┴─────────┘
`
		if !visualCheck(t, "Hierarch", buf.String(), expected) {
			// t.Error(table.Debug())
		}
	})
}

func TestMergeWithPadding(t *testing.T) {
	var buf bytes.Buffer

	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeBoth,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignLeft}},
		},
		Footer: tw.CellConfig{
			Padding: tw.CellPadding{
				Global:    tw.Padding{Left: "*", Right: "*", Top: "", Bottom: ""},
				PerColumn: []tw.Padding{{}, {}, {Bottom: "^"}, {Bottom: "."}},
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignLeft}},
		},
	}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		// Symbols: tw.NewSymbols(tw.StyleASCII),
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenRows: tw.On,
			},
		},
	})))

	table.Header([]string{"Date", "Description", "Status", "Conclusion"})
	table.Append([]string{"1/1/2014", "Domain name", "Successful", "Successful"})
	table.Append([]string{"1/1/2014", "Domain name", "Pending", "Waiting"})
	table.Append([]string{"1/1/2014", "Domain name", "Successful", "Rejected"})
	table.Append([]string{"", "", "TOTAL", "$145.93"})
	table.Render()

	expected := `
	┌──────────┬─────────────┬────────────┬────────────┐
	│   DATE   │ DESCRIPTION │   STATUS   │ CONCLUSION │
	├──────────┼─────────────┼────────────┴────────────┤
	│ 1/1/2014 │ Domain name │              Successful │
	│          │             ├────────────┬────────────┤
	│          │             │    Pending │ Waiting    │
	│          │             ├────────────┼────────────┤
	│          │             │ Successful │ Rejected   │
	├──────────┼─────────────┼────────────┼────────────┤
	│          │             │      TOTAL │ $145.93    │
	│          │             │^^^^^^^^^^^^│............│
	└──────────┴─────────────┴────────────┴────────────┘
`
	visualCheck(t, "MergeWithPadding", buf.String(), expected)
}

// CellMerging.Mode must work however the section config reaches the table, not
// only through WithConfig, which copies it to the deprecated field.
func TestMergingModeSetOnSectionConfig(t *testing.T) {
	section := tw.CellConfig{
		Merging: tw.CellMerging{Mode: tw.MergeBoth},
		Padding: tw.CellPadding{Global: tw.Padding{Left: tw.Space, Right: tw.Space}},
	}

	sectionOptions := []tablewriter.Option{
		tablewriter.WithHeaderConfig(section),
		tablewriter.WithRowConfig(section),
		tablewriter.WithFooterConfig(section),
	}
	configure := func(table *tablewriter.Table) {
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Header = section
			cfg.Row = section
			cfg.Footer = section
		})
	}
	fill := func(t *testing.T, table *tablewriter.Table) {
		t.Helper()
		table.Header("Name", "Score", "Score")
		for _, row := range [][]string{{"Ann", "9", "9"}, {"Ann", "7", "8"}} {
			if err := table.Append(row); err != nil {
				t.Fatal(err)
			}
		}
		table.Footer("Total", "31", "31")
	}

	const batch = `
┌───────┬───────────────┐
│ NAME  │     SCORE     │
├───────┼───────────────┤
│ Ann   │ 9             │
│       │ 7     │ 8     │
├───────┼───────┴───────┤
│ Total │            31 │
└───────┴───────────────┘
`

	t.Run("section options", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, sectionOptions...)
		fill(t, table)
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		visualCheck(t, t.Name(), buf.String(), batch)
	})

	t.Run("configure", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		configure(table)
		fill(t, table)
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		visualCheck(t, t.Name(), buf.String(), batch)
	})

	// Streaming has no vertical merges, so "Ann" repeats.
	t.Run("streaming", func(t *testing.T) {
		var buf bytes.Buffer
		options := append([]tablewriter.Option{
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
			tablewriter.WithColumnWidths(tw.Mapper[int, int]{0: 7, 1: 7, 2: 7}),
		}, sectionOptions...)
		table := tablewriter.NewTable(&buf, options...)
		if err := table.Start(); err != nil {
			t.Fatal(err)
		}
		fill(t, table)
		if err := table.Close(); err != nil {
			t.Fatal(err)
		}
		visualCheck(t, t.Name(), buf.String(), `
┌───────┬───────────────┐
│ NAME  │     SCORE     │
├───────┼───────────────┤
│ Ann   │ 9             │
│ Ann   │ 7     │ 8     │
├───────┼───────┴───────┤
│ Total │            31 │
└───────┴───────────────┘
`)
	})
}

func TestVerticalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeVertical,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignRight}},
		},
	}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenRows: tw.Off,
			},
		},
	})),
	)
	table.Header([]string{"Name", "Sign", "Rating"})
	table.Append([]string{"A", "The Good", "500"})
	table.Append([]string{"A", "The Very very Bad Man", "288"})
	table.Append([]string{"B", "", "120"})
	table.Append([]string{"B", "", "200"})
	table.Render()

	expected := `
	┌──────┬───────────────────────┬────────┐
	│ NAME │         SIGN          │ RATING │
	├──────┼───────────────────────┼────────┤
	│ A    │ The Good              │    500 │
	│      │ The Very very Bad Man │    288 │
	│ B    │                       │    120 │
	│      │                       │    200 │
	└──────┴───────────────────────┴────────┘
`

	if !visualCheck(t, "VerticalMerge", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestVerticalMergeLines(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeVertical,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignRight}},
		},
	}), tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
		// Symbols: tw.NewSymbols(tw.StyleMerger),
		Settings: tw.Settings{
			Separators: tw.Separators{
				BetweenRows: tw.On,
			},
		},
	})))
	table.Header([]string{"Name", "Sign", "Rating"})
	table.Append([]string{"A", "The Good", "500"})
	table.Append([]string{"A", "The Very very Bad Man", "288"})
	table.Append([]string{"B", "C", "120"})
	table.Append([]string{"B", "C", "200"})
	table.Render()

	expected := `
       ┌──────┬───────────────────────┬────────┐
       │ NAME │         SIGN          │ RATING │
       ├──────┼───────────────────────┼────────┤
       │ A    │ The Good              │    500 │
       │      ├───────────────────────┼────────┤
       │      │ The Very very Bad Man │    288 │
       ├──────┼───────────────────────┼────────┤
       │ B    │ C                     │    120 │
       │      │                       ├────────┤
       │      │                       │    200 │
       └──────┴───────────────────────┴────────┘
`

	if !visualCheck(t, "VerticalMergeLines", buf.String(), expected) {
		t.Error(table.Debug())
	}
}
