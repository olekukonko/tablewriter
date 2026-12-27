package tests

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
)

// A caller-supplied csv.Reader does not skip a UTF-8 byte order mark, so it
// used to end up in the first cell and widen the first column.
func TestNewCSVReaderIgnoresBOM(t *testing.T) {
	const bom = "\ufeff"

	t.Run("header", func(t *testing.T) {
		var buf bytes.Buffer
		reader := csv.NewReader(strings.NewReader(bom + "id,name\n1,alice\n"))
		table, err := tablewriter.NewCSVReader(&buf, reader, true)
		if err != nil {
			t.Fatal(err)
		}
		table.Render()

		if strings.Contains(buf.String(), bom) {
			t.Errorf("output still contains the byte order mark:\n%q", buf.String())
		}
		expected := `
	┌────┬───────┐
	│ ID │ NAME  │
	├────┼───────┤
	│ 1  │ alice │
	└────┴───────┘
`
		visualCheck(t, "CSVReaderBOMHeader", buf.String(), expected)
	})

	t.Run("no header", func(t *testing.T) {
		var buf bytes.Buffer
		reader := csv.NewReader(strings.NewReader(bom + "1;alice\n2;bob\n"))
		reader.Comma = ';'
		table, err := tablewriter.NewCSVReader(&buf, reader, false)
		if err != nil {
			t.Fatal(err)
		}
		table.Render()

		if strings.Contains(buf.String(), bom) {
			t.Errorf("output still contains the byte order mark:\n%q", buf.String())
		}
	})

	// U+FEFF further into the input is data (a zero width no-break space).
	t.Run("after skipped lines", func(t *testing.T) {
		var buf bytes.Buffer
		reader := csv.NewReader(strings.NewReader("# comment\n\n" + bom + "a\n"))
		reader.Comment = '#'
		table, err := tablewriter.NewCSVReader(&buf, reader, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), bom+"a") {
			t.Errorf("U+FEFF after skipped lines was removed:\n%q", buf.String())
		}
	})

	t.Run("only at the start", func(t *testing.T) {
		var buf bytes.Buffer
		reader := csv.NewReader(strings.NewReader("skipped\n" + bom + "a\n"))
		if _, err := reader.Read(); err != nil {
			t.Fatal(err)
		}
		table, err := tablewriter.NewCSVReader(&buf, reader, false)
		if err != nil {
			t.Fatal(err)
		}
		table.Render()

		if !strings.Contains(buf.String(), bom+"a") {
			t.Errorf("U+FEFF after the first record was removed:\n%q", buf.String())
		}
	})
}
