package tests

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

var svgRootWidthRe = regexp.MustCompile(`<svg[^>]*\bwidth="([0-9.]+)"`)

// xmlNode represents a node in the XML tree for structural comparison
type xmlNode struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Content string     `xml:",chardata"`
	Nodes   []xmlNode  `xml:",any"`
}

// svgBox is a cell rect or a border line segment.
type svgBox struct {
	x1, y1, x2, y2 float64
}

func compareFloatStrings(a, b string) bool {
	f1, err1 := strconv.ParseFloat(a, 64)
	f2, err2 := strconv.ParseFloat(b, 64)

	if err1 != nil || err2 != nil {
		return a == b
	}

	const epsilon = 0.0001
	return math.Abs(f1-f2) < epsilon
}

// compareSVGStructure does structural XML comparison
func compareSVGStructure(actual, expected string) (bool, error) {
	var actualNode, expectedNode xmlNode

	if err := xml.Unmarshal([]byte(actual), &actualNode); err != nil {
		return false, err
	}
	if err := xml.Unmarshal([]byte(expected), &expectedNode); err != nil {
		return false, err
	}

	return compareXMLNodes(actualNode, expectedNode), nil
}

// compareXMLNodes recursively compares XML nodes
func compareXMLNodes(a, b xmlNode) bool {
	if a.XMLName != b.XMLName {
		return false
	}

	// Compare attributes
	if len(a.Attrs) != len(b.Attrs) {
		return false
	}

	attrMap := make(map[xml.Name]string)
	for _, attr := range a.Attrs {
		attrMap[attr.Name] = attr.Value
	}

	for _, attr := range b.Attrs {
		aVal, ok := attrMap[attr.Name]
		if !ok {
			return false
		}

		if isNumericAttribute(attr.Name.Local) {
			if !compareFloatStrings(aVal, attr.Value) {
				return false
			}
		} else if aVal != attr.Value {
			return false
		}
	}

	// Compare content
	if strings.TrimSpace(a.Content) != strings.TrimSpace(b.Content) {
		return false
	}

	// Compare children
	if len(a.Nodes) != len(b.Nodes) {
		return false
	}

	for i := range a.Nodes {
		if !compareXMLNodes(a.Nodes[i], b.Nodes[i]) {
			return false
		}
	}

	return true
}

// defaultSVGConfigForTests provides a consistent SVG config for tests.
// Parameter debug enables debug logging if true.
// Returns an SVGConfig struct with default settings.
func defaultSVGConfigForTests(debug bool) renderer.SVGConfig {
	return renderer.SVGConfig{
		FontFamily:              "Arial",
		FontSize:                10,
		LineHeightFactor:        1.2,
		Padding:                 3,
		StrokeWidth:             1,
		StrokeColor:             "black",
		HeaderBG:                "#DDD",
		RowBG:                   "#FFF",
		RowAltBG:                "#EEE",
		FooterBG:                "#DDD",
		HeaderColor:             "#000",
		RowColor:                "#000",
		FooterColor:             "#000",
		ApproxCharWidthFactor:   0.6,
		MinColWidth:             20,
		RenderTWConfigOverrides: true,
		Debug:                   debug,
	}
}

// Helper functions
func isNumericAttribute(name string) bool {
	numericAttrs := map[string]bool{
		"x": true, "y": true, "width": true, "height": true,
		"x1": true, "y1": true, "x2": true, "y2": true,
		"font-size": true, "stroke-width": true,
	}
	return numericAttrs[name]
}

// normalizeSVG performs lightweight normalization for fast comparison
func normalizeSVG(s string) string {
	s = strings.TrimSpace(s)

	// Remove comments
	s = regexp.MustCompile(`<!--.*?-->`).ReplaceAllString(s, "")

	// Normalize whitespace
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`>\s+<`).ReplaceAllString(s, "><")

	// Normalize self-closing tags
	s = regexp.MustCompile(`\s*/>`).ReplaceAllString(s, "/>")

	// Normalize numeric values (1.0 -> 1, 0.500 -> 0.5)
	s = regexp.MustCompile(`(\d+)\.0([^0-9])`).ReplaceAllString(s, "$1$2")
	s = regexp.MustCompile(`(\d+\.\d+)0([^0-9])`).ReplaceAllString(s, "$1$2")
	s = regexp.MustCompile(`\.0([^0-9])`).ReplaceAllString(s, "$1")

	return s
}

// parseSVGBoxes returns the cell rects and border lines in svg.
func parseSVGBoxes(t *testing.T, svg string) (rects, lines []svgBox) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		attr := make(map[string]float64)
		for _, a := range el.Attr {
			attr[a.Name.Local], _ = strconv.ParseFloat(a.Value, 64)
		}
		switch el.Name.Local {
		case "rect":
			x, y := attr["x"], attr["y"]
			rects = append(rects, svgBox{x, y, x + attr["width"], y + attr["height"]})
		case "line":
			lines = append(lines, svgBox{attr["x1"], attr["y1"], attr["x2"], attr["y2"]})
		}
	}
	return rects, lines
}

func showFormattedDiff(t *testing.T, actual, expected string) {
	t.Helper()
	format := func(s string) string {
		var buf bytes.Buffer
		enc := xml.NewEncoder(&buf)
		enc.Indent("", "  ")
		if err := enc.Encode(xml.NewDecoder(strings.NewReader(s))); err != nil {
			return s
		}
		return buf.String()
	}

	t.Logf("--- EXPECTED (Formatted) ---\n%s", format(expected))
	t.Logf("--- ACTUAL (Formatted) ---\n%s", format(actual))
}

// svgRootWidth renders a single-column SVG table whose only cell is content and
// returns the width of the root <svg> element.
func svgRootWidth(t *testing.T, content string) float64 {
	t.Helper()
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG(svgCfg)))
	table.Append([]string{content})
	table.Render()

	m := svgRootWidthRe.FindStringSubmatch(buf.String())
	if m == nil {
		t.Fatalf("no width attribute found in SVG output:\n%s", buf.String())
	}
	w, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		t.Fatalf("failed to parse width %q: %v", m[1], err)
	}
	return w
}

// visualCheckSVG is the main comparison function
func visualCheckSVG(t *testing.T, testName, actual, expected string) bool {
	t.Helper()

	// First try normalized string comparison
	normActual := normalizeSVG(actual)
	normExpected := normalizeSVG(expected)

	if normActual == normExpected {
		return true
	}

	// If strings differ, try structural comparison
	ok, err := compareSVGStructure(normActual, normExpected)
	if err != nil {
		t.Logf("Structural comparison failed: %v", err)
	} else if ok {
		return true
	}

	// Both comparisons failed - show formatted diff
	t.Errorf("%s: SVG output mismatch", testName)
	showFormattedDiff(t, normActual, normExpected)
	return false
}

func TestSVGAllRowsHorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(svgCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
	)
	if err := table.Append([]string{"Left", "Left", "Right"}); err != nil {
		t.Fatal(err)
	}
	if err := table.Append([]string{"Single", "Merged", "Merged"}); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	var svg struct {
		Rect []struct {
			X     float64 `xml:"x,attr"`
			Width float64 `xml:"width,attr"`
		} `xml:"rect"`
		Text []string `xml:"text"`
	}
	if err := xml.Unmarshal(buf.Bytes(), &svg); err != nil {
		t.Fatalf("invalid SVG XML: %v\n%s", err, buf.String())
	}

	wantText := []string{"Left", "Right", "Single", "Merged"}
	if !slices.Equal(svg.Text, wantText) {
		t.Fatalf("rendered text = %q, want %q\nSVG:\n%s", svg.Text, wantText, buf.String())
	}
	if len(svg.Rect) != 4 {
		t.Fatalf("got %d cell rects, want 4", len(svg.Rect))
	}
	// Row 1 ("Left"+"Right") and row 2 ("Single"+"Merged") should share the same right edge.
	row1End := svg.Rect[1].X + svg.Rect[1].Width
	row2End := svg.Rect[3].X + svg.Rect[3].Width
	if math.Abs(row1End-row2End) > 0.01 {
		t.Fatalf("row right edges differ: row1=%.2f, row2=%.2f", row1End, row2End)
	}
}

func TestSVGAutoHide(t *testing.T) {
	render := func(t *testing.T, header, row, footer []string, autoHide tw.State) string {
		t.Helper()
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
			tablewriter.WithAutoHide(autoHide),
		)
		table.Header(header)
		table.Append(row)
		table.Footer(footer)
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	for _, tt := range []struct {
		name                            string
		header, row, footer             []string
		wantHeader, wantRow, wantFooter []string
		hidden                          string
	}{
		{"first", []string{"Note", "Name", "Qty"}, []string{"", "apple", "3"}, []string{"", "Total", "3"}, []string{"Name", "Qty"}, []string{"apple", "3"}, []string{"Total", "3"}, "NOTE"},
		{"middle", []string{"Name", "Note", "Qty"}, []string{"apple", "", "3"}, []string{"Total", "", "3"}, []string{"Name", "Qty"}, []string{"apple", "3"}, []string{"Total", "3"}, "NOTE"},
		{"last", []string{"Name", "Qty", "Note"}, []string{"apple", "3", ""}, []string{"Total", "3", ""}, []string{"Name", "Qty"}, []string{"apple", "3"}, []string{"Total", "3"}, "NOTE"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.header, tt.row, tt.footer, tw.On)
			if strings.Contains(got, ">"+tt.hidden+"<") {
				t.Errorf("hidden column %s still rendered:\n%s", tt.hidden, got)
			}
			if want := render(t, tt.wantHeader, tt.wantRow, tt.wantFooter, tw.On); got != want {
				t.Errorf("AutoHide output differs from table without hidden column:\ngot:\n%s\nwant:\n%s", got, want)
			}
			if disabled := render(t, tt.header, tt.row, tt.footer, tw.Off); !strings.Contains(disabled, ">"+tt.hidden+"<") {
				t.Errorf("AutoHide disabled should keep hidden column:\n%s", disabled)
			}
		})
	}
}

func TestSVGAutoHideAllColumns(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
		tablewriter.WithAutoHide(tw.On),
	)
	table.Header([]string{"SKU", "QTY"})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	want := `<svg xmlns="http://www.w3.org/2000/svg" width="2.00" height="2.00"></svg>`
	if got := buf.String(); got != want {
		t.Errorf("all columns hidden:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSVGAutoHideHorizontalMerge(t *testing.T) {
	render := func(header, row []string) string {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
		)
		table.Header(header)
		table.Append(row)
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	// The header merge starts on the hidden column.
	got := render([]string{"Name", "Info", "Info"}, []string{"apple", "", "3"})
	want := render([]string{"Name", "Info"}, []string{"apple", "3"})
	if got != want {
		t.Errorf("AutoHide output differs from table without hidden column:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSVGAutoHideZeroColumnWidth(t *testing.T) {
	render := func(autoHide tw.State, opts ...tablewriter.Option) string {
		var buf bytes.Buffer
		opts = append(opts,
			tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
			tablewriter.WithAutoHide(autoHide),
		)
		table := tablewriter.NewTable(&buf, opts...)
		table.Append([]string{"A", "label", "2"})
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	// An explicit zero width does not hide a column that has content.
	for _, autoHide := range []tw.State{tw.On, tw.Off} {
		got := render(autoHide, tablewriter.WithColumnWidths(tw.Mapper[int, int]{1: 0}))
		if want := render(autoHide); got != want {
			t.Errorf("AutoHide %v: zero column width changed the output:\ngot:\n%s\nwant:\n%s", autoHide, got, want)
		}
	}
}

// TestSVGBasicTable tests rendering a basic SVG table.
// Parameter t is the testing context.
// No return value; logs debug info on failure.
func TestSVGBasicTable(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(true)
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG(svgCfg)))
	table.Header([]string{"Name", "Age", "City"})
	table.Append([]string{"Alice", "25", "New York"})
	table.Append([]string{"Bob", "30", "Boston"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="118"height="58"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="36"height="18"fill="#DDD"/><text x="19"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">NAME</text><rect x="38"y="1"width="24"height="18"fill="#DDD"/><text x="50"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">AGE</text><rect x="63"y="1"width="54"height="18"fill="#DDD"/><text x="90"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">CITY</text><rect x="1"y="20"width="36"height="18"fill="#FFF"/><text x="4"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">Alice</text><rect x="38"y="20"width="24"height="18"fill="#FFF"/><text x="41"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">25</text><rect x="63"y="20"width="54"height="18"fill="#FFF"/><text x="66"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">New York</text><rect x="1"y="39"width="36"height="18"fill="#EEE"/><text x="4"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">Bob</text><rect x="38"y="39"width="24"height="18"fill="#EEE"/><text x="41"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">30</text><rect x="63"y="39"width="54"height="18"fill="#EEE"/><text x="66"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">Boston</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="117.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="117.5"y2="19.5"/><line x1="0.5"y1="38.5"x2="117.5"y2="38.5"/><line x1="0.5"y1="57.5"x2="117.5"y2="57.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="57.5"/><line x1="37.5"y1="0.5"x2="37.5"y2="57.5"/><line x1="62.5"y1="0.5"x2="62.5"y2="57.5"/><line x1="117.5"y1="0.5"x2="117.5"y2="57.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGBasicTable", buf.String(), expected) {
		t.Log("--- Debug Log for SVGBasicTable ---")
		t.Log(table.Debug())
	}
}

// TestSVGColumnAlignmentOverride tests SVG with column alignment overrides.
// Parameter t is the testing context.
// No return value;
func TestSVGColumnAlignmentOverride(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(svgCfg)),
		tablewriter.WithHeaderConfig(tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}, Formatting: tw.CellFormatting{AutoFormat: tw.Off}}),
		tablewriter.WithRowConfig(tw.CellConfig{
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignRight, tw.AlignCenter, tw.AlignLeft}},
		}),
	)
	table.Header([]string{"H1", "H2", "H3"})
	table.Append([]string{"R1C1", "R1C2", "R1C3"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="94"height="39"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="30"height="18"fill="#DDD"/><text x="16"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">H1</text><rect x="32"y="1"width="30"height="18"fill="#DDD"/><text x="47"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">H2</text><rect x="63"y="1"width="30"height="18"fill="#DDD"/><text x="78"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">H3</text><rect x="1"y="20"width="30"height="18"fill="#FFF"/><text x="28"y="29"fill="#000"text-anchor="end"dominant-baseline="middle">R1C1</text><rect x="32"y="20"width="30"height="18"fill="#FFF"/><text x="47"y="29"fill="#000"text-anchor="middle"dominant-baseline="middle">R1C2</text><rect x="63"y="20"width="30"height="18"fill="#FFF"/><text x="66"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">R1C3</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="93.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="93.5"y2="19.5"/><line x1="0.5"y1="38.5"x2="93.5"y2="38.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="38.5"/><line x1="31.5"y1="0.5"x2="31.5"y2="38.5"/><line x1="62.5"y1="0.5"x2="62.5"y2="38.5"/><line x1="93.5"y1="0.5"x2="93.5"y2="38.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGColumnAlignmentOverride", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// TestSVGCombiningMarkColumnWidth verifies that combining marks, which occupy no
// display cells of their own, do not widen a column. "é" (e followed by a
// combining acute accent) has the display width of a single "e" even though it
// is two runes; sizing by rune count would make the column too wide.
func TestSVGCombiningMarkColumnWidth(t *testing.T) {
	combining := svgRootWidth(t, "é") // e + combining acute, display width 1
	plain := svgRootWidth(t, "e")      // display width 1

	if combining != plain {
		t.Errorf("combining mark widened the column: width(e+U+0301)=%v, width(e)=%v; want equal", combining, plain)
	}
}

// TestSVGEmptyTable tests rendering empty and header-only SVG tables.
// Parameter t is the testing context.
// No return value; logs debug info on failure.
func TestSVGEmptyTable(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG(svgCfg)))
	table.Render()
	expectedEmpty := `<svg xmlns="http://www.w3.org/2000/svg"width="2"height="2"></svg>`
	if !visualCheckSVG(t, "SVGEmptyTable_CompletelyEmpty", buf.String(), expectedEmpty) {
		t.Logf("Empty table output: '%s'", buf.String())
		t.Log(table.Debug())
	}
	buf.Reset()
	tableHeaderOnly := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG(svgCfg)))
	tableHeaderOnly.Header([]string{"Test"})
	tableHeaderOnly.Render()
	expectedHeaderOnly := `<svg xmlns="http://www.w3.org/2000/svg"width="32"height="20"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="30"height="18"fill="#DDD"/><text x="16"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">TEST</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="31.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="31.5"y2="19.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="19.5"/><line x1="31.5"y1="0.5"x2="31.5"y2="19.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGEmptyTable_HeaderOnly", buf.String(), expectedHeaderOnly) {
		t.Log(table.Debug())
	}
}

// TestSVGHierarchicalMerge tests SVG rendering with hierarchical merging.
// Parameter t is the testing context.
// No return value; logs debug info on failure.
func TestSVGHierarchicalMerge(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(svgCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
			Row:    tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHierarchical}},
		}),
	)
	table.Header([]string{"L1", "L2", "L3"})
	table.Append([]string{"A", "a", "1"})
	table.Append([]string{"A", "b", "2"})
	table.Append([]string{"A", "b", "3"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="76"height="77"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="24"height="18"fill="#DDD"/><text x="13"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">L 1</text><rect x="26"y="1"width="24"height="18"fill="#DDD"/><text x="38"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">L 2</text><rect x="51"y="1"width="24"height="18"fill="#DDD"/><text x="63"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">L 3</text><rect x="1"y="20"width="24"height="56"fill="#FFF"/><text x="4"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">A</text><rect x="26"y="20"width="24"height="18"fill="#FFF"/><text x="29"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">a</text><rect x="51"y="20"width="24"height="18"fill="#FFF"/><text x="54"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">1</text><rect x="26"y="39"width="24"height="37"fill="#EEE"/><text x="29"y="57.5"fill="#000"text-anchor="start"dominant-baseline="middle">b</text><rect x="51"y="39"width="24"height="18"fill="#EEE"/><text x="54"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">2</text><rect x="51"y="58"width="24"height="18"fill="#FFF"/><text x="54"y="67"fill="#000"text-anchor="start"dominant-baseline="middle">3</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="75.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="75.5"y2="19.5"/><line x1="25.5"y1="38.5"x2="75.5"y2="38.5"/><line x1="50.5"y1="57.5"x2="75.5"y2="57.5"/><line x1="0.5"y1="76.5"x2="75.5"y2="76.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="76.5"/><line x1="25.5"y1="0.5"x2="25.5"y2="76.5"/><line x1="50.5"y1="0.5"x2="50.5"y2="76.5"/><line x1="75.5"y1="0.5"x2="75.5"y2="76.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGHierarchicalMerge", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// TestSVGHorizontalMerge tests SVG with horizontal merging.
// Parameter t is the testing context.
// No return value;
func TestSVGHorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(svgCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Merging:   tw.CellMerging{Mode: tw.MergeHorizontal},
				Alignment: tw.CellAlignment{Global: tw.AlignCenter},
			},
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}, Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
		}),
	)
	table.Header([]string{"A", "Merged Header", "Merged Header"})
	table.Append([]string{"Data 1", "Data 2", "Data 2"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg" width="136" height="39" font-family="Arial" font-size="10"><style>text { stroke: none; }</style><rect x="1" y="1" width="42" height="18" fill="#DDD"/><text x="22" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">A</text><rect x="44" y="1" width="91" height="18" fill="#DDD"/><text x="89.5" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">MERGED HEADER</text><rect x="1" y="20" width="42" height="18" fill="#FFF"/><text x="4" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">Data 1</text><rect x="44" y="20" width="91" height="18" fill="#FFF"/><text x="47" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">Data 2</text><g class="table-borders" stroke="black" stroke-width="1" stroke-linecap="square"><line x1="0.5" y1="0.5" x2="135.5" y2="0.5"/><line x1="0.5" y1="19.5" x2="135.5" y2="19.5"/><line x1="0.5" y1="38.5" x2="135.5" y2="38.5"/><line x1="0.5" y1="0.5" x2="0.5" y2="38.5"/><line x1="43.5" y1="0.5" x2="43.5" y2="38.5"/><line x1="135.5" y1="0.5" x2="135.5" y2="38.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGHorizontalMerge", buf.String(), expected) {
		t.Log("--- Debug Log for SVGHorizontalMerge ---")
		t.Log(table.Debug())
	}
}

// TestSVGHorizontalMergeKeepsSpannedColumns tests that a horizontal merge in one row
// does not hide the cells of the spanned columns in the other rows.
// Parameter t is the testing context.
// No return value;
func TestSVGHorizontalMergeKeepsSpannedColumns(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
	)
	table.Header([]string{"Region", "Quarter", "Quarter", "Sales"})
	table.Append([]string{"North", "Q1 & Q2", "Q1 & Q2", "$2200"})
	table.Append([]string{"South", "Q1", "Q2", "$1000"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg" width="179" height="58" font-family="Arial" font-size="10"><style>text { stroke: none; }</style><rect x="1" y="1" width="42" height="18" fill="#DDD"/><text x="22" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">REGION</text><rect x="44" y="1" width="48" height="18" fill="#DDD"/><text x="68" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">QUARTER</text><rect x="93" y="1" width="48" height="18" fill="#DDD"/><text x="117" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">QUARTER</text><rect x="142" y="1" width="36" height="18" fill="#DDD"/><text x="160" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">SALES</text><rect x="1" y="20" width="42" height="18" fill="#FFF"/><text x="4" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">North</text><rect x="44" y="20" width="97" height="18" fill="#FFF"/><text x="47" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">Q1 &amp; Q2</text><rect x="142" y="20" width="36" height="18" fill="#FFF"/><text x="145" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">$2200</text><rect x="1" y="39" width="42" height="18" fill="#EEE"/><text x="4" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">South</text><rect x="44" y="39" width="48" height="18" fill="#EEE"/><text x="47" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">Q1</text><rect x="93" y="39" width="48" height="18" fill="#EEE"/><text x="96" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">Q2</text><rect x="142" y="39" width="36" height="18" fill="#EEE"/><text x="145" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">$1000</text><g class="table-borders" stroke="black" stroke-width="1" stroke-linecap="square"><line x1="0.50" y1="0.50" x2="178.50" y2="0.50"/><line x1="0.50" y1="19.50" x2="178.50" y2="19.50"/><line x1="0.50" y1="38.50" x2="178.50" y2="38.50"/><line x1="0.50" y1="57.50" x2="178.50" y2="57.50"/><line x1="0.50" y1="0.50" x2="0.50" y2="57.50"/><line x1="43.50" y1="0.50" x2="43.50" y2="57.50"/><line x1="92.50" y1="0.50" x2="92.50" y2="19.50"/><line x1="92.50" y1="38.50" x2="92.50" y2="57.50"/><line x1="141.50" y1="0.50" x2="141.50" y2="57.50"/><line x1="178.50" y1="0.50" x2="178.50" y2="57.50"/></g></svg>`
	if !visualCheckSVG(t, "SVGHorizontalMergeKeepsSpannedColumns", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

func TestSVGHorizontalMergeOverlappingAndNestedSpans(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
	)
	table.Header([]string{"A", "B", "C", "D"})
	table.Append([]string{"Left span content", "Left span content", "x", "tail"})
	table.Append([]string{"x", "Right span content", "Right span content", "tail"})
	table.Append([]string{"Outer span across three", "Outer span across three", "Outer span across three", "tail"})
	table.Append([]string{"x", "Nested inner span", "Nested inner span", "tail"})
	table.Render()

	svg := buf.String()
	expectedFragments := []string{
		"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"212.00\" height=\"96.00\"",
		"<rect x=\"1.00\" y=\"1.00\" width=\"57.00\"",
		"<rect x=\"59.00\" y=\"1.00\" width=\"78.50\"",
		"<rect x=\"138.50\" y=\"1.00\" width=\"41.50\"",
		"<rect x=\"1.00\" y=\"20.00\" width=\"136.50\"",
		"<rect x=\"59.00\" y=\"39.00\" width=\"121.00\"",
		"<rect x=\"1.00\" y=\"58.00\" width=\"179.00\"",
		"<rect x=\"59.00\" y=\"77.00\" width=\"121.00\"",
	}
	for _, fragment := range expectedFragments {
		if !strings.Contains(svg, fragment) {
			t.Errorf("SVG output missing %q:\n%s", fragment, svg)
		}
	}
	for _, text := range []string{"Left span content", "Right span content", "Outer span across three", "Nested inner span"} {
		if count := strings.Count(svg, ">"+text+"</text>"); count != 1 {
			t.Errorf("SVG output contains %q %d times, want 1", text, count)
		}
	}
}

// TestSVGHorizontalMergeWiderThanColumns tests that the spanned columns grow when
// the merged text is wider than they are.
// Parameter t is the testing context.
// No return value;
func TestSVGHorizontalMergeWiderThanColumns(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHorizontal}},
		}),
	)
	table.Header([]string{"Item", "East", "West"})
	table.Append([]string{"Total", "Combined sales", "Combined sales"})
	table.Append([]string{"North", "10", "20"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg" width="136" height="58" font-family="Arial" font-size="10"><style>text { stroke: none; }</style><rect x="1" y="1" width="36" height="18" fill="#DDD"/><text x="19" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">ITEM</text><rect x="38" y="1" width="48" height="18" fill="#DDD"/><text x="62" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">EAST</text><rect x="87" y="1" width="48" height="18" fill="#DDD"/><text x="111" y="10" fill="#000" text-anchor="middle" dominant-baseline="middle">WEST</text><rect x="1" y="20" width="36" height="18" fill="#FFF"/><text x="4" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">Total</text><rect x="38" y="20" width="97" height="18" fill="#FFF"/><text x="41" y="29" fill="#000" text-anchor="start" dominant-baseline="middle">Combined sales</text><rect x="1" y="39" width="36" height="18" fill="#EEE"/><text x="4" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">North</text><rect x="38" y="39" width="48" height="18" fill="#EEE"/><text x="41" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">10</text><rect x="87" y="39" width="48" height="18" fill="#EEE"/><text x="90" y="48" fill="#000" text-anchor="start" dominant-baseline="middle">20</text><g class="table-borders" stroke="black" stroke-width="1" stroke-linecap="square"><line x1="0.50" y1="0.50" x2="135.50" y2="0.50"/><line x1="0.50" y1="19.50" x2="135.50" y2="19.50"/><line x1="0.50" y1="38.50" x2="135.50" y2="38.50"/><line x1="0.50" y1="57.50" x2="135.50" y2="57.50"/><line x1="0.50" y1="0.50" x2="0.50" y2="57.50"/><line x1="37.50" y1="0.50" x2="37.50" y2="57.50"/><line x1="86.50" y1="0.50" x2="86.50" y2="19.50"/><line x1="86.50" y1="38.50" x2="86.50" y2="57.50"/><line x1="135.50" y1="0.50" x2="135.50" y2="57.50"/></g></svg>`
	if !visualCheckSVG(t, "SVGHorizontalMergeWiderThanColumns", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// TestSVGMaxWidth verifies that a table width limit wraps the text of an SVG table.
func TestSVGMaxWidth(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG()),
		tablewriter.WithMaxWidth(25),
	)
	table.Header([]string{"Item", "Note"})
	if err := table.Append([]string{"Milk", "a long note that has to wrap"}); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	var svg struct {
		Text []string `xml:"text"`
	}
	if err := xml.Unmarshal(buf.Bytes(), &svg); err != nil {
		t.Fatalf("invalid SVG XML: %v\n%s", err, buf.String())
	}
	want := []string{"ITEM", "NOTE", "Milk", "a long note that", "", "has to wrap"}
	if !slices.Equal(svg.Text, want) {
		t.Errorf("rendered text = %q, want %q", svg.Text, want)
	}
}

// TestSVGMergedCellsHaveNoGridLines checks that no border line crosses the
// interior of a cell. A merged cell is one rect spanning several rows or
// columns, and a grid line drawn through it also crosses its centered text.
func TestSVGMergedCellsHaveNoGridLines(t *testing.T) {
	const eps = 0.01
	tests := []struct {
		name string
		mode int
		rows [][]string
	}{
		{"vertical", tw.MergeVertical, [][]string{{"Fruit", "Apple"}, {"Fruit", "Banana"}}},
		{"horizontal", tw.MergeHorizontal, [][]string{{"North", "Q1 & Q2", "Q1 & Q2"}, {"South", "Q1", "Q2"}}},
		{"hierarchical", tw.MergeHierarchical, [][]string{{"A", "a", "1"}, {"A", "b", "2"}, {"A", "b", "3"}}},
		{"both", tw.MergeBoth, [][]string{{"x", "x", "1"}, {"x", "x", "2"}, {"y", "z", "3"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
				tablewriter.WithConfig(tablewriter.Config{
					Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tt.mode}},
				}),
			)
			for _, row := range tt.rows {
				table.Append(row)
			}
			table.Render()

			rects, lines := parseSVGBoxes(t, buf.String())
			if len(rects) == 0 || len(lines) == 0 {
				t.Fatalf("parsed %d rects and %d lines from:\n%s", len(rects), len(lines), buf.String())
			}
			for _, l := range lines {
				for _, r := range rects {
					lx1, lx2 := math.Min(l.x1, l.x2), math.Max(l.x1, l.x2)
					ly1, ly2 := math.Min(l.y1, l.y2), math.Max(l.y1, l.y2)
					crossesX := lx2 > r.x1+eps && lx1 < r.x2-eps
					crossesY := ly2 > r.y1+eps && ly1 < r.y2-eps
					horizontal := math.Abs(l.y1-l.y2) < eps
					vertical := math.Abs(l.x1-l.x2) < eps
					if (horizontal && l.y1 > r.y1+eps && l.y1 < r.y2-eps && crossesX) ||
						(vertical && l.x1 > r.x1+eps && l.x1 < r.x2-eps && crossesY) {
						t.Errorf("line (%g,%g)-(%g,%g) crosses cell rect (%g,%g)-(%g,%g)",
							l.x1, l.y1, l.x2, l.y2, r.x1, r.y1, r.x2, r.y2)
					}
				}
			}
		})
	}
}

// TestSVGMixedWidthColumnWidth verifies that a cell mixing ASCII and fullwidth
// runes is sized by the sum of their display widths rather than the rune count.
// "aあ" is one ASCII cell plus one fullwidth (two-cell) rune, a display width of
// three, the same as three ASCII characters. Sizing by rune count would treat
// "aあ" as two runes and make the column too narrow.
func TestSVGMixedWidthColumnWidth(t *testing.T) {
	mixed := svgRootWidth(t, "aあ")  // display width 1 + 2 = 3
	ascii := svgRootWidth(t, "abc") // display width 3

	if mixed != ascii {
		t.Errorf("mixed cell sized by rune count, not display width: width(aあ)=%v, width(abc)=%v; want equal", mixed, ascii)
	}
}

// TestSVGMultiLineContent tests SVG rendering with multi-line content.
// Parameter t is the testing context.
// No return value; logs debug info on failure.
func TestSVGMultiLineContent(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG(svgCfg)))
	table.Header([]string{"Description", "Status"})
	table.Append([]string{"Line 1\nLine 2", "OK"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="117"height="58"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="72"height="18"fill="#DDD"/><text x="37"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">DESCRIPTION</text><rect x="74"y="1"width="42"height="18"fill="#DDD"/><text x="95"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">STATUS</text><rect x="1"y="20"width="72"height="18"fill="#FFF"/><text x="4"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">Line 1</text><rect x="74"y="20"width="42"height="18"fill="#FFF"/><text x="77"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">OK</text><rect x="1"y="39"width="72"height="18"fill="#FFF"/><text x="4"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">Line 2</text><rect x="74"y="39"width="42"height="18"fill="#FFF"/><text x="77"y="48"fill="#000"text-anchor="start"dominant-baseline="middle"></text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="116.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="116.5"y2="19.5"/><line x1="0.5"y1="38.5"x2="116.5"y2="38.5"/><line x1="0.5"y1="57.5"x2="116.5"y2="57.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="57.5"/><line x1="73.5"y1="0.5"x2="73.5"y2="57.5"/><line x1="116.5"y1="0.5"x2="116.5"y2="57.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGMultiLineContent", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// TestSVGPaddingAndFont tests SVG rendering with custom padding and font.
// Parameter t is the testing context.
// No return value; logs debug info on failure.
func TestSVGPaddingAndFont(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	svgCfg.Padding = 10
	svgCfg.FontSize = 16
	svgCfg.FontFamily = "Verdana"
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG(svgCfg)))
	table.Header([]string{"Test"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="60.4"height="41.2"font-family="Verdana"font-size="16"><style>text { stroke: none; }</style><rect x="1"y="1"width="58.4"height="39.2"fill="#DDD"/><text x="30.2"y="20.6"fill="#000"text-anchor="middle"dominant-baseline="middle">TEST</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="59.9"y2="0.5"/><line x1="0.5"y1="40.7"x2="59.9"y2="40.7"/><line x1="0.5"y1="0.5"x2="0.5"y2="40.7"/><line x1="59.9"y1="0.5"x2="59.9"y2="40.7"/></g></svg>`
	if !visualCheckSVG(t, "SVGPaddingAndFont", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

func TestSVGTerminalEscapes(t *testing.T) {
	render := func(cells []string) string {
		t.Helper()
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG()))
		if err := table.Append(cells); err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	got := render([]string{
		"\x1b[31mred & blue\x1b[0m",
		"\x1b]8;;https://example.org\a<link>\x1b]8;;\a",
		"\x1b]8;;https://example.org\x1b\\web\x1b]8;;\x1b\\",
	})
	var svg struct {
		Text []string `xml:"text"`
	}
	if err := xml.Unmarshal([]byte(got), &svg); err != nil {
		t.Fatal(err)
	}
	plain := []string{"red & blue", "<link>", "web"}
	if !slices.Equal(svg.Text, plain) {
		t.Fatalf("got text %q, want %q", svg.Text, plain)
	}
	if got != render(plain) {
		t.Error("terminal escapes changed the rendered SVG")
	}
}

// TestSVGVerticalMerge tests SVG rendering with vertical merging.
// Parameter t is the testing context.
// No return value; logs debug info on failure.
func TestSVGVerticalMerge(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(svgCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
		}),
	)
	table.Header([]string{"Cat", "Item"})
	table.Append([]string{"Fruit", "Apple"})
	table.Append([]string{"Fruit", "Banana"})
	table.Render()
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="81"height="58"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="36"height="18"fill="#DDD"/><text x="19"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">CAT</text><rect x="38"y="1"width="42"height="18"fill="#DDD"/><text x="59"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">ITEM</text><rect x="1"y="20"width="36"height="37"fill="#FFF"/><text x="4"y="38.5"fill="#000"text-anchor="start"dominant-baseline="middle">Fruit</text><rect x="38"y="20"width="42"height="18"fill="#FFF"/><text x="41"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">Apple</text><rect x="38"y="39"width="42"height="18"fill="#EEE"/><text x="41"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">Banana</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="80.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="80.5"y2="19.5"/><line x1="37.5"y1="38.5"x2="80.5"y2="38.5"/><line x1="0.5"y1="57.5"x2="80.5"y2="57.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="57.5"/><line x1="37.5"y1="0.5"x2="37.5"y2="57.5"/><line x1="80.5"y1="0.5"x2="80.5"y2="57.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGVerticalMerge", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// TestSVGWideRuneColumnWidth verifies that the SVG renderer sizes columns by
// the display width of the content, so that wide (CJK) runes which occupy two
// terminal cells are not packed into half the space they need. A cell of four
// fullwidth runes has the same display width as eight ASCII characters and so
// must produce an equally wide column. Sizing by rune count would make the CJK
// column too narrow and the text would overflow its cell.
func TestSVGWideRuneColumnWidth(t *testing.T) {
	wide := svgRootWidth(t, "ああああ")      // 4 fullwidth runes, display width 8
	ascii := svgRootWidth(t, "abcdefgh") // 8 ASCII runes, display width 8

	if wide != ascii {
		t.Errorf("CJK column sized by rune count, not display width: width(ああああ)=%v, width(abcdefgh)=%v; want equal", wide, ascii)
	}
}

// TestSVGWideRuneColumnWidthScales verifies the display-width sizing holds at
// several lengths, so a run of n fullwidth runes matches 2n ASCII characters
// and not only at one particular length.
func TestSVGWideRuneColumnWidthScales(t *testing.T) {
	cases := []struct {
		wide  string
		ascii string
	}{
		{"中", "ab"},
		{"中文", "abcd"},
		{"中文字", "abcdef"},
	}
	for _, c := range cases {
		wide := svgRootWidth(t, c.wide)
		ascii := svgRootWidth(t, c.ascii)
		if wide != ascii {
			t.Errorf("width(%q)=%v, width(%q)=%v; want equal", c.wide, wide, c.ascii, ascii)
		}
	}
}

// TestSVGWithFooterAndAlignment tests SVG with footer and alignments.
// Parameter t is the testing context.
// No return value; skips test as experimental.
func TestSVGWithFooterAndAlignment(t *testing.T) {
	var buf bytes.Buffer
	svgCfg := defaultSVGConfigForTests(false)
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(svgCfg)),
		tablewriter.WithHeaderConfig(tw.CellConfig{
			Formatting: tw.CellFormatting{AutoFormat: tw.On},
			Alignment:  tw.CellAlignment{Global: tw.AlignCenter},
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
	expected := `<svg xmlns="http://www.w3.org/2000/svg"width="118"height="77"font-family="Arial"font-size="10"><style>text { stroke: none; }</style><rect x="1"y="1"width="42"height="18"fill="#DDD"/><text x="22"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">ITEM</text><rect x="44"y="1"width="36"height="18"fill="#DDD"/><text x="62"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">QTY</text><rect x="81"y="1"width="36"height="18"fill="#DDD"/><text x="99"y="10"fill="#000"text-anchor="middle"dominant-baseline="middle">PRICE</text><rect x="1"y="20"width="42"height="18"fill="#FFF"/><text x="4"y="29"fill="#000"text-anchor="start"dominant-baseline="middle">Apple</text><rect x="44"y="20"width="36"height="18"fill="#FFF"/><text x="77"y="29"fill="#000"text-anchor="end"dominant-baseline="middle">5</text><rect x="81"y="20"width="36"height="18"fill="#FFF"/><text x="99"y="29"fill="#000"text-anchor="middle"dominant-baseline="middle">1.20</text><rect x="1"y="39"width="42"height="18"fill="#EEE"/><text x="4"y="48"fill="#000"text-anchor="start"dominant-baseline="middle">Banana</text><rect x="44"y="39"width="36"height="18"fill="#EEE"/><text x="77"y="48"fill="#000"text-anchor="end"dominant-baseline="middle">12</text><rect x="81"y="39"width="36"height="18"fill="#EEE"/><text x="99"y="48"fill="#000"text-anchor="middle"dominant-baseline="middle">0.35</text><rect x="1"y="58"width="42"height="18"fill="#DDD"/><text x="40" y="67"fill="#000"text-anchor="end"dominant-baseline="middle"></text><rect x="44"y="58"width="36"height="18"fill="#DDD"/><text x="77"y="67"fill="#000"text-anchor="end"dominant-baseline="middle">Total</text><rect x="81"y="58"width="36"height="18"fill="#DDD"/><text x="114"y="67"fill="#000"text-anchor="end"dominant-baseline="middle">7.20</text><g class="table-borders"stroke="black"stroke-width="1"stroke-linecap="square"><line x1="0.5"y1="0.5"x2="117.5"y2="0.5"/><line x1="0.5"y1="19.5"x2="117.5"y2="19.5"/><line x1="0.5"y1="38.5"x2="117.5"y2="38.5"/><line x1="0.5"y1="57.5"x2="117.5"y2="57.5"/><line x1="0.5"y1="76.5"x2="117.5"y2="76.5"/><line x1="0.5"y1="0.5"x2="0.5"y2="76.5"/><line x1="43.5"y1="0.5"x2="43.5"y2="76.5"/><line x1="80.5"y1="0.5"x2="80.5"y2="76.5"/><line x1="117.5"y1="0.5"x2="117.5"y2="76.5"/></g></svg>`
	if !visualCheckSVG(t, "SVGWithFooterAndAlignment", buf.String(), expected) {
		t.Log("--- Debug Log for SVGWithFooterAndAlignment ---")
		t.Log(table.Debug())
	}
}

// TestSVGCellsAfterHorizontalMerge verifies that the cells after a merged cell keep
// their own text and that their columns are as wide as it needs.
func TestSVGCellsAfterHorizontalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
		tablewriter.WithRowMergeMode(tw.MergeHorizontal),
		tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
	)
	if err := table.Append([]string{"Sum", "Sum", "a long description", ""}); err != nil {
		t.Fatal(err)
	}
	table.Footer([]string{"", "Total", "5", ""})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	expected := `<svg xmlns="http://www.w3.org/2000/svg" width="181.00" height="39.00" font-family="Arial" font-size="10.00">
<style>text { stroke: none; }</style>
  <rect x="1.00" y="1.00" width="43.00" height="18.00" fill="#FFF"/>
  <text x="4.00" y="10.00" fill="#000" text-anchor="start" dominant-baseline="middle">Sum</text>
  <rect x="45.00" y="1.00" width="114.00" height="18.00" fill="#FFF"/>
  <text x="48.00" y="10.00" fill="#000" text-anchor="start" dominant-baseline="middle">a long description</text>
  <rect x="160.00" y="1.00" width="20.00" height="18.00" fill="#FFF"/>
  <text x="163.00" y="10.00" fill="#000" text-anchor="start" dominant-baseline="middle"></text>
  <rect x="1.00" y="20.00" width="43.00" height="18.00" fill="#DDD"/>
  <text x="41.00" y="29.00" fill="#000" text-anchor="end" dominant-baseline="middle">Total</text>
  <rect x="45.00" y="20.00" width="114.00" height="18.00" fill="#DDD"/>
  <text x="156.00" y="29.00" fill="#000" text-anchor="end" dominant-baseline="middle">5</text>
  <rect x="160.00" y="20.00" width="20.00" height="18.00" fill="#DDD"/>
  <text x="177.00" y="29.00" fill="#000" text-anchor="end" dominant-baseline="middle"></text>
  <g class="table-borders" stroke="black" stroke-width="1.00" stroke-linecap="square">
    <line x1="0.50" y1="0.50" x2="180.50" y2="0.50" />
    <line x1="0.50" y1="19.50" x2="180.50" y2="19.50" />
    <line x1="0.50" y1="38.50" x2="180.50" y2="38.50" />
    <line x1="0.50" y1="0.50" x2="0.50" y2="38.50" />
    <line x1="44.50" y1="0.50" x2="44.50" y2="38.50" />
    <line x1="159.50" y1="0.50" x2="159.50" y2="38.50" />
    <line x1="180.50" y1="0.50" x2="180.50" y2="38.50" />
  </g>
</svg>`
	if !visualCheckSVG(t, t.Name(), buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// TestSVGCellsAfterVerticalMerge verifies that the cells after a vertically merged cell
// with several lines stay in their own columns on every line.
func TestSVGCellsAfterVerticalMerge(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewSVG(defaultSVGConfigForTests(false))),
		tablewriter.WithRowMergeMode(tw.MergeVertical),
	)
	for _, row := range [][]string{
		{"Red\nfruit", "Apple\nsweet", "1"},
		{"Red\nfruit", "Cherry\nsour", "2"},
	} {
		if err := table.Append(row); err != nil {
			t.Fatal(err)
		}
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	// The texts of each column from top to bottom, by the x position they start at.
	columns := map[string][]string{}
	for _, m := range regexp.MustCompile(`<text x="([0-9.]+)"[^>]*>([^<]*)</text>`).FindAllStringSubmatch(buf.String(), -1) {
		columns[m[1]] = append(columns[m[1]], m[2])
	}
	for x, expected := range map[string][]string{
		"41.00": {"Apple", "sweet", "Cherry", "sour"},
		"84.00": {"1", "", "2", ""},
	} {
		if !slices.Equal(columns[x], expected) {
			t.Errorf("column at x=%s: got %q, want %q", x, columns[x], expected)
		}
	}
	if t.Failed() {
		t.Error(table.Debug())
	}
}

// A caption must be drawn inside the <svg> element: text before or after it
// leaves a document that XML parsers and browsers reject.
func TestSVGCaption(t *testing.T) {
	for _, tc := range []struct {
		name    string
		caption tw.Caption
		rows    bool
	}{
		{"bottom", tw.Caption{Text: "Requests <50ms & up"}, true},
		{"top, two lines", tw.Caption{Text: "Q1\nQ2", Spot: tw.SpotTopLeft}, true},
		{"empty table", tw.Caption{Text: "nothing yet"}, false},
		{"no caption", tw.Caption{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG()))
			table.Caption(tc.caption)
			if tc.rows {
				table.Header("Name")
				table.Append("a")
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			got := strings.TrimSpace(buf.String())
			if !strings.HasPrefix(got, "<svg") || !strings.HasSuffix(got, "</svg>") {
				t.Fatalf("output outside the <svg> element:\n%s", got)
			}
			dec := xml.NewDecoder(strings.NewReader(got))
			var text strings.Builder
			for {
				tok, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("invalid XML: %v\n%s", err, got)
				}
				if data, ok := tok.(xml.CharData); ok {
					text.Write(data)
				}
			}
			for _, line := range strings.Split(tc.caption.Text, "\n") {
				if !strings.Contains(text.String(), line) {
					t.Errorf("caption %q is missing:\n%s", line, got)
				}
			}
		})
	}
}
