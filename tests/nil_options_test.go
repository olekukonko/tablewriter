package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
)

const nilOptionsExpected = `
┌───┬───┐
│ A │ B │
├───┼───┤
│ 1 │ 2 │
└───┴───┘
`

func renderNilOptionTable(t *testing.T, table *tablewriter.Table, buf *bytes.Buffer, want string) {
	t.Helper()
	table.Header("a", "b")
	if err := table.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !visualCheck(t, t.Name(), buf.String(), want) {
		t.Error(buf.String())
	}
}

// A nil renderer, logger or configure function is ignored, like a nil option
// or a nil counter, instead of panicking.
func TestNilRendererLoggerConfigure(t *testing.T) {
	t.Run("WithRenderer(nil) in NewTable", func(t *testing.T) {
		var buf bytes.Buffer
		renderNilOptionTable(t, tablewriter.NewTable(&buf, tablewriter.WithRenderer(nil)), &buf, nilOptionsExpected)
	})

	t.Run("WithRenderer(nil) keeps the renderer already set", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()))
		table.Options(tablewriter.WithRenderer(nil))
		renderNilOptionTable(t, table, &buf, `
| A | B |
|:--|:--|
| 1 | 2 |
`)
	})

	t.Run("WithRenderer with a typed nil in NewTable", func(t *testing.T) {
		var r *renderer.Blueprint
		var buf bytes.Buffer
		renderNilOptionTable(t, tablewriter.NewTable(&buf, tablewriter.WithRenderer(r)), &buf, nilOptionsExpected)
	})

	t.Run("WithRenderer with a typed nil keeps the renderer already set", func(t *testing.T) {
		var r *renderer.Blueprint
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()))
		table.Options(tablewriter.WithRenderer(r))
		renderNilOptionTable(t, table, &buf, `
| A | B |
|:--|:--|
| 1 | 2 |
`)
	})

	t.Run("WithLogger(nil) in NewTable", func(t *testing.T) {
		var buf bytes.Buffer
		renderNilOptionTable(t, tablewriter.NewTable(&buf, tablewriter.WithLogger(nil)), &buf, nilOptionsExpected)
	})

	t.Run("WithLogger(nil) keeps the logger already set", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		before := table.Logger()
		table.Options(tablewriter.WithLogger(nil))
		if table.Logger() != before || before == nil {
			t.Errorf("logger changed from %p to %p", before, table.Logger())
		}
		renderNilOptionTable(t, table, &buf, nilOptionsExpected)
	})

	t.Run("Configure(nil)", func(t *testing.T) {
		var buf bytes.Buffer
		renderNilOptionTable(t, tablewriter.NewTable(&buf).Configure(nil), &buf, nilOptionsExpected)
	})
}
