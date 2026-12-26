package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type streamMaxWidthItem struct {
	ID   int
	Note string `tw:"max_width=10"`
}

// streamRows renders the rows in streaming mode, without a header, so that
// the column widths come from the first row.
func streamRows(t *testing.T, rows []any, opts ...tablewriter.Option) string {
	t.Helper()
	var buf bytes.Buffer
	opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	table := tablewriter.NewTable(&buf, opts...)
	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, row := range rows {
		if err := table.Append(row); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	if err := table.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return buf.String()
}

// A column maximum limits the width a streamed table gives the column, as it
// does when the table is rendered in one go.
func TestStreamHonoursColumnMaxWidth(t *testing.T) {
	rows := []any{
		[]string{"1", "a rather long note here"},
		[]string{"2", "short"},
	}
	const capped = `
┌────────┬──────────┐
│ 1      │ a rather │
│        │ long     │
│        │ note     │
│        │ here     │
│ 2      │ short    │
└────────┴──────────┘
`
	t.Run("per column", func(t *testing.T) {
		out := streamRows(t, rows, tablewriter.WithConfig(
			tablewriter.NewConfigBuilder().ForColumn(1).WithMaxWidth(10).Build().Build()))
		if !visualCheck(t, "per column", out, capped) {
			t.Error(out)
		}
	})

	t.Run("row maximum", func(t *testing.T) {
		out := streamRows(t, rows, tablewriter.WithRowMaxWidth(10))
		if !visualCheck(t, "row maximum", out, capped) {
			t.Error(out)
		}
	})

	t.Run("struct tag", func(t *testing.T) {
		out := streamRows(t, []any{
			streamMaxWidthItem{1, "a rather long note here"},
			streamMaxWidthItem{2, "short"},
		})
		if !visualCheck(t, "struct tag", out, capped) {
			t.Error(out)
		}
	})

	t.Run("maximum above the content changes nothing", func(t *testing.T) {
		with := streamRows(t, rows, tablewriter.WithRowMaxWidth(60))
		without := streamRows(t, rows)
		if with != without {
			t.Errorf("a maximum wider than the content changed the table:\n%s\nwant:\n%s", with, without)
		}
	})
}

// Batch mode is the reference: the same options give the same cells there.
func TestBatchColumnMaxWidthReference(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRowMaxWidth(10))
	if err := table.Append("1", "a rather long note here"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Append("2", "short"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
┌───┬──────────┐
│ 1 │ a rather │
│   │ long     │
│   │ note     │
│   │ here     │
│ 2 │ short    │
└───┴──────────┘
`
	if !visualCheck(t, "batch reference", buf.String(), expected) {
		t.Error(buf.String())
	}
}
