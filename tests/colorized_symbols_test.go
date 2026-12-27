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

func styledTable(t *testing.T, r tw.Renderer, style tw.BorderStyle, streaming bool) string {
	t.Helper()
	var buf bytes.Buffer
	opts := []tablewriter.Option{
		tablewriter.WithRenderer(r),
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
	// Colours take no cells; compare the text that is left.
	return twwidth.Filter().ReplaceAllString(buf.String(), "")
}

// Colorized wrote corners and junctions as they came. A style whose corners or
// junctions are wider than its column symbol drew lines wider than the rows.
func TestColorizedLinesMatchRowsForEveryStyle(t *testing.T) {
	for style, name := range tw.Styles {
		for _, streaming := range []bool{false, true} {
			out := styledTable(t, renderer.NewColorized(), style, streaming)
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

// Blueprint already fits its lines to the rows; Colorized draws the same ones.
func TestColorizedLinesMatchBlueprint(t *testing.T) {
	for style, name := range tw.Styles {
		got := styledTable(t, renderer.NewColorized(), style, false)
		want := styledTable(t, renderer.NewBlueprint(), style, false)
		if got != want {
			t.Errorf("style %s\ncolorized:\n%s\nblueprint:\n%s", name, got, want)
		}
	}
}

func TestColorizedWideSymbols(t *testing.T) {
	visualCheck(t, "nature", styledTable(t, renderer.NewColorized(), tw.StyleNature, false), `
🌱~~~~~~❀~~~~~❀~~~~~~🌱
| NAME  | AGE | CITY  |
🍃~~~~~~❀~~~~~❀~~~~~~🍃
| Alice | 30  | Paris |
| Bob   | 4   | Rome  |
🍃~~~~~~❀~~~~~❀~~~~~~🍃
|     x |   y |     z |
🌻~~~~~~❀~~~~~❀~~~~~~🌻
`)
}
