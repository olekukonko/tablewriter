package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

func debugTrace(t *testing.T, row tw.CellConfig) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Row.Formatting.Alignment = row.Formatting.Alignment
		cfg.Row.ColumnAligns = row.ColumnAligns
		cfg.Row.Alignment.PerColumn = row.Alignment.PerColumn
	})
	table.Append("a", "b")
	table.Append("wider", "wider")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	return buf.String(), table.Debug().String()
}

// The table still honours the deprecated alignment fields and means to say so
// in the debug trace. Each warning sat inside the branch taken only when its
// field is not set, so neither was ever written.
func TestDeprecatedAlignmentFieldsAreReported(t *testing.T) {
	out, trace := debugTrace(t, tw.CellConfig{Formatting: tw.CellFormatting{Alignment: tw.AlignRight}})
	if !strings.Contains(out, "│     a │     b │") {
		t.Fatalf("deprecated Formatting.Alignment was not applied:\n%s", out)
	}
	if !strings.Contains(trace, "Using deprecated CellFormatting.Alignment (right)") {
		t.Errorf("no warning for the deprecated CellFormatting.Alignment in the debug trace")
	}

	out, trace = debugTrace(t, tw.CellConfig{ColumnAligns: []tw.Align{tw.AlignRight, tw.AlignCenter}})
	if !strings.Contains(out, "│     a │   b   │") {
		t.Fatalf("deprecated ColumnAligns was not applied:\n%s", out)
	}
	if !strings.Contains(trace, "Using deprecated CellConfig.ColumnAligns ([right center])") {
		t.Errorf("no warning for the deprecated CellConfig.ColumnAligns in the debug trace")
	}
}

// The current fields are used without a warning.
func TestCurrentAlignmentFieldsAreNotReported(t *testing.T) {
	out, trace := debugTrace(t, tw.CellConfig{Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignRight, tw.AlignCenter}}})
	if !strings.Contains(out, "│     a │   b   │") {
		t.Fatalf("Alignment.PerColumn was not applied:\n%s", out)
	}
	if strings.Contains(trace, "Using deprecated") {
		t.Errorf("deprecation warning without a deprecated field in use")
	}
}
