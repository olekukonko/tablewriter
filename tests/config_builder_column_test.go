package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// ForColumn took any index. WithAlignment then indexed the per-column slices
// with it, so a negative column, such as the -1 of a failed lookup, panicked,
// and WithMaxWidth stored a width for a column that does not exist.
func TestConfigBuilderForColumnIgnoresNegativeColumn(t *testing.T) {
	var cfg tablewriter.Config
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("ForColumn(-1) panicked: %v", r)
			}
		}()
		cfg = tablewriter.NewConfigBuilder().
			ForColumn(-1).WithAlignment(tw.AlignRight).WithMaxWidth(5).Build().
			Build()
	}()

	for name, section := range map[string]tw.CellConfig{"header": cfg.Header, "row": cfg.Row, "footer": cfg.Footer} {
		if len(section.Alignment.PerColumn) != 0 {
			t.Errorf("%s: per-column alignment = %q, want none", name, section.Alignment.PerColumn)
		}
		if section.ColMaxWidths.PerColumn.Len() != 0 {
			t.Errorf("%s: per-column max widths = %v, want none", name, section.ColMaxWidths.PerColumn)
		}
	}
}

// A column that exists is configured as before.
func TestConfigBuilderForColumn(t *testing.T) {
	cfg := tablewriter.NewConfigBuilder().
		ForColumn(1).WithAlignment(tw.AlignRight).WithMaxWidth(7).Build().
		Build()

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(cfg))
	table.Header("Name", "Note")
	table.Append("Alice", "one two three")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "column 1", buf.String(), `
┌───────┬───────┐
│ NAME  │  NOTE │
├───────┼───────┤
│ Alice │   one │
│       │   two │
│       │ three │
└───────┴───────┘
`)
}
