package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestCompactHeaderMergeWidths(t *testing.T) {
	tests := []struct {
		name           string
		header         []string
		rows           [][]string
		byCol          tw.Mapper[int, bool]
		colWidths      tw.Mapper[int, int]
		cfgWidths      tw.Mapper[int, int]
		autoHide       bool
		headerWrapNone bool
		noAutoFormat   bool
		extraOpts      []tablewriter.Option
		expected       string
	}{
		{
			name:   "trailing partial merge",
			header: []string{"ID", "Sales Performance Report", "Sales Performance Report"},
			rows:   [][]string{{"1", "10", "20"}},
			expected: `
┌────┬──────────────────────────┐
│ ID │ SALES PERFORMANCE REPORT │
├────┼─────────────┬────────────┤
│ 1  │ 10          │ 20         │
└────┴─────────────┴────────────┘
`,
		},
		{
			name:   "leading partial merge",
			header: []string{"Sales Performance Report", "Sales Performance Report", "Total"},
			rows:   [][]string{{"10", "20", "30"}},
			expected: `
┌──────────────────────────┬───────┐
│ SALES PERFORMANCE REPORT │ TOTAL │
├─────────────┬────────────┼───────┤
│ 10          │ 20         │ 30    │
└─────────────┴────────────┴───────┘
`,
		},
		{
			name:   "multiple merged header groups",
			header: []string{"Group Alpha", "Group Alpha", "Group Beta", "Group Beta"},
			rows:   [][]string{{"1", "2", "3", "4"}},
			expected: `
┌─────────────┬────────────┐
│ GROUP ALPHA │ GROUP BETA │
├──────┬──────┼──────┬─────┤
│ 1    │ 2    │ 3    │ 4   │
└──────┴──────┴──────┴─────┘
`,
		},
		{
			name:         "multiline merged header uses widest line",
			header:       []string{"First Line\nSecond Line", "First Line\nSecond Line"},
			rows:         [][]string{{"a", "b"}},
			noAutoFormat: true,
			expected: `
┌─────────────┐
│ First Line  │
│ Second Line │
├──────┬──────┤
│ a    │ b    │
└──────┴──────┘
`,
		},
		{
			name:   "respects Header.Merging.ByColumnIndex",
			header: []string{"Region Summary", "Region Summary", "Long Unmerged", "Long Unmerged"},
			rows:   [][]string{{"a", "b", "1", "2"}},
			byCol:  tw.NewBoolMapper(0, 1),
			expected: `
┌────────────────┬───────────────┬───────────────┐
│ REGION SUMMARY │ LONG UNMERGED │ LONG UNMERGED │
├────────┬───────┼───────────────┼───────────────┤
│ a      │ b     │ 1             │ 2             │
└────────┴───────┴───────────────┴───────────────┘
`,
		},
		{
			name:           "keeps fixed column width and expands unfixed sibling",
			header:         []string{"ID", "Long Merged Title", "Long Merged Title"},
			rows:           [][]string{{"1", "a", "b"}},
			colWidths:      tw.Mapper[int, int]{1: 4},
			headerWrapNone: true,
			expected: `
┌────┬───────────────────┐
│ ID │ LONG MERGED TITLE │
├────┼────┬──────────────┤
│ 1  │ a  │ b            │
└────┴────┴──────────────┘
`,
		},
		{
			name:           "all columns in span fixed preserves fixed widths",
			header:         []string{"ID", "Long Merged Title", "Long Merged Title"},
			rows:           [][]string{{"1", "a", "b"}},
			colWidths:      tw.Mapper[int, int]{1: 4, 2: 4},
			headerWrapNone: true,
			expected: `
┌────┬─────────┐
│ ID │ LONG ME │
├────┼────┬────┤
│ 1  │ a  │ b  │
└────┴────┴────┘
`,
		},
		{
			name:           "negative WithConfig PerColumn width is treated as unfixed",
			header:         []string{"ID", "Long Merged Title", "Long Merged Title"},
			rows:           [][]string{{"1", "a", "b"}},
			cfgWidths:      tw.Mapper[int, int]{1: -5},
			headerWrapNone: true,
			expected: `
┌────┬───────────────────┐
│ ID │ LONG MERGED TITLE │
├────┼─────────┬─────────┤
│ 1  │ a       │ b       │
└────┴─────────┴─────────┘
`,
		},
		{
			name:     "AutoHide interior hidden column distributes evenly across visible columns",
			header:   []string{"ID", "Sales Report", "Sales Report", "Sales Report"},
			rows:     [][]string{{"1", "a", "", "b"}},
			autoHide: true,
			expected: `
┌────┬──────────────┐
│ ID │ SALES REPORT │
├────┼───────┬──────┤
│ 1  │ a     │ b    │
└────┴───────┴──────┘
`,
		},
		{
			name:   "disabled separators and disabled padding",
			header: []string{"ID", "Long Title", "Long Title"},
			rows:   [][]string{{"1", "a", "b"}},
			extraOpts: []tablewriter.Option{
				tablewriter.WithPadding(tw.PaddingNone),
				tablewriter.WithRendition(tw.Rendition{
					Borders: tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On},
					Settings: tw.Settings{
						Separators: tw.Separators{BetweenColumns: tw.Off},
					},
				}),
			},
			expected: `
┌────────────┐
│IDLONG TITLE│
├────────────┤
│1 a    b    │
└────────────┘
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			cfg := tablewriter.Config{
				Header: tw.CellConfig{
					Merging: tw.CellMerging{
						Mode:          tw.MergeHorizontal,
						ByColumnIndex: tc.byCol,
					},
				},
				Behavior: tw.Behavior{
					Compact: tw.Compact{Merge: tw.On},
				},
			}
			if tc.autoHide {
				cfg.Behavior.AutoHide = tw.On
			}
			if tc.cfgWidths != nil {
				cfg.Widths.PerColumn = tc.cfgWidths
			}
			opts := []tablewriter.Option{tablewriter.WithConfig(cfg)}
			if tc.headerWrapNone {
				opts = append(opts, tablewriter.WithHeaderAutoWrap(tw.WrapNone))
			}
			if tc.noAutoFormat {
				opts = append(opts, tablewriter.WithHeaderAutoFormat(tw.Off))
			}
			if tc.colWidths != nil {
				opts = append(opts, tablewriter.WithColumnWidths(tc.colWidths))
			}
			opts = append(opts, tc.extraOpts...)

			table := tablewriter.NewTable(&buf, opts...)
			table.Header(tc.header)
			for _, row := range tc.rows {
				if err := table.Append(row); err != nil {
					t.Fatal(err)
				}
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}

			if !visualCheck(t, tc.name, buf.String(), tc.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

func TestCompactHeaderMergeBorderNoneAndPaddingNone(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
			},
			Behavior: tw.Behavior{
				Compact: tw.Compact{Merge: tw.On},
			},
		}),
		tablewriter.WithPadding(tw.PaddingNone),
		tablewriter.WithRendition(tw.Rendition{
			Borders: tw.BorderNone,
			Settings: tw.Settings{
				Lines:      tw.Lines{ShowTop: tw.Off, ShowBottom: tw.Off, ShowHeaderLine: tw.Off, ShowFooterLine: tw.Off},
				Separators: tw.Separators{BetweenColumns: tw.Off},
			},
		}),
	)
	table.Header("ID", "Long Title", "Long Title")
	if err := table.Append("1", "a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	got := buf.String()
	want := "IDLONG TITLE\n1 a    b    \n"
	if got != want {
		t.Fatalf("unexpected borderless output:\ngot:\n%q\nwant:\n%q", got, want)
	}
	for _, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
		if len(line) != 12 {
			t.Fatalf("expected line width 12, got %d in %q", len(line), line)
		}
	}
}

func TestCompactHeaderMergeMarkdownEscaping(t *testing.T) {
	tests := []struct {
		name     string
		autoHide bool
		row      []string
		expected string
	}{
		{
			name: "all columns visible",
			row:  []string{"1", "x", "y"},
			expected: `
| ID | A \| B REPORT |
|:---|:--------------|
| 1  | x     | y     |
`,
		},
		{
			name:     "AutoHide trailing hidden column",
			autoHide: true,
			row:      []string{"1", "x", ""},
			expected: `
| ID | A \| B REPORT |
|:---|:--------------|
| 1  | x             |
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			cfg := tablewriter.Config{
				Header: tw.CellConfig{
					Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
				},
				Behavior: tw.Behavior{
					Compact: tw.Compact{Merge: tw.On},
				},
			}
			if tc.autoHide {
				cfg.Behavior.AutoHide = tw.On
			}
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewMarkdown()),
				tablewriter.WithConfig(cfg),
			)
			table.Header("ID", "A | B Report", "A | B Report")
			if err := table.Append(tc.row); err != nil {
				t.Fatal(err)
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}

			if !visualCheck(t, tc.name, buf.String(), tc.expected) {
				t.Error(table.Debug())
			}
		})
	}
}
