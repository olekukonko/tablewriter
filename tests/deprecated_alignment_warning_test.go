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
		cfg.Row.Alignment = row.Alignment
	})
	table.Append("a", "b")
	table.Append("wider", "wider still")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	return buf.String(), table.Debug().String()
}

const (
	alignedRight = `
┌───────┬─────────────┐
│     a │           b │
│ wider │ wider still │
└───────┴─────────────┘
`
	alignedRightCenter = `
┌───────┬─────────────┐
│     a │      b      │
│ wider │ wider still │
└───────┴─────────────┘
`
)

// The table still honours the deprecated alignment fields and means to say so
// in the debug trace. Each warning sat inside the branch taken only when its
// field is not set, so neither was ever written.
func TestDeprecatedAlignmentFieldsAreReported(t *testing.T) {
	out, trace := debugTrace(t, tw.CellConfig{Formatting: tw.CellFormatting{Alignment: tw.AlignRight}})
	visualCheck(t, "deprecated Formatting.Alignment", out, alignedRight)
	if !strings.Contains(trace, "Using deprecated CellFormatting.Alignment (right)") {
		t.Errorf("no warning for the deprecated CellFormatting.Alignment in the debug trace")
	}

	out, trace = debugTrace(t, tw.CellConfig{ColumnAligns: []tw.Align{tw.AlignRight, tw.AlignCenter}})
	visualCheck(t, "deprecated ColumnAligns", out, alignedRightCenter)
	if !strings.Contains(trace, "Using deprecated CellConfig.ColumnAligns ([right center])") {
		t.Errorf("no warning for the deprecated CellConfig.ColumnAligns in the debug trace")
	}
}

// The current fields are used without a warning.
func TestCurrentAlignmentFieldsAreNotReported(t *testing.T) {
	out, trace := debugTrace(t, tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignRight}})
	visualCheck(t, "current Alignment.Global", out, alignedRight)
	if strings.Contains(trace, "Using deprecated") {
		t.Errorf("deprecation warning for Alignment.Global")
	}

	out, trace = debugTrace(t, tw.CellConfig{Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.AlignRight, tw.AlignCenter}}})
	visualCheck(t, "current Alignment.PerColumn", out, alignedRightCenter)
	if strings.Contains(trace, "Using deprecated") {
		t.Errorf("deprecation warning for Alignment.PerColumn")
	}
}
