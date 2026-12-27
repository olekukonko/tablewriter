package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type columnName string

type total struct{ cents int }

func (v total) String() string { return "$" + string(rune('0'+v.cents/100)) }

// Header and Footer only unpacked []string and []any. Any other slice, such as
// the []int or []float64 a totals row is built from, became one cell holding
// "[10 20]", although Append reads the same value as one cell per element.
func TestHeaderFooterUnpackTypedSlices(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header([]columnName{"item", "qty"})
	table.Append([]any{"pen", 2})
	table.Append([]int{7, 8})
	table.Footer([]int{10, 20})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "typed slices", buf.String(), `
┌──────┬─────┐
│ ITEM │ QTY │
├──────┼─────┤
│ pen  │ 2   │
│ 7    │ 8   │
├──────┼─────┤
│   10 │  20 │
└──────┴─────┘
`)
}

func TestHeaderFooterUnpackArrays(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header([2]string{"item", "price"})
	table.Append([]any{"pen", 1.5})
	table.Footer([2]float64{1.5, 2})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "arrays", buf.String(), `
┌──────┬───────┐
│ ITEM │ PRICE │
├──────┼───────┤
│ pen  │ 1.5   │
├──────┼───────┤
│  1.5 │     2 │
└──────┴───────┘
`)
}

func TestHeaderFooterUnpackTypedSlicesStreaming(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	if err := table.Start(); err != nil {
		t.Fatal(err)
	}
	table.Header([]columnName{"item", "qty"})
	table.Append([]any{"pen", 2})
	table.Footer([]int{10, 20})
	if err := table.Close(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "streaming", buf.String(), `
┌────────┬────────┐
│  ITEM  │  QTY   │
├────────┼────────┤
│ pen    │ 2      │
├────────┼────────┤
│     10 │     20 │
└────────┴────────┘
`)
}

// Text and values that format themselves are one cell, as before.
func TestHeaderFooterKeepSingleValues(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header([]byte("name"))
	table.Append("pen")
	table.Footer(total{cents: 300})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "single values", buf.String(), `
┌──────┐
│ NAME │
├──────┤
│ pen  │
├──────┤
│   $3 │
└──────┘
`)
}
