package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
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
