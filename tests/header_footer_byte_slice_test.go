package tests

import (
	"bytes"
	"database/sql"
	"testing"

	"github.com/olekukonko/tablewriter"
)

// A named byte slice type holds text, like []byte itself: convertToString
// prints sql.RawBytes and friends as text when they are appended as a cell.
// Header and Footer unpacked a single such argument into one cell per byte,
// so a footer of sql.RawBytes("total") showed the byte values 116 111 116
// 97 108 instead of the word.
func TestHeaderFooterNamedByteSliceStaysText(t *testing.T) {
	type label []byte

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header(label("name"))
	table.Append([]any{label("pen")})
	table.Footer(sql.RawBytes("total"))
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "named byte slice header and footer", buf.String(), `
┌───────┐
│ NAME  │
├───────┤
│ pen   │
├───────┤
│ total │
└───────┘
`)
}
