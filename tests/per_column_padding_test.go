package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// TestPerColumnTopBottomPadding verifies that Top and Bottom of a per-column padding are
// used for that column, and that the other columns keep the global one.
func TestPerColumnTopBottomPadding(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Padding: tw.CellPadding{
			Global:    tw.Padding{Left: "[", Right: "]", Top: "-", Bottom: "-"},
			PerColumn: []tw.Padding{{Left: ">>", Right: "<<", Top: "=", Bottom: "="}},
		}},
		Row: tw.CellConfig{Padding: tw.CellPadding{
			Global:    tw.PaddingDefault,
			PerColumn: []tw.Padding{{}, {Left: " ", Right: " ", Top: "^", Bottom: "_"}},
		}},
		Footer: tw.CellConfig{Padding: tw.CellPadding{
			Global:    tw.PaddingDefault,
			PerColumn: []tw.Padding{{Left: " ", Right: " ", Top: "~"}},
		}},
	}))
	table.Header("Name", "Status")
	table.Append("Node1", "Ready")
	table.Append("Node2", "Down")
	table.Footer("End", "Active")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	expected := `
┌────────┬────────┐
│>>====<<│[------]│
│>>NAME<<│[STATUS]│
│>>====<<│[------]│
├────────┼────────┤
│        │ ^^^^^^ │
│ Node1  │ Ready  │
│        │ ______ │
│        │ ^^^^^^ │
│ Node2  │ Down   │
│        │ ______ │
│ ~~~~~~ │        │
│    End │ Active │
└────────┴────────┘
`
	if !visualCheck(t, "PerColumnTopBottomPadding", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestStreamPerColumnTopBottomPaddingMatchesBatch(t *testing.T) {
	render := func(streaming bool) string {
		padding := tw.CellPadding{
			Global:    tw.Padding{Left: " ", Right: " ", Bottom: "."},
			PerColumn: []tw.Padding{{}, {Left: " ", Right: " ", Top: "^", Bottom: "_"}},
		}
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithConfig(tablewriter.Config{
				Row:    tw.CellConfig{Padding: padding},
				Footer: tw.CellConfig{Padding: padding},
				Widths: tw.CellWidth{PerColumn: tw.NewMapper[int, int]().Set(0, 9).Set(1, 9)},
			}),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: streaming}),
		)
		finish := table.Render
		if streaming {
			if err := table.Start(); err != nil {
				t.Fatal(err)
			}
			finish = table.Close
		}
		table.Header("Name", "Status")
		for _, row := range [][]string{{"Node1", "Ready"}, {"Node2", "Down"}} {
			if err := table.Append(row); err != nil {
				t.Fatal(err)
			}
		}
		table.Footer("End", "Active")
		if err := finish(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	batch := render(false)
	expected := `
┌─────────┬─────────┐
│  NAME   │ STATUS  │
├─────────┼─────────┤
│         │ ^^^^^^^ │
│ Node1   │ Ready   │
│ ....... │ _______ │
│         │ ^^^^^^^ │
│ Node2   │ Down    │
│ ....... │ _______ │
│         │ ^^^^^^^ │
│     End │  Active │
│.........│_________│
└─────────┴─────────┘
`
	visualCheck(t, "PerColumnTopBottomPaddingBatch", batch, expected)
	if stream := render(true); stream != batch {
		t.Errorf("streaming does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s", batch, stream)
	}
}
