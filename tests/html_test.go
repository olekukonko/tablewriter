package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// TestHTMLBasicTable verifies that a basic HTML table with headers and rows is rendered correctly.
func TestHTMLBasicTable(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
	)
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">NAME</th><th style="text-align: center;">AGE</th><th style="text-align: center;">CITY</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">Alice</td><td style="text-align: left;">25</td><td style="text-align: left;">New York</td></tr>
<tr><td style="text-align: left;">Bob</td><td style="text-align: left;">30</td><td style="text-align: left;">Boston</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLBasicTable", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestHTMLAutoHide(t *testing.T) {
	var buf bytes.Buffer
	r := renderer.NewHTML()
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(r),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
			Row:    tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			Footer: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
		tablewriter.WithAutoHide(tw.On),
	)
	table.Header("Sales", "Sales", "Sales", "Sales", "Notes")
	if err := table.Append("", "Tea", "", "4", ""); err != nil {
		t.Fatal(err)
	}
	if err := table.Append("", "Tea", "", "2", ""); err != nil {
		t.Fatal(err)
	}
	table.Footer("Total", "Total", "", "6", "Notes")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	// Both merged cells start in a hidden column. The header still covers
	// two visible columns, while the footer label only covers one.
	expected := `
<table>
<thead>
<tr><th colspan="2" style="text-align: center;">SALES</th></tr>
</thead>
<tbody>
<tr><td rowspan="2" style="text-align: left;">Tea</td><td style="text-align: left;">4</td></tr>
<tr><td style="text-align: left;">2</td></tr>
</tbody>
<tfoot>
<tr><td style="text-align: right;">Total</td><td style="text-align: right;">6</td></tr>
</tfoot>
</table>`
	if !visualCheckHTML(t, "HTMLAutoHide", buf.String(), expected) {
		t.Errorf("unexpected table with hidden columns:\n%s", buf.String())
	}

	// Reusing the renderer must not carry the hidden columns forward.
	buf.Reset()
	table = tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(r),
		tablewriter.WithColumnWidths(tw.Mapper[int, int]{0: 0}),
	)
	if err := table.Append("Coffee", "6"); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), ">Coffee</td>") {
		t.Errorf("missing explicit zero-width column:\n%s", buf.String())
	}
}

func TestHTMLAutoHideRowspanEndsAtHiddenStart(t *testing.T) {
	var buf bytes.Buffer
	r := renderer.NewHTML()
	if err := r.Start(&buf); err != nil {
		t.Fatal(err)
	}
	r.SetAutoHiddenColumns([]bool{true, false, false})

	// The first two columns are merged horizontally. The rowspan must expire
	// in both columns, including the hidden one where the next label starts.
	span := tw.MergeStateOption{Present: true, Start: true, Span: 2}
	merged := func(vertical tw.MergeStateOption) tw.Formatting {
		return tw.Formatting{Row: tw.RowContext{Current: map[int]tw.CellContext{
			0: {Merge: tw.MergeState{Horizontal: span, Vertical: vertical}},
			1: {Align: tw.AlignCenter},
			2: {Align: tw.AlignLeft},
		}}}
	}
	r.Row([]string{"First", "", "1"}, merged(span))
	r.Row([]string{"", "", "2"}, tw.Formatting{})
	r.Row([]string{"Next", "", "3"}, merged(tw.MergeStateOption{}))
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `<tr><td style="text-align: center;">Next</td><td style="text-align: left;">3</td></tr>`) {
		t.Errorf("missing merged cell after rowspan:\n%s", buf.String())
	}
}

// TestHTMLCombinedMerge verifies HTML table rendering with both horizontal and vertical cell merges.
func TestHTMLCombinedMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeBoth}},
		}),
	)
	table.Header([]string{"Region", "Quarter", "Sales", "Target"})
	table.Append([]string{"North", "Q1", "1000", "900"})
	table.Append([]string{"North", "Q2", "1200", "1100"})
	table.Append([]string{"South", "Q1+Q2", "Q1+Q2", "2000"})
	table.Append([]string{"East", "Q1", "800", "850"})
	table.Append([]string{"East", "Q2", "950", "850"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">REGION</th><th style="text-align: center;">QUARTER</th><th style="text-align: center;">SALES</th><th style="text-align: center;">TARGET</th></tr>
</thead>
<tbody>
<tr><td rowspan="2" style="text-align: left;">North</td><td style="text-align: left;">Q1</td><td style="text-align: left;">1000</td><td style="text-align: left;">900</td></tr>
<tr><td style="text-align: left;">Q2</td><td style="text-align: left;">1200</td><td style="text-align: left;">1100</td></tr>
<tr><td style="text-align: left;">South</td><td colspan="2" style="text-align: left;">Q1+Q2</td><td style="text-align: left;">2000</td></tr>
<tr><td rowspan="2" style="text-align: left;">East</td><td style="text-align: left;">Q1</td><td style="text-align: left;">800</td><td rowspan="2" style="text-align: left;">850</td></tr>
<tr><td style="text-align: left;">Q2</td><td style="text-align: left;">950</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLCombinedMerge", buf.String(), expected) {
		t.Logf("Combined Merge Output: %s", buf.String())
		t.Error(table.Debug())
	}
}

// TestHTMLCSSClasses tests HTML table rendering with custom CSS classes for table, sections, and rows.
func TestHTMLCSSClasses(t *testing.T) {
	var buf bytes.Buffer
	htmlCfg := renderer.HTMLConfig{
		TableClass: "my-table", HeaderClass: "my-thead", BodyClass: "my-tbody",
		FooterClass: "my-tfoot", RowClass: "my-row", HeaderRowClass: "my-header-row",
		FooterRowClass: "my-footer-row",
	}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML(htmlCfg)),
		tablewriter.WithHeaderConfig(tw.CellConfig{
			Formatting: tw.CellFormatting{AutoFormat: tw.Off},
			Alignment:  tw.CellAlignment{Global: tw.AlignCenter},
		}),
	)
	table.Header([]string{"H1"})
	table.Append([]string{"R1"})
	table.Footer([]string{"F1"})
	table.Render()

	expected := `
<table class="my-table">
<thead class="my-thead">
<tr class="my-header-row"><th style="text-align: center;">H1</th></tr>
</thead>
<tbody class="my-tbody">
<tr class="my-row"><td style="text-align: left;">R1</td></tr>
</tbody>
<tfoot class="my-tfoot">
<tr class="my-footer-row"><td style="text-align: right;">F1</td></tr>
</tfoot>
</table>`
	if !visualCheckHTML(t, "HTMLCSSClasses", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLEmptyTable verifies HTML rendering for empty tables and tables with only headers.
func TestHTMLEmptyTable(t *testing.T) {
	// Test case 1: Completely empty table
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
	)
	table.Render()

	expected := `
<table>
</table>`
	if !visualCheckHTML(t, "HTMLEmptyTable", buf.String(), expected) {
		t.Logf("Empty table output: '%s'", buf.String())
		t.Error(table.Debug())
	}

	// Test case 2: Header-only table
	buf.Reset()
	tableHeaderOnly := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
	)
	tableHeaderOnly.Header([]string{"Col A"})
	tableHeaderOnly.Render()

	expectedHeaderOnly := `
<table>
<thead>
<tr><th style="text-align: center;">COL A</th></tr>
</thead>
</table>`
	if !visualCheckHTML(t, "HTMLEmptyTable_HeaderOnly", buf.String(), expectedHeaderOnly) {
		t.Log(table.Debug())
	}
}

// TestHTMLEscaping verifies HTML content escaping behavior with and without EscapeContent enabled.
func TestHTMLEscaping(t *testing.T) {
	// Test case 1: Default (EscapeContent = true)
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
	)
	table.Header([]string{"Tag", "Attribute"})
	table.Append([]string{"<br>", "should escape < & >"})
	table.Render()

	expectedEscaped := `
<table>
<thead>
<tr><th style="text-align: center;">TAG</th><th style="text-align: center;">ATTRIBUTE</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">&lt;br&gt;</td><td style="text-align: left;">should escape &lt; &amp; &gt;</td></tr>
</tbody>
</table>
`
	if !visualCheckHTML(t, "HTMLEscaping_Default", buf.String(), expectedEscaped) {
		t.Log("--- Debug Log for HTMLEscaping_Default ---")
		t.Log(table.Debug())
	}

	// Test case 2: EscapeContent = false
	buf.Reset()
	tableNoEscape := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML(renderer.HTMLConfig{EscapeContent: false})),
	)
	tableNoEscape.Header([]string{"Tag", "Attribute"})
	tableNoEscape.Append([]string{"<br>", "should NOT escape < & >"})
	tableNoEscape.Render()

	expectedUnescaped := `
<table>
<thead>
<tr><th style="text-align: center;">TAG</th><th style="text-align: center;">ATTRIBUTE</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;"><br></td><td style="text-align: left;">should NOT escape < & ></td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLEscaping_Disabled", buf.String(), expectedUnescaped) {
		t.Log("--- Debug Log for HTMLEscaping_Disabled ---")
		t.Log(table.Debug())
	}
}

func TestHTMLFooterSkipsVerticalMergeColumns(t *testing.T) {
	var buf bytes.Buffer
	htmlRenderer := renderer.NewHTML()
	if err := htmlRenderer.Start(&buf); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	firstCtx := tw.Formatting{Row: tw.RowContext{Current: map[int]tw.CellContext{
		0: {
			Data:  "A",
			Align: tw.AlignLeft,
			Merge: tw.MergeState{Vertical: tw.MergeStateOption{Present: true, Span: 2, Start: true}},
		},
		1: {Data: "B", Align: tw.AlignLeft},
	}}}
	htmlRenderer.Footer([][]string{{"A", "B"}}, firstCtx)

	secondCtx := tw.Formatting{Row: tw.RowContext{Current: map[int]tw.CellContext{
		0: {Data: "", Align: tw.AlignLeft},
		1: {Data: "C", Align: tw.AlignLeft},
	}}}
	htmlRenderer.Footer([][]string{{"", "C"}}, secondCtx)

	if err := htmlRenderer.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, `<tr><td rowspan="2" style="text-align: left;">A</td><td style="text-align: left;">B</td></tr>`) {
		t.Fatalf("first footer row does not carry the rowspan cell:\n%s", out)
	}
	if !strings.Contains(out, `<tr><td style="text-align: left;">C</td></tr>`) {
		t.Fatalf("second footer row did not skip the vertically merged column:\n%s", out)
	}
}

// TestHTMLHierarchicalMerge tests HTML table rendering with hierarchical cell merges.
func TestHTMLHierarchicalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHierarchical}},
		}),
		tablewriter.WithHeaderConfig(tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoFormat: tw.Off,
			},
			Alignment: tw.CellAlignment{Global: tw.AlignCenter},
		}),
	)
	table.Header([]string{"L1", "L2", "L3"})
	table.Append([]string{"A", "a", "1"})
	table.Append([]string{"A", "b", "2"})
	table.Append([]string{"A", "b", "3"})
	table.Append([]string{"B", "c", "4"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">L1</th><th style="text-align: center;">L2</th><th style="text-align: center;">L3</th></tr>
</thead>
<tbody>
<tr><td rowspan="3" style="text-align: left;">A</td><td style="text-align: left;">a</td><td style="text-align: left;">1</td></tr>
<tr><td rowspan="2" style="text-align: left;">b</td><td style="text-align: left;">2</td></tr>
<tr><td style="text-align: left;">3</td></tr>
<tr><td style="text-align: left;">B</td><td style="text-align: left;">c</td><td style="text-align: left;">4</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLHierarchicalMerge", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLHorizontalMerge verifies HTML table rendering with horizontal cell merges in headers, rows, and footers.
func TestHTMLHorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
			Row:    tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
			Footer: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
	)
	table.Header([]string{"A", "Merged Header", "Merged Header"})
	table.Append([]string{"Data 1", "Data 2", "Data 2"})
	table.Append([]string{"Merged Row", "Merged Row", "Data 3"})
	table.Footer([]string{"Footer 1", "Merged Footer", "Merged Footer"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">A</th><th colspan="2" style="text-align: center;">MERGED HEADER</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">Data 1</td><td colspan="2" style="text-align: left;">Data 2</td></tr>
<tr><td colspan="2" style="text-align: left;">Merged Row</td><td style="text-align: left;">Data 3</td></tr>
</tbody>
<tfoot>
<tr><td style="text-align: right;">Footer 1</td><td colspan="2" style="text-align: right;">Merged Footer</td></tr>
</tfoot>
</table>`
	if !visualCheckHTML(t, "HTMLHorizontalMerge", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLMergeBothBlock verifies that a cell merged across columns and rows
// is skipped in every column it covers in the rows below.
func TestHTMLMergeBothBlock(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeBoth}},
		}),
	)
	table.Header([]string{"Date", "Description", "Status"})
	table.Append([]string{"Holiday", "Holiday", "Closed"})
	table.Append([]string{"Holiday", "Holiday", "Open"})
	table.Append([]string{"1/2/2014", "Domain name", "Open"})
	table.Append([]string{"1/2/2014", "Hosting", "Paid"})
	table.Append([]string{"Holiday", "Domain name", "Paid"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">DATE</th><th style="text-align: center;">DESCRIPTION</th><th style="text-align: center;">STATUS</th></tr>
</thead>
<tbody>
<tr><td colspan="2" rowspan="2" style="text-align: left;">Holiday</td><td style="text-align: left;">Closed</td></tr>
<tr><td rowspan="2" style="text-align: left;">Open</td></tr>
<tr><td rowspan="2" style="text-align: left;">1/2/2014</td><td style="text-align: left;">Domain name</td></tr>
<tr><td style="text-align: left;">Hosting</td><td rowspan="2" style="text-align: left;">Paid</td></tr>
<tr><td style="text-align: left;">Holiday</td><td style="text-align: left;">Domain name</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLMergeBothBlock", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLMergeBothBlockWins verifies that a covered column's own run of the
// same value above or below a block stays a cell of its own.
func TestHTMLMergeBothBlockWins(t *testing.T) {
	render := func(rows [][]string) string {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeBoth}},
			}),
		)
		table.Header([]string{"Date", "Description", "Status"})
		for _, row := range rows {
			table.Append(row)
		}
		table.Render()
		return buf.String()
	}

	above := render([][]string{
		{"1/1/2014", "Holiday", "Closed"},
		{"Holiday", "Holiday", "Open"},
		{"Holiday", "Holiday", "Paid"},
	})
	expectedAbove := `
<table>
<thead>
<tr><th style="text-align: center;">DATE</th><th style="text-align: center;">DESCRIPTION</th><th style="text-align: center;">STATUS</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">1/1/2014</td><td style="text-align: left;">Holiday</td><td style="text-align: left;">Closed</td></tr>
<tr><td colspan="2" rowspan="2" style="text-align: left;">Holiday</td><td style="text-align: left;">Open</td></tr>
<tr><td style="text-align: left;">Paid</td></tr>
</tbody>
</table>`
	visualCheckHTML(t, "HTMLMergeBothBlockWins-above", above, expectedAbove)

	below := render([][]string{
		{"Holiday", "Holiday", "Closed"},
		{"Holiday", "Holiday", "Open"},
		{"1/2/2014", "Holiday", "Open"},
		{"1/3/2014", "Holiday", "Paid"},
	})
	expectedBelow := `
<table>
<thead>
<tr><th style="text-align: center;">DATE</th><th style="text-align: center;">DESCRIPTION</th><th style="text-align: center;">STATUS</th></tr>
</thead>
<tbody>
<tr><td colspan="2" rowspan="2" style="text-align: left;">Holiday</td><td style="text-align: left;">Closed</td></tr>
<tr><td rowspan="2" style="text-align: left;">Open</td></tr>
<tr><td style="text-align: left;">1/2/2014</td><td rowspan="2" style="text-align: left;">Holiday</td></tr>
<tr><td style="text-align: left;">1/3/2014</td><td style="text-align: left;">Paid</td></tr>
</tbody>
</table>`
	visualCheckHTML(t, "HTMLMergeBothBlockWins-below", below, expectedBelow)
}

// TestHTMLMultiLine tests HTML table rendering with multiline cell content, which stays in one row.
func TestHTMLMultiLine(t *testing.T) {
	// Test case 1: Default behavior (lines joined with <br>)
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
	)
	table.Append([]string{"Line 1\nLine 2", "Single Line"})
	table.Render()

	expected := `
<table>
<tbody>
<tr><td style="text-align: left;">Line 1<br>Line 2</td><td style="text-align: left;">Single Line</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLine_Default", buf.String(), expected) {
		t.Logf("MultiLine Default Output: %s", buf.String())
		t.Error(table.Debug())
	}

	// Test case 2: With AddLinesTag
	buf.Reset()
	tableLinesTag := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML(renderer.HTMLConfig{AddLinesTag: true})),
	)
	tableLinesTag.Append([]string{"Line 1\nLine 2", "Single Line"})
	tableLinesTag.Render()

	expectedLinesTag := `
<table>
<tbody>
<tr><td style="text-align: left;"><lines>Line 1<br>Line 2</lines></td><td style="text-align: left;">Single Line</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLine_LinesTag", buf.String(), expectedLinesTag) {
		t.Logf("MultiLine LinesTag Output: %s", buf.String())
		t.Log(table.Debug())
	}

	// Test case 3: rowspan counts rows, not lines
	buf.Reset()
	tableMerge := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
		}),
	)
	tableMerge.Append([]string{"A", "one\ntwo"})
	tableMerge.Append([]string{"A", "three"})
	tableMerge.Append([]string{"B", "four"})
	tableMerge.Render()

	expectedMerge := `
<table>
<tbody>
<tr><td rowspan="2" style="text-align: left;">A</td><td style="text-align: left;">one<br>two</td></tr>
<tr><td style="text-align: left;">three</td></tr>
<tr><td style="text-align: left;">B</td><td style="text-align: left;">four</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLine_VerticalMerge", buf.String(), expectedMerge) {
		t.Logf("MultiLine VerticalMerge Output: %s", buf.String())
		t.Error(tableMerge.Debug())
	}
}

// TestHTMLMultiLineBlankLines verifies that blank lines inside a body cell are kept,
// while the empty lines that pad a shorter cell to the row height are not.
func TestHTMLMultiLineBlankLines(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithTrimSpace(tw.Off),
		tablewriter.WithTrimLine(tw.Off),
	)
	table.Append([]string{"one\n\ntwo", "x"})
	table.Append([]string{"\nlead", "x"})
	table.Append([]string{"trail\n", "x"})
	table.Append([]string{"a\n\nb", "1\n2\n3\n4\n5"})
	table.Append([]string{"tail\n", "1\n2\n3"})
	table.Render()

	expected := `
<table>
<tbody>
<tr><td style="text-align: left;">one<br><br>two</td><td style="text-align: left;">x</td></tr>
<tr><td style="text-align: left;"><br>lead</td><td style="text-align: left;">x</td></tr>
<tr><td style="text-align: left;">trail<br></td><td style="text-align: left;">x</td></tr>
<tr><td style="text-align: left;">a<br><br>b</td><td style="text-align: left;">1<br>2<br>3<br>4<br>5</td></tr>
<tr><td style="text-align: left;">tail<br></td><td style="text-align: left;">1<br>2<br>3</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLineBlankLines", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLMultiLineHeaderFooter verifies that the lines of a multi-line header or
// footer cell stay in one cell, in a single <thead> or <tfoot>.
func TestHTMLMultiLineHeaderFooter(t *testing.T) {
	var buf bytes.Buffer
	htmlCfg := renderer.HTMLConfig{HeaderClass: "my-thead", FooterClass: "my-tfoot"}
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML(htmlCfg)),
		tablewriter.WithHeaderAutoFormat(tw.Off),
	)
	table.Header([]string{"Name\nfirst", "Age"})
	table.Append([]string{"Alice", "25"})
	table.Footer([]string{"Total\nall", "1"})
	table.Render()

	expected := `
<table>
<thead class="my-thead">
<tr><th style="text-align: center;">Name<br>first</th><th style="text-align: center;">Age</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">Alice</td><td style="text-align: left;">25</td></tr>
</tbody>
<tfoot class="my-tfoot">
<tr><td style="text-align: right;">Total<br>all</td><td style="text-align: right;">1</td></tr>
</tfoot>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLineHeaderFooter", buf.String(), expected) {
		t.Error(table.Debug())
	}

	// A table with no rows: the header is still closed before the footer opens.
	buf.Reset()
	noRows := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithHeaderAutoFormat(tw.Off),
	)
	noRows.Header([]string{"A\nB"})
	noRows.Footer([]string{"C\nD"})
	noRows.Render()

	expectedNoRows := `
<table>
<thead>
<tr><th style="text-align: center;">A<br>B</th></tr>
</thead>
<tfoot>
<tr><td style="text-align: right;">C<br>D</td></tr>
</tfoot>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLineHeaderFooter_NoRows", buf.String(), expectedNoRows) {
		t.Error(noRows.Debug())
	}

	// Lines in several columns, blank lines and vertical padding.
	buf.Reset()
	padded := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithHeaderAutoFormat(tw.Off),
		tablewriter.WithHeaderPaddingPerColumn([]tw.Padding{
			{Left: " ", Right: " ", Top: "^", Bottom: "v"},
			{Left: " ", Right: " ", Top: "^", Bottom: "v"},
			{Left: " ", Right: " ", Top: "^", Bottom: "v"},
		}),
	)
	padded.Header([]string{"Price\n\n(EUR)", "Item", "In\nstock"})
	padded.Append([]string{"1.50", "Apple", "yes"})
	padded.Render()

	expectedPadded := `
<table>
<thead>
<tr><th style="text-align: center;">Price<br><br>(EUR)</th><th style="text-align: center;">Item</th><th style="text-align: center;">In<br>stock</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">1.50</td><td style="text-align: left;">Apple</td><td style="text-align: left;">yes</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLMultiLineHeaderFooter_Padded", buf.String(), expectedPadded) {
		t.Error(padded.Debug())
	}

	// Spaces are kept when trimming is off, visualCheckHTML would ignore them.
	buf.Reset()
	untrimmed := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithHeaderAutoFormat(tw.Off),
		tablewriter.WithFooterAutoFormat(tw.Off),
		tablewriter.WithTrimSpace(tw.Off),
		tablewriter.WithTrimTab(tw.Off),
	)
	untrimmed.Header([]string{"  Gross  ", "\u00a0Net\u00a0", "  A\n    B"})
	untrimmed.Append([]string{"1", "2", "3"})
	untrimmed.Footer([]string{"  Sum  ", "\u00a04\u00a0", "  C\n    D"})
	untrimmed.Render()

	for _, want := range []string{
		`<tr><th style="text-align: center;">  Gross  </th><th style="text-align: center;">` + "\u00a0Net\u00a0" + `</th><th style="text-align: center;">  A<br>    B</th></tr>`,
		`<tr><td style="text-align: right;">  Sum  </td><td style="text-align: right;">` + "\u00a04\u00a0" + `</td><td style="text-align: right;">  C<br>    D</td></tr>`,
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("missing %q in:\n%s", want, buf.String())
		}
	}
}

// TestHTMLStructureStrict verifies the exact HTML structure of a table without whitespace or formatting variations.
func TestHTMLStructureStrict(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
	)
	table.Header([]string{"A", "B"})
	table.Append([]string{"1", "2"})
	table.Append([]string{"3", "4"})
	table.Footer([]string{"F1", "F2"})
	table.Render()

	expectedStructure := `<table><thead><tr><th style="text-align: center;">A</th><th style="text-align: center;">B</th></tr></thead><tbody><tr><td style="text-align: left;">1</td><td style="text-align: left;">2</td></tr><tr><td style="text-align: left;">3</td><td style="text-align: left;">4</td></tr></tbody><tfoot><tr><td style="text-align: right;">F1</td><td style="text-align: right;">F2</td></tr></tfoot></table>`

	outputNormalized := normalizeHTMLStrict(buf.String())
	if outputNormalized != expectedStructure {
		t.Errorf("HTMLStructureStrict: Mismatch")
		t.Errorf("Expected Structure:\n%s", expectedStructure)
		t.Errorf("Got Normalized Output:\n%s", outputNormalized)
		t.Errorf("Got Raw Output:\n%s", buf.String())
	}
}

// TestHTMLVerticalMerge tests HTML table rendering with vertical cell merges based on repeated values.
func TestHTMLVerticalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
		}),
	)
	table.Header([]string{"Category", "Item", "Value"})
	table.Append([]string{"Fruit", "Apple", "10"})
	table.Append([]string{"Fruit", "Banana", "5"})
	table.Append([]string{"Fruit", "Orange", "8"})
	table.Append([]string{"Dairy", "Milk", "2"})
	table.Append([]string{"Dairy", "Cheese", "4"})
	table.Append([]string{"Other", "Bread", "3"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">CATEGORY</th><th style="text-align: center;">ITEM</th><th style="text-align: center;">VALUE</th></tr>
</thead>
<tbody>
<tr><td rowspan="3" style="text-align: left;">Fruit</td><td style="text-align: left;">Apple</td><td style="text-align: left;">10</td></tr>
<tr><td style="text-align: left;">Banana</td><td style="text-align: left;">5</td></tr>
<tr><td style="text-align: left;">Orange</td><td style="text-align: left;">8</td></tr>
<tr><td rowspan="2" style="text-align: left;">Dairy</td><td style="text-align: left;">Milk</td><td style="text-align: left;">2</td></tr>
<tr><td style="text-align: left;">Cheese</td><td style="text-align: left;">4</td></tr>
<tr><td style="text-align: left;">Other</td><td style="text-align: left;">Bread</td><td style="text-align: left;">3</td></tr>
</tbody>
</table>`
	if !visualCheckHTML(t, "HTMLVerticalMerge", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLWithFooterAndAlignment tests an HTML table with a footer and custom column alignments.
func TestHTMLWithFooterAndAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewHTML()),
		tablewriter.WithHeaderConfig(tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoFormat: tw.Off,
			},
			Alignment: tw.CellAlignment{Global: tw.AlignCenter},
		}),
		tablewriter.WithRowConfig(tw.CellConfig{
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignRight, tw.AlignCenter}},
		}),
		tablewriter.WithFooterConfig(tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignRight},
		}),
	)
	table.Header([]string{"Item", "Qty", "Price"})
	table.Append([]string{"Apple", "5", "1.20"})
	table.Append([]string{"Banana", "12", "0.35"})
	table.Footer([]string{"", "Total", "7.20"})
	table.Render()

	expected := `
<table>
<thead>
<tr><th style="text-align: center;">Item</th><th style="text-align: center;">Qty</th><th style="text-align: center;">Price</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">Apple</td><td style="text-align: right;">5</td><td style="text-align: center;">1.20</td></tr>
<tr><td style="text-align: left;">Banana</td><td style="text-align: right;">12</td><td style="text-align: center;">0.35</td></tr>
</tbody>
<tfoot>
<tr><td style="text-align: right;"></td><td style="text-align: right;">Total</td><td style="text-align: right;">7.20</td></tr>
</tfoot>
</table>`
	if !visualCheckHTML(t, "HTMLWithFooterAndAlignment", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestHTMLAutoHideEmptyColumns verifies that WithAutoHide(tw.On) omits empty columns
// from Header, Row, and Footer in HTML output, while preserving non-empty columns
// even when given an explicit zero width.
func TestHTMLAutoHideEmptyColumns(t *testing.T) {
	t.Run("hides empty column in header, body, and footer", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
		)
		table.Header([]string{"Item", "Notes", "Price"})
		table.Append([]string{"Apple", "", "1.20"})
		table.Append([]string{"Banana", "", "0.35"})
		table.Footer([]string{"Total", "", "1.55"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr><th style="text-align: center;">ITEM</th><th style="text-align: center;">PRICE</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">Apple</td><td style="text-align: left;">1.20</td></tr>
<tr><td style="text-align: left;">Banana</td><td style="text-align: left;">0.35</td></tr>
</tbody>
<tfoot>
<tr><td style="text-align: right;">Total</td><td style="text-align: right;">1.55</td></tr>
</tfoot>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideEmptyColumns", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("explicit zero width does not hide non-empty column", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithColumnWidths(tw.Mapper[int, int]{1: 0}),
		)
		table.Header([]string{"SKU", "Tag", "Notes"})
		table.Append([]string{"A12", "label", ""})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr><th style="text-align: center;">SKU</th><th style="text-align: center;">TAG</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">A12</td><td style="text-align: left;">label</td></tr>
</tbody>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideExplicitZeroWidth", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
	t.Run("colspan of a merged footer excludes hidden columns", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
		)
		table.Header([]string{"A", "A", "N", "B"})
		table.Append([]string{"x", "x", "", "x"})
		table.Footer([]string{"", "", "", "Total"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr><th style="text-align: center;">A</th><th style="text-align: center;">A</th><th style="text-align: center;">B</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">x</td><td style="text-align: left;">x</td><td style="text-align: left;">x</td></tr>
</tbody>
<tfoot>
<tr><td colspan="3" style="text-align: right;">Total</td></tr>
</tfoot>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideFooterColspan", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
	t.Run("merged footer starting in a hidden column keeps its text", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
		)
		table.Header([]string{"N", "A", "B"})
		table.Append([]string{"", "a", "b"})
		table.Footer([]string{"", "", "Total"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr><th style="text-align: center;">A</th><th style="text-align: center;">B</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">a</td><td style="text-align: left;">b</td></tr>
</tbody>
<tfoot>
<tr><td colspan="2" style="text-align: right;">Total</td></tr>
</tfoot>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideFooterMergeStartHidden", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
	t.Run("merged header starting in a hidden column keeps its text", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
		)
		table.Header([]string{"X", "X", "B"})
		table.Append([]string{"", "a", "b"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr><th style="text-align: center;">X</th><th style="text-align: center;">B</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">a</td><td style="text-align: left;">b</td></tr>
</tbody>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideHeaderMergeStartHidden", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
	t.Run("merged cell starting in a hidden column takes the first visible alignment", func(t *testing.T) {
		var buf bytes.Buffer
		align := tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignCenter, tw.AlignRight}}
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
			tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
			tablewriter.WithHeaderAlignmentConfig(align),
			tablewriter.WithFooterAlignmentConfig(align),
		)
		table.Header([]string{"X", "X", "B"})
		table.Append([]string{"", "a", "b"})
		table.Footer([]string{"", "", "Total"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr><th style="text-align: center;">X</th><th style="text-align: right;">B</th></tr>
</thead>
<tbody>
<tr><td style="text-align: left;">a</td><td style="text-align: left;">b</td></tr>
</tbody>
<tfoot>
<tr><td colspan="2" style="text-align: center;">Total</td></tr>
</tfoot>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideMergeStartHiddenAlignment", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
	t.Run("hiding every column leaves an empty header row", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewHTML()),
			tablewriter.WithAutoHide(tw.On),
		)
		table.Header([]string{"A", "B"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		expected := `
<table>
<thead>
<tr></tr>
</thead>
</table>`
		if !visualCheckHTML(t, "HTMLAutoHideAllColumnsHidden", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}

// TestHTMLCaption verifies that a caption is an escaped <caption> element inside the
// table, and not plain text next to it.
func TestHTMLCaption(t *testing.T) {
	tests := []struct {
		name     string
		config   renderer.HTMLConfig
		caption  tw.Caption
		expected string
	}{
		{
			name:     "default spot",
			config:   renderer.HTMLConfig{EscapeContent: true},
			caption:  tw.Caption{Text: "Latency <50ms & \x1b[31mup\x1b[0m"},
			expected: `<caption style="caption-side: bottom; text-align: center;">Latency &lt;50ms &amp; up</caption>`,
		},
		{
			name:     "top left, two lines",
			config:   renderer.HTMLConfig{EscapeContent: true},
			caption:  tw.Caption{Text: "Q1\nQ2", Spot: tw.SpotTopLeft},
			expected: `<caption style="caption-side: top; text-align: left;">Q1<br>Q2</caption>`,
		},
		{
			name:     "content not escaped",
			caption:  tw.Caption{Text: "<b>Q1</b>", Spot: tw.SpotTopRight},
			expected: `<caption style="caption-side: top; text-align: right;"><b>Q1</b></caption>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewHTML(tt.config)))
			table.Caption(tt.caption)
			table.Header("Name")
			table.Append("api")
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			expected := `
<table>
` + tt.expected + `
<thead>
  <tr><th style="text-align: center;">NAME</th></tr>
</thead>
<tbody>
  <tr><td style="text-align: left;">api</td></tr>
</tbody>
</table>
`
			if !visualCheck(t, "HTMLCaption", buf.String(), expected) {
				t.Error(table.Debug())
			}
		})
	}
}
