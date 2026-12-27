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
