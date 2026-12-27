package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type autoHeaderPerson struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func autoHeaderTable(t *testing.T, rows any) string {
	t.Helper()
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithBehavior(tw.Behavior{Structs: tw.Struct{AutoHeader: tw.On}}))
	if err := table.Bulk(rows); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// Bulk read the headers from the first row only. A nil pointer there has no
// fields to read, so the whole table lost its header although every other row
// was a struct.
func TestAutoHeaderWithNilFirstRow(t *testing.T) {
	got := autoHeaderTable(t, []*autoHeaderPerson{nil, {Name: "Alice", Age: 30}})
	visualCheck(t, "nil first pointer", got, `
┌───────┬─────┐
│ NAME  │ AGE │
├───────┼─────┤
│       │     │
│ Alice │ 30  │
└───────┴─────┘
`)

	got = autoHeaderTable(t, []any{nil, (*autoHeaderPerson)(nil), autoHeaderPerson{Name: "Bob", Age: 24}})
	visualCheck(t, "nil first in []any", got, `
┌──────┬─────┐
│ NAME │ AGE │
├──────┼─────┤
│      │     │
│      │     │
│ Bob  │ 24  │
└──────┴─────┘
`)
}

// When every row is nil the headers come from the type the slice holds.
func TestAutoHeaderWithOnlyNilRows(t *testing.T) {
	got := autoHeaderTable(t, []*autoHeaderPerson{nil})
	visualCheck(t, "only nil rows", got, `
┌──────┬─────┐
│ NAME │ AGE │
├──────┼─────┤
│      │     │
└──────┴─────┘
`)
}

// Rows that are not structs still get no header.
func TestAutoHeaderIgnoresNonStructRows(t *testing.T) {
	got := autoHeaderTable(t, [][]string{{"a", "b"}})
	visualCheck(t, "string rows", got, `
┌───┬───┐
│ a │ b │
└───┴───┘
`)
	got = autoHeaderTable(t, []any{[]string{"a", "b"}, autoHeaderPerson{Name: "Bob", Age: 24}})
	visualCheck(t, "string row first", got, `
┌─────┬────┐
│ a   │ b  │
│ Bob │ 24 │
└─────┴────┘
`)
}
