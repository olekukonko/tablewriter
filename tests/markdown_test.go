package tests

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestMarkdownAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignRight, tw.AlignRight, tw.AlignCenter}},
			},
		}),
	)
	table.Header([]string{"Name", "Age", "City", "Status"})
	table.Append([]string{"Alice", "25", "New York", "OK"})
	table.Append([]string{"Bob", "30", "Boston", "ERROR"})
	table.Render()

	expected := `
| NAME  | AGE |     CITY | STATUS |
|:------|:----|:---------|:-------|
| Alice | 25  | New York | OK     |
| Bob   | 30  | Boston   | ERROR  |
`
	if !visualCheck(t, "MarkdownAlignment", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownAlignmentNone(t *testing.T) {
	t.Run("AlignNone", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()))
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Header.Alignment.PerColumn = []tw.Align{tw.AlignNone}
			cfg.Row.Alignment.PerColumn = []tw.Align{tw.AlignNone}
			cfg.Debug = true
		})
		table.Header([]string{"Header"})
		table.Append([]string{"Data"})
		table.Render()

		expected := `
| HEADER |
|:------:|
|  Data  |
`
		if !visualCheck(t, "AlignNone", buf.String(), expected) {
			t.Fatal(table.Debug())
		}
	})
}

func TestMarkdownAllColumnsHidden(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()), tablewriter.WithAutoHide(tw.On))
	table.Header("Name", "Qty")
	table.Append("", "")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Errorf("all columns hidden, got %q", buf.String())
	}
}

func TestMarkdownAsymmetricWidePadding(t *testing.T) {
	tests := []struct {
		name     string
		padding  tw.Padding
		align    tw.Align
		expected string
	}{
		{
			name:    "wide-left/left",
			padding: tw.Padding{Left: "界", Right: " "},
			align:   tw.AlignLeft,
			expected: `
|界ITEM   |界COUNT |
|:--------|:-------|
|界Tea    |界42    |
|界Coffee |界5     |
|界Total  |界47    |
`,
		},
		{
			name:    "wide-left/center",
			padding: tw.Padding{Left: "界", Right: " "},
			align:   tw.AlignCenter,
			expected: `
|界ITEM   |界COUNT |
|:-------:|:------:|
|界 Tea   |界 42   |
|界Coffee |界 5    |
|界Total  |界 47   |
`,
		},
		{
			name:    "wide-left/right",
			padding: tw.Padding{Left: "界", Right: " "},
			align:   tw.AlignRight,
			expected: `
|界界ITEM |界COUNT |
|--------:|-------:|
|界界 Tea |界界 42 |
|界Coffee |界界界5 |
|界 Total |界界 47 |
`,
		},
		{
			name:    "wide-right/left",
			padding: tw.Padding{Left: " ", Right: "界"},
			align:   tw.AlignLeft,
			expected: `
| ITEM界界| COUNT界|
|:--------|:-------|
| Tea界界 | 42界界 |
| Coffee界| 5界界界|
| Total界 | 47界界 |
`,
		},
		{
			name:    "wide-right/center",
			padding: tw.Padding{Left: " ", Right: "界"},
			align:   tw.AlignCenter,
			expected: `
|  ITEM界 | COUNT界|
|:-------:|:------:|
|   Tea界 |   42界 |
| Coffee界|   5界界|
|  Total界|   47界 |
`,
		},
		{
			name:    "wide-right/right",
			padding: tw.Padding{Left: " ", Right: "界"},
			align:   tw.AlignRight,
			expected: `
|   ITEM界| COUNT界|
|--------:|-------:|
|    Tea界|    42界|
| Coffee界|     5界|
|  Total界|    47界|
`,
		},
	}

	wantRows := [][]string{{"ITEM", "COUNT"}, nil, {"Tea", "42"}, {"Coffee", "5"}, {"Total", "47"}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewMarkdown()),
				tablewriter.WithHeaderAlignment(tc.align),
				tablewriter.WithRowAlignment(tc.align),
				tablewriter.WithFooterAlignmentConfig(tw.CellAlignment{Global: tc.align}),
				tablewriter.WithPadding(tc.padding),
			)
			table.Header("Item", "Count")
			if err := table.Append("Tea", "42"); err != nil {
				t.Fatal(err)
			}
			if err := table.Append("Coffee", "5"); err != nil {
				t.Fatal(err)
			}
			table.Footer("Total", "47")
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}

			if !visualCheck(t, tc.name, buf.String(), tc.expected) {
				t.Error(table.Debug())
			}

			lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
			if len(lines) != len(wantRows) {
				t.Fatalf("got %d lines, want %d:\n%s", len(lines), len(wantRows), buf.String())
			}
			width := twwidth.Width(lines[1])
			for i, line := range lines {
				for _, value := range wantRows[i] {
					if !strings.Contains(line, value) {
						t.Errorf("line %d lost cell %q: %s", i+1, value, line)
					}
				}
				if got := twwidth.Width(line); got != width {
					t.Errorf("line %d has display width %d, want %d: %s", i+1, got, width, line)
				}
			}
		})
	}
}

func TestMarkdownAutoHide(t *testing.T) {
	for _, tt := range []struct {
		name   string
		header []string
		row    []string
		footer []string
	}{
		{"first", []string{"Note", "Name", "Qty"}, []string{"", "apple", "3"}, []string{"", "Total", "3"}},
		{"middle", []string{"Name", "Note", "Qty"}, []string{"apple", "", "3"}, []string{"Total", "", "3"}},
		{"last", []string{"Name", "Qty", "Note"}, []string{"apple", "3", ""}, []string{"Total", "3", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()), tablewriter.WithAutoHide(tw.On))
			table.Header(tt.header)
			table.Append(tt.row)
			table.Footer(tt.footer)
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}

			expected := `
| NAME  | QTY |
|:------|:----|
| apple | 3   |
| Total | 3   |
`
			if !visualCheck(t, "MarkdownAutoHide", buf.String(), expected) {
				t.Error(table.Debug())
			}
		})
	}
}

func TestMarkdownBasicTable(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
| NAME  | AGE |   CITY   |
|:------|:----|:---------|
| Alice | 25  | New York |
| Bob   | 30  | Boston   |
`
	if !visualCheck(t, "MarkdownBasicTable", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownBorderlessHiddenColumns(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		option            tablewriter.Option
	}{
		{"auto hide", "SKU,Tag,Note\nA12,,\n,,\nB34,,\n", "| SKU \n|:----\n| A12 \n|     |\n| B34 \n", tablewriter.WithAutoHide(tw.On)},
		{"zero widths", "Tag,SKU,Note\na,A12,x\nb,,y\nc,B34,z\n", " TAG | SKU | NOTE \n:--|:----|:--\n a | A12 | x \n b |     | y \n c | B34 | z \n", tablewriter.WithColumnWidths(tw.Mapper[int, int]{0: 0, 2: 0})},
		{"original single column", "SKU\nA12\nB34\n", " SKU \n:----\n A12 \n B34 \n", tablewriter.WithAutoHide(tw.On)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table, err := tablewriter.NewCSVReader(&buf, csv.NewReader(strings.NewReader(tc.input)), true,
				tablewriter.WithRenderer(renderer.NewMarkdown(tw.Rendition{Borders: tw.Border{Left: tw.Off, Right: tw.Off}})), tc.option)
			if err != nil {
				t.Fatal(err)
			}
			if err = table.Render(); err != nil {
				t.Fatal(err)
			}
			if got := buf.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMarkdownCenterAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignCenter},
			},
			Row: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignCenter},
			},
		}),
	)
	table.Header([]string{"Name", "Age"})
	table.Append([]string{"Alice", "25"})
	table.Render()

	expected := `
| NAME  | AGE |
|:-----:|:---:|
| Alice | 25  |
`
	if !visualCheck(t, "TestMarkdownCenterAlignment", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownCustomPadding(t *testing.T) {
	var buf bytes.Buffer
	c := tablewriter.Config{
		Header: tw.CellConfig{
			Padding: tw.CellPadding{
				Global: tw.Padding{Left: "*", Right: "*", Top: "", Bottom: ""},
			},
		},
		Row: tw.CellConfig{
			Padding: tw.CellPadding{
				Global: tw.Padding{Left: ">", Right: "<", Top: "", Bottom: ""},
			},
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
		},
	}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(c),
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
|*NAME**|*AGE*|***CITY***|
|:------|:----|:---------|
|>Alice<|>25<<|>New York<|
|>Bob<<<|>30<<|>Boston<<<|
`
	if !visualCheck(t, "MarkdownCustomPadding", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownEmptyTable(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Render()

	expected := ""
	if !visualCheck(t, "MarkdownEmptyTable", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownEscapedPipesWidenColumn(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Flag", "a|b|c"})
	table.Append([]string{"--mode", "fast|slow|auto"})
	table.Append([]string{"--sep", "fast-slow-auto"})
	table.Render()

	expected := `
|  FLAG  |     A\|B\|C      |
|:-------|:-----------------|
| --mode | fast\|slow\|auto |
| --sep  | fast-slow-auto   |
`
	if !visualCheck(t, "MarkdownEscapedPipesWidenColumn", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownStreamEscapedPipesWidenColumn(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := table.Start(); err != nil {
		t.Fatal(err)
	}
	table.Header("rain|rain|rain|rain", "university town")
	if err := table.Append("Four seasons", "Portsmouth"); err != nil {
		t.Fatal(err)
	}
	if err := table.Close(); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], `RAIN\|RAIN\|RAIN\|RAIN`) {
		t.Fatalf("unexpected Markdown output:\n%s", buf.String())
	}
	for _, line := range lines[1:] {
		if twwidth.Width(line) != twwidth.Width(lines[0]) {
			t.Fatalf("streamed lines have different widths:\n%s", buf.String())
		}
	}
}

func TestMarkdownEscapesPipes(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Flag", "Values"})
	table.Append([]string{"--mode", "fast|slow"})
	table.Append([]string{"--sep", `a\|b`})
	table.Append([]string{"--even", `a\\|b`})
	table.Append([]string{"--odd", `a\\\|b`})
	table.Append([]string{"--level", "one of 1, 2 or 3"})
	table.Footer([]string{"Total", "x|y"})
	table.Render()

	expected := `
|  FLAG   |      VALUES      |
|:--------|:-----------------|
| --mode  | fast\|slow       |
| --sep   | a\|b             |
| --even  | a\\\|b           |
| --odd   | a\\\|b           |
| --level | one of 1, 2 or 3 |
| Total   | x\|y             |
`
	if !visualCheck(t, "MarkdownEscapesPipes", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownExplicitZeroWidth(t *testing.T) {
	for _, tc := range []struct {
		name     string
		autoHide tw.State
		stream   bool
	}{
		{"batch", tw.Off, false},
		{"batch with auto-hide", tw.On, false},
		{"stream with auto-hide", tw.On, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewMarkdown()),
				tablewriter.WithColumnWidths(tw.Mapper[int, int]{1: 0}),
				tablewriter.WithAutoHide(tc.autoHide),
				tablewriter.WithStreaming(tw.StreamConfig{Enable: tc.stream}),
			)
			finish := table.Render
			if tc.stream {
				if err := table.Start(); err != nil {
					t.Fatal(err)
				}
				finish = table.Close
			}
			table.Header("SKU", "Tag", "Qty", "Notes")
			if err := table.Append("A12", "label", "2", ""); err != nil {
				t.Fatal(err)
			}
			if err := finish(); err != nil {
				t.Fatal(err)
			}
			got := buf.String()
			if !strings.Contains(got, "| TAG |") || !strings.Contains(got, "| label |") {
				t.Errorf("explicit zero width lost a visible column: %q", got)
			}
			wantNotes := tc.stream || tc.autoHide.Disabled()
			if strings.Contains(got, "NOTES") != wantNotes {
				t.Errorf("expected Notes visibility %t, got %q", wantNotes, got)
			}
		})
	}
}

func TestMarkdownHeaderOnlyTable(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Name", "Age", "City"})
	// No Append, no Footer - just headers
	table.Render()

	expected := `
	| NAME | AGE | CITY |
	|:----:|:---:|:----:|
`
	if !visualCheck(t, "MarkdownHeaderOnlyTable", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownHiddenMergeStart(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
		tablewriter.WithAutoHide(tw.On),
		tablewriter.WithAlignment(tw.Alignment{tw.AlignLeft, tw.AlignRight, tw.AlignLeft}),
	)
	table.Header("Group", "Group", "Qty")
	table.Append("", "apple", "3")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	expected := `
| GROUP | QTY |
|------:|:----|
| apple | 3   |
`
	if !visualCheck(t, "MarkdownHiddenMergeStart", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownHorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	c := tablewriter.Config{
		Header: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
		},
		Row: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
		},
	}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(c),
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Merged", "Merged", "Normal"})
	table.Append([]string{"Same", "Same", "Unique"})
	table.Render()

	expected := `
|     MERGED      | NORMAL |
|:----------------|:-------|
| Same            | Unique |
`
	if !visualCheck(t, "MarkdownHorizontalMerge", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestMarkdownMergeKeepsColumns verifies that the cells after a merged cell stay in their
// own columns. Markdown has no column spans, so the merge leaves empty cells ("||").
func TestMarkdownMergeKeepsColumns(t *testing.T) {
	merge := tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}}
	tests := []struct {
		name     string
		config   tablewriter.Config
		opts     []tablewriter.Option
		header   []string
		rows     [][]string
		footer   []string
		expected string
		streamed string // empty when streaming is not tested
	}{
		{
			name:   "row and footer",
			config: tablewriter.Config{Row: merge, Footer: merge},
			header: []string{"Item", "Note", "Price"},
			rows:   [][]string{{"Milk", "Milk", "2"}, {"Eggs", "large", "3"}, {"none", "none", "none"}},
			footer: []string{"Total", "Total", "5"},
			expected: `
| ITEM  | NOTE  | PRICE |
|:------|:------|:------|
| Milk         || 2     |
| Eggs  | large | 3     |
| none                  |
| Total        || 5     |
`,
			streamed: `
|  ITEM  |  NOTE  |  PRICE  |
|:-------|:-------|:--------|
| Milk           || 2       |
| Eggs   | large  | 3       |
| none                      |
| Total          || 5       |
`,
		},
		{
			name:   "three columns",
			config: tablewriter.Config{Row: merge},
			header: []string{"A", "B", "C", "D"},
			rows:   [][]string{{"same", "same", "same", "x"}},
			expected: `
|  A   |  B   |  C   | D |
|:-----|:-----|:-----|:--|
| same             ||| x |
`,
		},
		{
			name:   "header merged too",
			config: tablewriter.Config{Header: merge, Row: merge},
			header: []string{"Name", "Name", "City", "Age"},
			rows:   [][]string{{"Bob", "Bob", "Rome", "30"}, {"Ann", "Ann", "Ann", "25"}},
			expected: `
|    NAME     | CITY | AGE |
|:------------|:-----|:----|
| Bob         | Rome | 30  |
| Ann               || 25  |
`,
		},
		{
			name:   "merge starts inside a merged header",
			config: tablewriter.Config{Header: merge, Row: merge},
			header: []string{"Name", "Name", "City", "Age"},
			rows:   [][]string{{"x", "y", "y", "30"}},
			expected: `
|    NAME     | CITY | AGE |
|:------------|:-----|:----|
| x    | y           | 30  |
`,
		},
		{
			name:   "merge ends inside a merged header",
			config: tablewriter.Config{Header: merge, Row: merge},
			header: []string{"Name", "City", "City", "Age"},
			rows:   [][]string{{"x", "x", "y", "30"}},
			expected: `
| NAME |    CITY     | AGE |
|:-----|:------------|:----|
| x           | y    | 30  |
`,
		},
		{
			name:   "no value pushed past the last header",
			config: tablewriter.Config{Header: merge, Row: merge},
			header: []string{"A", "B", "City", "City"},
			rows:   [][]string{{"x", "x", "y", "z"}},
			expected: `
| A | B |    CITY     |
|:--|:--|:------------|
| x     | y    | z    |
`,
		},
		{
			name:   "merge in the middle",
			config: tablewriter.Config{Row: merge},
			header: []string{"A", "B", "C", "D"},
			rows:   [][]string{{"p", "same", "same", "q"}},
			expected: `
| A |  B   |  C   | D |
|:--|:-----|:-----|:--|
| p | same       || q |
`,
		},
		{
			name:   "hidden column in the merge",
			config: tablewriter.Config{Footer: merge},
			opts:   []tablewriter.Option{tablewriter.WithAutoHide(tw.On)},
			header: []string{"A", "Empty", "C", "D"},
			rows:   [][]string{{"x", "", "y", "1"}},
			footer: []string{"", "", "Total", "1"},
			expected: `
| A |   C   | D |
|:--|:------|:--|
| x | y     | 1 |
| Total    || 1 |
`,
		},
	}
	for _, tt := range tests {
		for _, streaming := range []bool{false, true} {
			expected := tt.expected
			if streaming {
				expected = tt.streamed
			}
			if expected == "" {
				continue
			}
			t.Run(fmt.Sprintf("%s/streaming=%v", tt.name, streaming), func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf, append([]tablewriter.Option{
					tablewriter.WithConfig(tt.config),
					tablewriter.WithRenderer(renderer.NewMarkdown()),
					tablewriter.WithStreaming(tw.StreamConfig{Enable: streaming}),
				}, tt.opts...)...)
				if streaming {
					if err := table.Start(); err != nil {
						t.Fatal(err)
					}
				}
				table.Header(tt.header)
				if err := table.Bulk(tt.rows); err != nil {
					t.Fatal(err)
				}
				if tt.footer != nil {
					table.Footer(tt.footer)
				}
				finish := table.Render
				if streaming {
					finish = table.Close
				}
				if err := finish(); err != nil {
					t.Fatal(err)
				}
				if !visualCheck(t, t.Name(), buf.String(), expected) {
					t.Error(table.Debug())
				}
			})
		}
	}
}

func TestMarkdownLongHeaders(t *testing.T) {
	var buf bytes.Buffer
	c := tablewriter.Config{
		Header: tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoWrap: tw.WrapTruncate,
			},
			ColMaxWidths: tw.CellWidth{Global: 20},
		},
	}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(c),
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Name", "Age", "Very Long Header That Needs Truncation"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
| NAME  | AGE | VERY LONG HEADER … |
|:------|:----|:-------------------|
| Alice | 25  | New York           |
| Bob   | 30  | Boston             |
`
	if !visualCheck(t, "MarkdownLongHeaders", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownLongValues(t *testing.T) {
	var buf bytes.Buffer
	c := tablewriter.Config{
		Row: tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoWrap: tw.WrapNormal,
			},
			Alignment:    tw.CellAlignment{Global: tw.AlignLeft},
			ColMaxWidths: tw.CellWidth{Global: 20},
		},
	}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(c),
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"No", "Description", "Note"})
	table.Append([]string{"1", "This is a very long description that should wrap", "Short"})
	table.Append([]string{"2", "Short desc", "Another note"})
	table.Render()

	expected := `
| NO |   DESCRIPTION    |     NOTE     |
|:---|:-----------------|:-------------|
| 1  | This is a very long description that should wrap | Short        |
| 2  | Short desc       | Another note |
`
	if !visualCheck(t, "MarkdownLongValues", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// A Markdown row is a single line, so a word wider than its column can't be
// broken: joining the parts with a space would change the word.
func TestMarkdownLongWords(t *testing.T) {
	const link = "https://example.com/some/long/path"
	run := func(t *testing.T, stream bool, opts ...tablewriter.Option) string {
		t.Helper()
		var buf bytes.Buffer
		opts = append(opts,
			tablewriter.WithRenderer(renderer.NewMarkdown()),
			tablewriter.WithHeaderAutoFormat(tw.Off),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: stream}),
		)
		table := tablewriter.NewTable(&buf, opts...)
		if stream {
			if err := table.Start(); err != nil {
				t.Fatal(err)
			}
		}
		table.Header([]string{"Name", "Link"})
		table.Append([]string{"Ann", "none"})
		table.Append([]string{link, "see " + link})
		table.Footer([]string{link, link})
		finish := table.Render
		if stream {
			finish = table.Close
		}
		if err := finish(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	t.Run("streaming with default options", func(t *testing.T) {
		expected := `
|  Name  |  Link  |
|:-------|:-------|
| Ann    | none   |
| https://example.com/some/long/path | see https://example.com/some/long/path |
| https://example.com/some/long/path | https://example.com/some/long/path |
`
		visualCheck(t, "MarkdownLongWordsStreaming", run(t, true), expected)
	})

	limits := map[string]tablewriter.Option{
		"row width":    tablewriter.WithRowMaxWidth(20),
		"footer width": tablewriter.WithFooterMaxWidth(20),
		"table width":  tablewriter.WithMaxWidth(30),
	}
	wraps := map[string]int{"normal": tw.WrapNormal, "break": tw.WrapBreak}
	for limitName, limit := range limits {
		for wrapName, wrap := range wraps {
			for _, stream := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, wrap %s, stream %v", limitName, wrapName, stream), func(t *testing.T) {
					out := run(t, stream, limit, tablewriter.WithRowAutoWrap(wrap), tablewriter.WithFooterAutoWrap(wrap))
					// one link in each cell of the last row and of the footer
					if got := strings.Count(out, link); got != 4 {
						t.Errorf("got %d of 4 links in\n%s", got, out)
					}
				})
			}
		}
	}

	t.Run("header", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewMarkdown()),
			tablewriter.WithHeaderAutoFormat(tw.Off),
			tablewriter.WithHeaderAutoWrap(tw.WrapNormal),
			tablewriter.WithHeaderMaxWidth(10),
		)
		table.Header([]string{"Configuration key", "Documentation"})
		table.Append([]string{"a", "b"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		expected := `
| Configuration key | Documentation |
|:--------------|:--------------|
| a             | b             |
`
		visualCheck(t, "MarkdownLongWordsHeader", buf.String(), expected)
	})
}

func TestMarkdownMixedAlignments(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignNone, tw.AlignRight}},
			},
			Row: tw.CellConfig{
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignNone, tw.AlignCenter, tw.AlignNone}},
			},
		}),
	)
	table.Header([]string{"Left", "Default", "Right"})
	table.Append([]string{"A", "B", "C"})
	table.Render()

	expected := `
| LEFT | DEFAULT | RIGHT |
|:-----|:-------:|------:|
| A    |    B    |     C |
`
	if !visualCheck(t, "TestMarkdownMixedAlignments", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestMarkdownMultiLineBlankLines verifies that blank lines inside a body cell are kept
// as <br>, while the empty lines that fill a shorter cell and vertical padding are not.
func TestMarkdownMultiLineBlankLines(t *testing.T) {
	for _, streaming := range []bool{false, true} {
		t.Run(fmt.Sprintf("streaming=%v", streaming), func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewMarkdown()),
				tablewriter.WithTrimSpace(tw.Off),
				tablewriter.WithTrimLine(tw.Off),
				tablewriter.WithStreaming(tw.StreamConfig{Enable: streaming}),
				tablewriter.WithConfig(tablewriter.Config{Row: tw.CellConfig{Padding: tw.CellPadding{
					Global: tw.Padding{Left: tw.Space, Right: tw.Space, Top: "-", Bottom: "-"},
				}}}),
			)
			if streaming {
				if err := table.Start(); err != nil {
					t.Fatal(err)
				}
			}
			table.Header([]string{"Name", "Note"})
			for _, row := range [][]string{
				{"one\n\ntwo", "x"},
				{"\nlead", "x"},
				{"trail\n", "x"},
				{"tail\n", "1\n2\n3"},
			} {
				if err := table.Append(row); err != nil {
					t.Fatal(err)
				}
			}
			finish := table.Render
			if streaming {
				finish = table.Close
			}
			if err := finish(); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n")[2:] {
				got = append(got, strings.Join(strings.Fields(line), " "))
			}
			expected := []string{
				"| one<br><br>two | x |",
				"| <br>lead | x |",
				"| trail<br> | x |",
				"| tail<br> | 1 2 3 |",
			}
			if !slices.Equal(got, expected) {
				t.Errorf("got %q, want %q", got, expected)
				t.Error(table.Debug())
			}
		})
	}
}

// TestMarkdownMultiLineFooter verifies that every line of a multi-line footer is written on
// one Markdown line, with blank lines kept as <br>, and that vertical padding adds no rows.
func TestMarkdownMultiLineFooter(t *testing.T) {
	padded := tw.CellPadding{Global: tw.Padding{Left: tw.Space, Right: tw.Space, Top: "-", Bottom: "-"}}
	tests := []struct {
		name     string
		opts     []tablewriter.Option
		footer   []string
		expected string
		streamed string // the widths are fixed before the footer is known
	}{
		{
			name:   "line break",
			footer: []string{"Total\n(with tax)", "5"},
			expected: `
|    ITEM    | PRICE |
|:-----------|:------|
| Milk       | 2     |
| Total (with tax) | 5     |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| Total (with tax) | 5       |
`,
		},
		{
			name:   "second cell",
			footer: []string{"Total", "5\n6\n7"},
			expected: `
| ITEM  | PRICE |
|:------|:------|
| Milk  | 2     |
| Total | 5 6 7 |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| Total  | 5 6 7   |
`,
		},
		{
			name:   "blank line",
			footer: []string{"one\n\ntwo", "5"},
			expected: `
| ITEM | PRICE |
|:-----|:------|
| Milk | 2     |
| one<br><br>two | 5     |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| one<br><br>two | 5       |
`,
		},
		{
			name:   "wrapped",
			opts:   []tablewriter.Option{tablewriter.WithFooterMaxWidth(12)},
			footer: []string{"Total with all taxes", "5"},
			expected: `
|    ITEM    | PRICE |
|:-----------|:------|
| Milk       | 2     |
| Total with all taxes | 5     |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| Total with all taxes | 5       |
`,
		},
		{
			name:   "table width limit",
			opts:   []tablewriter.Option{tablewriter.WithMaxWidth(24)},
			footer: []string{"Total with all taxes", "5"},
			expected: `
|     ITEM     | PRICE |
|:-------------|:------|
| Milk         | 2     |
| Total with all taxes | 5     |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| Total with all taxes | 5       |
`,
		},
		{
			name:   "vertical padding",
			opts:   []tablewriter.Option{tablewriter.WithConfig(tablewriter.Config{Footer: tw.CellConfig{Padding: padded}})},
			footer: []string{"Total\n(with tax)", "5"},
			expected: `
|    ITEM    | PRICE |
|:-----------|:------|
| Milk       | 2     |
| Total (with tax) | 5     |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| Total (with tax) | 5       |
`,
		},
		{
			name: "text moved by a merge",
			opts: []tablewriter.Option{
				tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
				tablewriter.WithFooterAutoWrap(tw.WrapBreak),
				tablewriter.WithMaxWidth(40),
			},
			footer: []string{"", "Total"},
			expected: `
| ITEM | PRICE |
|:-----|:------|
| Milk | 2     |
| Total        |
`,
			streamed: `
|  ITEM  |  PRICE  |
|:-------|:--------|
| Milk   | 2       |
| Total            |
`,
		},
	}
	for _, tt := range tests {
		for _, streaming := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/streaming=%v", tt.name, streaming), func(t *testing.T) {
				var buf bytes.Buffer
				opts := append([]tablewriter.Option{
					tablewriter.WithRenderer(renderer.NewMarkdown()),
					tablewriter.WithStreaming(tw.StreamConfig{Enable: streaming}),
				}, tt.opts...)
				table := tablewriter.NewTable(&buf, opts...)
				if streaming {
					if err := table.Start(); err != nil {
						t.Fatal(err)
					}
				}
				table.Header([]string{"Item", "Price"})
				if err := table.Append([]string{"Milk", "2"}); err != nil {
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
				expected := tt.expected
				if streaming {
					expected = tt.streamed
				}
				if !visualCheck(t, t.Name(), buf.String(), expected) {
					t.Error(table.Debug())
				}
			})
		}
	}
}

func TestMarkdownMultiLineHeader(t *testing.T) {
	tests := []struct {
		name     string
		opts     []tablewriter.Option
		header   []string
		expected string
	}{
		{
			name:   "line break",
			opts:   []tablewriter.Option{tablewriter.WithHeaderAutoFormat(tw.Off)},
			header: []string{"Name", "Home\nAddress"},
			expected: `
| Name | Home Address |
|:-----|:--------|
| Ann  | Oslo    |
`,
		},
		{
			name:   "cells with different line counts",
			opts:   []tablewriter.Option{tablewriter.WithHeaderAutoFormat(tw.Off)},
			header: []string{"First\nName", "A\n\nB|C"},
			expected: `
| First Name | A B\|C |
|:------|:-----|
| Ann   | Oslo |
`,
		},
		{
			name: "wrapped",
			opts: []tablewriter.Option{
				tablewriter.WithHeaderAutoWrap(tw.WrapNormal),
				tablewriter.WithHeaderMaxWidth(14),
			},
			header: []string{"Name", "Home address of the person"},
			expected: `
| NAME | HOME ADDRESS OF THE PERSON |
|:-----|:-------------|
| Ann  | Oslo         |
`,
		},
		{
			name: "streaming",
			opts: []tablewriter.Option{
				tablewriter.WithHeaderAutoFormat(tw.Off),
				tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
			},
			header: []string{"Name", "Home\nAddress"},
			expected: `
|  Name  | Home Address |
|:-------|:----------|
| Ann    | Oslo      |
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, append(tt.opts, tablewriter.WithRenderer(renderer.NewMarkdown()))...)
			streaming := table.Config().Stream.Enable
			if streaming {
				if err := table.Start(); err != nil {
					t.Fatal(err)
				}
			}
			table.Header(tt.header)
			if err := table.Append([]string{"Ann", "Oslo"}); err != nil {
				t.Fatal(err)
			}
			finish := table.Render
			if streaming {
				finish = table.Close
			}
			if err := finish(); err != nil {
				t.Fatal(err)
			}
			if !visualCheck(t, "MarkdownMultiLineHeader", buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

// TestMarkdownMultiLineRow verifies that every line of a multi-line row is
// written on one Markdown line, since each line would otherwise be a row.
func TestMarkdownMultiLineRow(t *testing.T) {
	tests := []struct {
		name     string
		opts     []tablewriter.Option
		footer   []string
		expected string
	}{
		{
			name: "line break",
			expected: `
| NAME | NOTE |
|:-----|:-----|
| x\|y | one two |
| z    | w    |
`,
		},
		{
			name:   "footer",
			footer: []string{"Total", "2"},
			expected: `
| NAME  | NOTE |
|:------|:-----|
| x\|y  | one two |
| z     | w    |
| Total | 2    |
`,
		},
		{
			name: "streaming",
			opts: []tablewriter.Option{tablewriter.WithStreaming(tw.StreamConfig{Enable: true})},
			expected: `
|  NAME  |  NOTE  |
|:-------|:-------|
| x\|y   | one two |
| z      | w      |
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, append(tt.opts, tablewriter.WithRenderer(renderer.NewMarkdown()))...)
			streaming := table.Config().Stream.Enable
			if streaming {
				if err := table.Start(); err != nil {
					t.Fatal(err)
				}
			}
			table.Header([]string{"Name", "Note"})
			if err := table.Append([]string{"x|y", "one\ntwo"}); err != nil {
				t.Fatal(err)
			}
			if err := table.Append([]string{"z", "w"}); err != nil {
				t.Fatal(err)
			}
			if tt.footer != nil {
				table.Footer(tt.footer)
			}
			finish := table.Render
			if streaming {
				finish = table.Close
			}
			if err := finish(); err != nil {
				t.Fatal(err)
			}
			if !visualCheck(t, "MarkdownMultiLineRow", buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

func TestMarkdownNoBorders(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown(tw.Rendition{
			Borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
		})),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft}},
			},
		}),
	)

	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
NAME  | AGE |   CITY   
:------|:----|:---------
Alice | 25  | New York 
Bob   | 30  | Boston   
`
	if !visualCheck(t, "MarkdownNoBorders", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownPerColumnAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignCenter, tw.AlignRight}},
			},
			Row: tw.CellConfig{
				Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignRight, tw.AlignLeft, tw.AlignCenter}},
			},
			Debug: true,
		}),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Render()

	expected := `
| NAME  | AGE |     CITY |
|------:|:----|:--------:|
| Alice | 25  | New York |
`
	if !visualCheck(t, "TestMarkdownPerColumnAlignment", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownRendererCloseFlushesSeparator(t *testing.T) {
	var buf bytes.Buffer
	md := renderer.NewMarkdown()
	md.Start(&buf)

	// Simulate header call with correct widths and uppercased headers
	ctx := tw.Formatting{
		Row: tw.RowContext{
			Current: map[int]tw.CellContext{
				0: {Align: tw.AlignLeft, Width: 6},
				1: {Align: tw.AlignCenter, Width: 5},
			},
			// Only initialize keys 0 and 1 so it strictly limits to 2 columns.
			// Because no explicit widths are given, they default to 0,
			// triggering the minimum 3-character separator.
			Widths: tw.NewMapperWithKeys[int, int](0, 1),
		},
	}

	md.Header([][]string{{"NAME", "AGE"}}, ctx)

	// No Row() called - body alignment unresolved
	// Close should flush using header alignment as fallback
	err := md.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	got := buf.String()

	// Because column widths default to 0, the separators fall back to the min width (3 chars).
	// Left alignment becomes ":--" and Center alignment becomes ":-:"
	want := "| NAME | AGE |\n|:--|:-:|\n"

	if got != want {
		t.Errorf("Close() flush mismatch\ngot:  %q\nwant: %q", got, want)
	}
}

func TestMarkdownRenditionMatchesConstructorRules(t *testing.T) {
	override := tw.Rendition{
		Settings: tw.Settings{
			Lines:      tw.Lines{ShowHeaderLine: tw.Off},
			Separators: tw.Separators{BetweenColumns: tw.Off},
		},
	}

	constructed := renderer.NewMarkdown(override).Config()
	updated := renderer.NewMarkdown()
	updated.Rendition(override)
	updatedCfg := updated.Config()

	for name, cfg := range map[string]tw.Rendition{
		"constructor": constructed,
		"Rendition":   updatedCfg,
	} {
		if !cfg.Settings.Lines.ShowHeaderLine.Enabled() {
			t.Errorf("%s: Markdown header line should stay enabled", name)
		}
		if !cfg.Settings.Separators.BetweenColumns.Enabled() {
			t.Errorf("%s: Markdown column separators should stay enabled", name)
		}
	}
}

func TestMarkdownRerenderUsesNewAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()))
	table.Header("name", "n")
	if err := table.Append("alice", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
| NAME  | N |
|:------|:--|
| alice | 2 |
`
	if !visualCheck(t, "MarkdownRerender first", buf.String(), expected) {
		t.Error(buf.String())
	}

	buf.Reset()
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Row.Alignment.Global = tw.AlignRight
	})
	if err := table.Render(); err != nil {
		t.Fatalf("second Render: %v", err)
	}
	expected = `
| NAME  | N |
|------:|--:|
| alice | 2 |
`
	if !visualCheck(t, "MarkdownRerender second", buf.String(), expected) {
		t.Error(buf.String())
	}

	// Rendering the same table again gives the same output.
	again := buf.String()
	buf.Reset()
	if err := table.Render(); err != nil {
		t.Fatalf("third Render: %v", err)
	}
	if buf.String() != again {
		t.Errorf("third render differs:\n%s\nwant:\n%s", buf.String(), again)
	}
}

func TestMarkdownRule1NoExplicitAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Debug: true,
		}),
	)
	table.Header([]string{"Change", "Resource Type", "Resource Name", "Address"})
	table.Append([]string{"CREATE", "myresource", "foo", "myresource.foo"})
	table.Append([]string{"REPLACE", "myresource", "foobar", "myresource.foobar"})
	table.Render()

	expected := `
| CHANGE  | RESOURCE TYPE | RESOURCE NAME |      ADDRESS      |
|:--------|:--------------|:--------------|:------------------|
| CREATE  | myresource    | foo           | myresource.foo    |
| REPLACE | myresource    | foobar        | myresource.foobar |
`
	if !visualCheck(t, "TestMarkdownRule1NoExplicitAlignment", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownRule2BodyOnly(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			},
			Debug: true,
		}),
	)
	table.Header([]string{"Change", "Resource Type", "Resource Name", "Address"})
	table.Append([]string{"CREATE", "myresource", "foo", "myresource.foo"})
	table.Append([]string{"REPLACE", "myresource", "foobar", "myresource.foobar"})
	table.Render()

	expected := `
| CHANGE  | RESOURCE TYPE | RESOURCE NAME |      ADDRESS      |
|:--------|:--------------|:--------------|:------------------|
| CREATE  | myresource    | foo           | myresource.foo    |
| REPLACE | myresource    | foobar        | myresource.foobar |
`
	if !visualCheck(t, "TestMarkdownRule2BodyOnly", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownRule3BothSet(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			},
			Row: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignRight},
			},
			Debug: true,
		}),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
| NAME  | AGE | CITY     |
|------:|----:|---------:|
| Alice |  25 | New York |
|   Bob |  30 |   Boston |
`
	if !visualCheck(t, "TestMarkdownRule3BothSet", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownRule4HeaderOnly(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			},
			Debug: true,
		}),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
| NAME  | AGE | CITY     |
|:------|:----|:---------|
| Alice | 25  | New York |
| Bob   | 30  | Boston   |
`
	if !visualCheck(t, "TestMarkdownRule4HeaderOnly", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownSharedRendererForgetsAlignment(t *testing.T) {
	var buf bytes.Buffer
	shared := renderer.NewMarkdown()

	first := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(shared),
		tablewriter.WithRowAlignment(tw.AlignRight))
	first.Header("a", "b")
	if err := first.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := first.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
| A | B |
|--:|--:|
| 1 | 2 |
`
	if !visualCheck(t, "MarkdownSharedRenderer first", buf.String(), expected) {
		t.Error(buf.String())
	}

	buf.Reset()
	second := tablewriter.NewTable(&buf, tablewriter.WithRenderer(shared))
	second.Header("c", "d", "e")
	if err := second.Append("3", "4", "5"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := second.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected = `
| C | D | E |
|:--|:--|:--|
| 3 | 4 | 5 |
`
	if !visualCheck(t, "MarkdownSharedRenderer second", buf.String(), expected) {
		t.Error(buf.String())
	}
}

// A Markdown renderer caches the column alignments of the table it is drawing.
// The next table it draws must not inherit them.

func TestMarkdownStreamRestartForgetsAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))

	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	table.Header("a", "b")
	if err := table.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	buf.Reset()
	if err := table.Start(); err != nil {
		t.Fatalf("second Start: %v", err)
	}
	table.Header("c", "d", "e")
	if err := table.Append("3", "4", "5"); err != nil {
		t.Fatalf("second Append: %v", err)
	}
	if err := table.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	expected := `
|   C    |   D    |   E    |
|:-------|:-------|:-------|
| 3      | 4      | 5      |
`
	if !visualCheck(t, "MarkdownStreamRestart", buf.String(), expected) {
		t.Error(buf.String())
	}
}

func TestMarkdownUnicode(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Bøb", "30", "Tōkyō"})
	table.Append([]string{"José", "28", "México"})
	table.Append([]string{"张三", "35", "北京"})
	table.Render()

	expected := `
| NAME | AGE |  CITY  |
|:-----|:----|:-------|
| Bøb  | 30  | Tōkyō  |
| José | 28  | México |
| 张三 | 35  | 北京   |
`
	if !visualCheck(t, "MarkdownUnicode", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestMarkdownWidePaddingPreservesContent(t *testing.T) {
	for _, align := range []tw.Align{tw.AlignLeft, tw.AlignCenter, tw.AlignRight} {
		t.Run(string(align), func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewMarkdown()),
				tablewriter.WithHeaderAlignment(align),
				tablewriter.WithRowAlignment(align),
				tablewriter.WithFooterAlignmentConfig(tw.CellAlignment{Global: align}),
				tablewriter.WithPadding(tw.Padding{Left: "界", Right: "界"}),
			)
			table.Header("Item", "Count")
			if err := table.Append("Tea", "42"); err != nil {
				t.Fatal(err)
			}
			if err := table.Append("Coffee", "5"); err != nil {
				t.Fatal(err)
			}
			table.Footer("Total", "47")
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}

			wantRows := [][]string{{"ITEM", "COUNT"}, nil, {"Tea", "42"}, {"Coffee", "5"}, {"Total", "47"}}
			lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
			if len(lines) != len(wantRows) {
				t.Fatalf("got %d lines, want %d:\n%s", len(lines), len(wantRows), buf.String())
			}
			width := twwidth.Width(lines[1])
			for i, line := range lines {
				for _, value := range wantRows[i] {
					if !strings.Contains(line, value) {
						t.Errorf("line %d lost cell %q: %s", i+1, value, line)
					}
				}
				if got := twwidth.Width(line); got != width {
					t.Errorf("line %d has display width %d, want %d: %s", i+1, got, width, line)
				}
			}
		})
	}
}

func TestMarkdownWithFooter(t *testing.T) {
	var buf bytes.Buffer
	c := tablewriter.Config{
		Footer: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignRight},
		},
	}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(c),
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Footer([]string{"Total", "2", ""})
	table.Render()

	expected := `
| NAME  | AGE |   CITY   |
|:------|:----|:---------|
| Alice | 25  | New York |
| Bob   | 30  | Boston   |
| Total | 2   |          |
`
	if !visualCheck(t, "MarkdownWithFooter", buf.String(), expected) {
		t.Error(table.Debug())
	}
}
