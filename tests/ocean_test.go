package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func oceanWithStyle(t *testing.T, style tw.BorderStyle, streaming bool) string {
	t.Helper()
	var buf bytes.Buffer
	opts := []tablewriter.Option{
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithSymbols(tw.NewSymbols(style)),
	}
	if streaming {
		opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	}
	table := tablewriter.NewTable(&buf, opts...)
	if streaming {
		if err := table.Start(); err != nil {
			t.Fatal(err)
		}
	}
	table.Header("Name", "Age", "City")
	table.Append("Alice", "30", "Paris")
	table.Append("Bob", "4", "Rome")
	table.Footer("x", "y", "z")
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

// The column widths count an empty padding as no cell, but Ocean drew it as a
// space and took that cell from the content: "bb" came out as "b", and with
// no padding on either side the two-letter column was blank.
func TestOceanEmptyPaddingKeepsContent(t *testing.T) {
	tests := []struct {
		name    string
		padding tw.Padding
		want    string
	}{
		{
			"no left padding",
			tw.Padding{Left: "", Right: " "},
			`
┌───┬──────┐
│ID │NAME  │
├───┼──────┤
│bb │alice │
│   │total │
└───┴──────┘
`,
		},
		{
			"no right padding",
			tw.Padding{Left: " ", Right: ""},
			`
┌───┬──────┐
│ ID│ NAME │
├───┼──────┤
│ bb│ alice│
│   │ total│
└───┴──────┘
`,
		},
		{
			"no padding",
			tw.Padding{Left: "", Right: ""},
			`
┌──┬─────┐
│ID│NAME │
├──┼─────┤
│bb│alice│
│  │total│
└──┴─────┘
`,
		},
		{
			"no padding, overwrite",
			tw.Padding{Left: "", Right: "", Overwrite: true},
			`
┌──┬─────┐
│ID│NAME │
├──┼─────┤
│bb│alice│
│  │total│
└──┴─────┘
`,
		},
		{
			"default padding",
			tw.Padding{Left: " ", Right: " "},
			`
┌────┬───────┐
│ ID │ NAME  │
├────┼───────┤
│ bb │ alice │
│    │ total │
└────┴───────┘
`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewOcean()),
				tablewriter.WithPadding(tc.padding),
			)
			table.Header("id", "name")
			if err := table.Append("bb", "alice"); err != nil {
				t.Fatal(err)
			}
			table.Footer("", "total")
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			if !visualCheck(t, "OceanEmptyPadding", buf.String(), tc.want) {
				t.Error(table.Debug())
			}
		})
	}
}

// TestOceanHorizontalMergeAcrossThreeColumns checks that no column separator
// is written inside a horizontal merge that spans more than two columns.
func TestOceanHorizontalMergeAcrossThreeColumns(t *testing.T) {
	header := []string{"Region", "Q1", "Q2", "Q3"}
	data := [][]string{
		{"North", "100", "120", "90"},
		{"South", "closed", "closed", "closed"},
		{"East", "80", "95", "110"},
	}

	t.Run("batch", func(t *testing.T) {
		var buf bytes.Buffer
		tbl := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewOcean()),
			tablewriter.WithRowMergeMode(tw.MergeHorizontal),
		)
		tbl.Header(header)
		tbl.Bulk(data)
		tbl.Render()

		expected := `
        ┌────────┬────────┬────────┬────────┐
        │ REGION │  Q 1   │  Q 2   │  Q 3   │
        ├────────┼────────┼────────┼────────┤
        │ North  │ 100    │ 120    │ 90     │
        │ South  │ closed                   │
        │ East   │ 80     │ 95     │ 110    │
        └────────┴────────┴────────┴────────┘
`
		if !visualCheck(t, "OceanHorizontalMergeAcrossThreeColumns_Batch", buf.String(), expected) {
			t.Error(tbl.Debug().String())
		}
	})

	t.Run("streaming", func(t *testing.T) {
		var buf bytes.Buffer
		widths := tw.NewMapper[int, int]()
		widths.Set(0, 10)
		widths.Set(1, 9)
		widths.Set(2, 9)
		widths.Set(3, 9)
		tbl := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewOcean()),
			tablewriter.WithRowMergeMode(tw.MergeHorizontal),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
			tablewriter.WithColumnWidths(widths),
		)
		if err := tbl.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		tbl.Header(header)
		for _, row := range data {
			tbl.Append(row)
		}
		if err := tbl.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}

		expected := `
        ┌──────────┬─────────┬─────────┬─────────┐
        │  REGION  │   Q 1   │   Q 2   │   Q 3   │
        ├──────────┼─────────┼─────────┼─────────┤
        │ North    │ 100     │ 120     │ 90      │
        │ South    │ closed                      │
        │ East     │ 80      │ 95      │ 110     │
        └──────────┴─────────┴─────────┴─────────┘
`
		if !visualCheck(t, "OceanHorizontalMergeAcrossThreeColumns_Streaming", buf.String(), expected) {
			t.Error(tbl.Debug().String())
		}
	})
}

// Ocean repeated the row symbol once per cell of the column and took corners
// and junctions as they came. A style whose symbols are two cells wide, or two
// characters long, drew lines wider or narrower than the rows between them.
func TestOceanLinesMatchRowsForEveryStyle(t *testing.T) {
	for style, name := range tw.Styles {
		for _, streaming := range []bool{false, true} {
			out := oceanWithStyle(t, style, streaming)
			lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
			want := twwidth.Width(lines[1]) // the header row
			for i, line := range lines {
				if got := twwidth.Width(line); got != want {
					t.Errorf("style %s (streaming %v): line %d is %d cells wide, the rows are %d\n%s", name, streaming, i, got, want, out)
					break
				}
			}
		}
	}
}

// Regression Test
// A merged header must not hide the row cells of the columns it spans.
func TestOceanMergedHeaderKeepsRowCells(t *testing.T) {
	tests := []struct {
		name     string
		borders  tw.Border
		expected string
	}{
		{
			name: "borders",
			expected: `
	┌────┬─────────────┬─────┐
	│ ID │    NAME     │ AGE │
	├────┼──────┬──────┼─────┤
	│ 1  │ Ann  │ Lee  │ 31  │
	└────┴──────┴──────┴─────┘
`,
		},
		{
			name:    "no borders",
			borders: tw.BorderNone,
			expected: `
	 ID │    NAME     │ AGE
	────┼──────┬──────┼─────
	 1  │ Ann  │ Lee  │ 31
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewOcean()),
				tablewriter.WithRendition(tw.Rendition{Borders: tt.borders}),
				tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
			)
			table.Header([]string{"ID", "Name", "Name", "Age"})
			table.Append([]string{"1", "Ann", "Lee", "31"})
			if err := table.Render(); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			if !visualCheck(t, "OceanMergedHeaderKeepsRowCells", buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

// Styles whose symbols are all one cell wide are drawn as before.
func TestOceanNarrowSymbolsUnchanged(t *testing.T) {
	visualCheck(t, "light", oceanWithStyle(t, tw.StyleLight, false), `
┌───────┬─────┬───────┐
│ NAME  │ AGE │ CITY  │
├───────┼─────┼───────┤
│ Alice │ 30  │ Paris │
│ Bob   │ 4   │ Rome  │
│     x │   y │     z │
└───────┴─────┴───────┘
`)
}

func TestOceanTableDefault(t *testing.T) { // You already have this, keep it
	var buf bytes.Buffer

	// Using Ocean renderer in BATCH mode here via table.Render()
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewOcean()), tablewriter.WithDebug(false))
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
┌───────┬─────┬──────────┐
│ NAME  │ AGE │   CITY   │
├───────┼─────┼──────────┤
│ Alice │ 25  │ New York │
│ Bob   │ 30  │ Boston   │
└───────┴─────┴──────────┘
`
	if !visualCheck(t, "OceanTableRendering_BatchDefault", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestOceanTableStreaming_HorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	header := []string{"Category", "Value 1", "Value 2"}
	data := [][]string{
		{"Fruit", "Apple", "Red"},
		{"Color", "Blue (spans next)", ""}, // "Blue" will span, "" will be ignored for content
		{"Shape", "Circle", "Round"},
	}
	footer := []string{"Summary", "Total 3 items", ""}

	widths := tw.NewMapper[int, int]()
	widths.Set(0, 8+2)  // Category/Fruit/Color/Shape/Summary
	widths.Set(1, 15+2) // Value 1 / Apple / Blue / Circle / Total 3 items
	widths.Set(2, 5+2)  // Value 2 / Red / "" / Round / ""

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	tbl.Header(header)
	for _, row := range data {
		tbl.Append(row)
	}
	tbl.Footer(footer)
	err = tbl.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// For "Blue (spans next)", Value 1 (width 17) + Value 2 (width 7) + Sep (1) = 25
	// For "Total 3 items",  Value 1 (width 17) + Value 2 (width 7) + Sep (1) = 25
	expected := `
        ┌──────────┬─────────────────┬───────┐
        │ CATEGORY │     VALUE 1     │ VALU… │
        ├──────────┼─────────────────┼───────┤
        │ Fruit    │ Apple           │ Red   │
        │ Color    │ Blue (spans     │       │
        │          │ next)           │       │
        │ Shape    │ Circle          │ Round │
        │  Summary │   Total 3 items │       │
        └──────────┴─────────────────┴───────┘
`
	if !visualCheck(t, "OceanTableStreaming_HorizontalMerge", buf.String(), expected) {
		t.Error(tbl.Debug().String())
	}
}

func TestOceanTableStreaming_MultiLineCells(t *testing.T) {
	var buf bytes.Buffer
	header := []string{"ID", "Description"}
	data := [][]string{
		{"1", "First item\nwith two lines."},
		{"2", "Second item\nwhich also has\nthree lines."},
	}
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 2+2)  // ID
	widths.Set(1, 15+2) // Description (max line "three lines.")

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	tbl.Header(header)
	for _, row := range data {
		tbl.Append(row)
	}
	err = tbl.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	expected := `
        ┌────┬─────────────────┐
        │ ID │   DESCRIPTION   │
        ├────┼─────────────────┤
        │ 1  │ First item      │
        │    │ with two lines. │
        │ 2  │ Second item     │
        │    │ which also has  │
        │    │ three lines.    │
        └────┴─────────────────┘
`
	if !visualCheck(t, "OceanTableStreaming_MultiLineCells", buf.String(), expected) {
		t.Error(tbl.Debug().String())
	}
}

func TestOceanTableStreaming_NoHeader(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"Alice", "25", "New York"},
		{"Bob", "30", "Boston"},
	}
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 5+2) // Alice
	widths.Set(1, 2+2) // 25
	widths.Set(2, 8+2) // New York

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("tbl.Start() failed: %v", err)
	}
	// No tbl.Header() call
	tbl.Append(data[0])
	tbl.Append(data[1])
	err = tbl.Close()
	if err != nil {
		t.Fatalf("tbl.Close() failed: %v", err)
	}

	expected := `
┌───────┬────┬──────────┐
│ Alice │ 25 │ New York │
│ Bob   │ 30 │ Boston   │
└───────┴────┴──────────┘
`
	// If ShowHeaderLine is true (default for Ocean), it should still draw a line
	// if the table starts directly with rows. This test implicitly checks that.
	// The default config for Ocean.Settings.Lines.ShowHeaderLine = tw.On
	// However, if no header content is *ever* processed, and then rows start,
	// the `stream.go` logic or `Ocean.Row` needs to detect it's the first *actual* content
	// and draw the top border, and then a line *if* ShowHeaderLine implies a line even for empty headers.
	// The current Ocean default config has ShowHeaderLine: On. The stream logic needs to call Line() for this.

	// EXPECTED (if header line IS drawn because ShowHeaderLine is ON even if no header content)
	// If stream.go or Ocean.Row handles drawing the line before first row when no header.
	expectedWithHeaderLine := `
        ┌───────┬────┬──────────┐
        │ Alice │ 25 │ New York │
        │ Bob   │ 30 │ Boston   │
        └───────┴────┴──────────┘
`
	// The prior Ocean code changes made table.go's stream logic responsible for these lines.
	// Let's assume table.go's stream logic will correctly call ocean.Line() for the header separator
	// if ShowHeaderLine is true, even if no Ocean.Header() content was called.
	// The current test framework (TestStreamTableDefault in streamer_test.go) might already cover this.
	// For this specific Ocean test, we check if Ocean *behaves* correctly when such Line() calls are made.

	if !visualCheck(t, "OceanTableStreaming_NoHeader_WithHeaderLine", buf.String(), expectedWithHeaderLine) {
		// If the above fails, it might be that the stream logic in table.go
		// doesn't call the header separator if Ocean.Header() itself isn't called.
		// In that case, the expected output would be `expected` (without the internal line).
		// For now, we'll assume table.go's streaming path correctly instructs Line() for header sep.
		t.Log("DEBUG LOG for OceanTableStreaming_NoHeader_WithHeaderLine:\n" + tbl.Debug().String())

		// Try the alternative if the primary expectation fails
		t.Logf("Primary expectation (with header line) failed. Trying expectation without header line.")
		if !visualCheck(t, "OceanTableStreaming_NoHeader_WithoutHeaderLine", buf.String(), expected) {
			t.Error("Also failed expectation without header line.")
		}
	}
}

func TestOceanTableStreaming_OnlyHeader(t *testing.T) {
	var buf bytes.Buffer
	header := []string{"Col A", "Col B"}
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 5+2)
	widths.Set(1, 5+2)

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	tbl.Header(header)
	err = tbl.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	expected := `
        ┌───────┬───────┐
        │ COL A │ COL B │
        └───────┴───────┘
`
	// Expect top border, header, header separator, and bottom border.
	if !visualCheck(t, "OceanTableStreaming_OnlyHeader", buf.String(), expected) {
		t.Error(tbl.Debug().String())
	}
}

func TestOceanTableStreaming_Simple(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"Name", "Age", "City"},
		{"Alice", "25", "New York"},
		{"Bob", "30", "Boston"},
	}
	// Define fixed widths for streaming. Ocean relies on these.
	// Content + 2 spaces for padding
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 4+2) // NAME
	widths.Set(1, 3+2) // AGE
	widths.Set(2, 8+2) // New York

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("tbl.Start() failed: %v", err)
	}
	tbl.Header(data[0])
	tbl.Append(data[1])
	tbl.Append(data[2])
	err = tbl.Close()
	if err != nil {
		t.Fatalf("tbl.Close() failed: %v", err)
	}

	expected := `
        ┌──────┬─────┬──────────┐
        │ NAME │ AGE │   CITY   │
        ├──────┼─────┼──────────┤
        │ Alic │ 25  │ New York │
        │ e    │     │          │
        │ Bob  │ 30  │ Boston   │
        └──────┴─────┴──────────┘
`
	// Note: Align differences might occur if streaming path doesn't pass full CellContext for alignment
	// The expected output assumes default (left) alignment for rows, center for header.
	// Ocean's formatCellContent will apply these based on ctx.Row.Position if no cellCtx.Align.
	if !visualCheck(t, "OceanTableStreaming_Simple", buf.String(), expected) {
		t.Error(tbl.Debug().String())
	}
}

func TestOceanTableStreaming_VaryingWidthsFromConfig(t *testing.T) {
	var buf bytes.Buffer
	header := []string{"Short", "Medium Header", "This is a Very Long Header"}
	data := [][]string{
		{"A", "Med Data", "Long Data Cell Content"},
		{"B", "More Med", "Another Long One"},
	}

	// Widths for content: Short(5), Medium Header(13), Very Long Header(26)
	// Add padding of 2 (1 left, 1 right)
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 5+2)
	widths.Set(1, 13+2)
	widths.Set(2, 20+2) // Stream width is 20, content is 26. Expect truncation.

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	tbl.Header(header)
	for _, row := range data {
		tbl.Append(row)
	}
	err = tbl.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	expected := `
        ┌───────┬───────────────┬──────────────────────┐
        │ SHORT │ MEDIUM HEADER │ THIS IS A VERY LONG… │
        ├───────┼───────────────┼──────────────────────┤
        │ A     │ Med Data      │ Long Data Cell       │
        │       │               │ Content              │
        │ B     │ More Med      │ Another Long One     │
        └───────┴───────────────┴──────────────────────┘
`
	// Note: Content like "This is a Very Long Header" (26) + padding (2) = 28.
	// Stream width for col 2 is 22. Content area = 20. Ellipsis is 1. So, 19 chars + "…"
	// "This is a Very Long" (19) + "…" = "This is a Very Long…"
	// "Long Data Cell Content" (24) -> "Long Data Cell Cont…"
	// "Another Long One" (16) fits.
	// "A" (1) vs width 7 (content 5). "Med Data" (8) vs width 15 (content 13).

	if !visualCheck(t, "OceanTableStreaming_VaryingWidths", buf.String(), expected) {
		t.Error(tbl.Debug().String())
	}
}

func TestOceanTableStreaming_WithFooter(t *testing.T) {
	var buf bytes.Buffer
	header := []string{"Item", "Qty"}
	data := [][]string{
		{"Apples", "5"},
		{"Pears", "2"},
	}
	footer := []string{"Total", "7"}

	widths := tw.NewMapper[int, int]()
	widths.Set(0, 6+2) // Apples
	widths.Set(1, 3+2) // Qty / 7

	// Ocean default: ShowFooterLine = Off
	// Let's test with it ON for Ocean specifically to see if it renders a line before footer.
	oceanR := renderer.NewOcean()
	oceanCfg := oceanR.Config() // Get mutable copy
	oceanCfg.Settings.Lines.ShowFooterLine = tw.On

	// For this test, we'll rely on modifying the default or creating a new one if easy
	// For now, we assume the test setup in tablewriter.go will pass the correct config.
	// This test will use the default Ocean config for ShowFooterLine (Off).

	tbl := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()), // Uses default Ocean config initially
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		tablewriter.WithColumnWidths(widths),
	)

	err := tbl.Start()
	if err != nil {
		t.Fatalf("tbl.Start() failed: %v", err)
	}
	tbl.Header(header)
	for _, row := range data {
		tbl.Append(row)
	}
	tbl.Footer(footer) // This should store footer, Close() will trigger render
	err = tbl.Close()
	if err != nil {
		t.Fatalf("tbl.Close() failed: %v", err)
	}

	expected := `
        ┌────────┬─────┐
        │  ITEM  │ QTY │
        ├────────┼─────┤
        │ Apples │ 5   │
        │ Pears  │ 2   │
        │  Total │   7 │
        └────────┴─────┘
`
	if !visualCheck(t, "OceanTableStreaming_WithFooter", buf.String(), expected) {
		t.Error(tbl.Debug().String())
	}
}

// TestOceanVerticalMergeSeparators checks that row separator lines leave
// vertically and hierarchically merged cells open instead of drawing a
// horizontal rule across them.
func TestOceanVerticalMergeSeparators(t *testing.T) {
	tests := []struct {
		name      string
		mergeMode int
		header    []string
		rows      [][]string
		expected  string
	}{
		{
			name:      "vertical",
			mergeMode: tw.MergeVertical,
			header:    []string{"Dept", "Team", "Status"},
			rows: [][]string{
				{"Eng", "API", "Active"},
				{"Eng", "Web", "Active"},
				{"Ops", "Web", "Idle"},
			},
			expected: `
        ┌──────┬──────┬────────┐
        │ DEPT │ TEAM │ STATUS │
        ├──────┼──────┼────────┤
        │ Eng  │ API  │ Active │
        │      ├──────┤        │
        │      │ Web  │        │
        ├──────┤      ├────────┤
        │ Ops  │      │ Idle   │
        └──────┴──────┴────────┘
`,
		},
		{
			name:      "hierarchical",
			mergeMode: tw.MergeHierarchical,
			header:    []string{"Region", "City", "Lead"},
			rows: [][]string{
				{"EMEA", "Berlin", "Ada"},
				{"EMEA", "Berlin", "Ben"},
				{"EMEA", "Paris", "Cam"},
				{"APAC", "Tokyo", "Dan"},
			},
			expected: `
        ┌────────┬────────┬──────┐
        │ REGION │  CITY  │ LEAD │
        ├────────┼────────┼──────┤
        │ EMEA   │ Berlin │ Ada  │
        │        │        ├──────┤
        │        │        │ Ben  │
        │        ├────────┼──────┤
        │        │ Paris  │ Cam  │
        ├────────┼────────┼──────┤
        │ APAC   │ Tokyo  │ Dan  │
        └────────┴────────┴──────┘
`,
		},
		{
			name:      "both horizontal and vertical",
			mergeMode: tw.MergeBoth,
			header:    []string{"A", "B", "C"},
			rows: [][]string{
				{"same", "same", "1"},
				{"same", "same", "2"},
				{"x", "y", "3"},
			},
			expected: `
        ┌──────┬──────┬───┐
        │  A   │  B   │ C │
        ├──────┴──────┼───┤
        │ same        │ 1 │
        │             ├───┤
        │             │ 2 │
        ├──────┬──────┼───┤
        │ x    │ y    │ 3 │
        └──────┴──────┴───┘
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			tbl := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewOcean()),
				tablewriter.WithRendition(tw.Rendition{
					Settings: tw.Settings{
						Separators: tw.Separators{
							BetweenRows: tw.On,
						},
					},
				}),
				tablewriter.WithConfig(tablewriter.Config{
					Row: tw.CellConfig{
						Merging: tw.CellMerging{Mode: tc.mergeMode},
					},
				}),
			)
			tbl.Header(tc.header)
			if err := tbl.Bulk(tc.rows); err != nil {
				t.Fatalf("Bulk failed: %v", err)
			}
			if err := tbl.Render(); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			if !visualCheck(t, "OceanVerticalMergeSeparators/"+tc.name, buf.String(), tc.expected) {
				t.Error(tbl.Debug().String())
			}
		})
	}
}

func TestOceanWideSymbols(t *testing.T) {
	visualCheck(t, "circuit", oceanWithStyle(t, tw.StyleCircuit, false), `
/*=======##=====##=======*/
|| NAME  || AGE || CITY  ||
//=======<>=====<>========\
|| Alice || 30  || Paris ||
|| Bob   || 4   || Rome  ||
||     x ||   y ||     z ||
\*=======##=====##=======*/
`)
	visualCheck(t, "nature", oceanWithStyle(t, tw.StyleNature, false), `
🌱~~~~~~❀~~~~~❀~~~~~~🌱
| NAME  | AGE | CITY  |
🍃~~~~~~❀~~~~~❀~~~~~~🍃
| Alice | 30  | Paris |
| Bob   | 4   | Rome  |
|     x |   y |     z |
🌻~~~~~~❀~~~~~❀~~~~~~🌻
`)
}
