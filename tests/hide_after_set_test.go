package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

const (
	hideFull = `
┌───────┬───────┐
│ NAME  │ COUNT │
├───────┼───────┤
│ alice │ 1     │
├───────┼───────┤
│ total │     1 │
└───────┴───────┘
`
	hideNoHeader = `
┌───────┬───┐
│ alice │ 1 │
├───────┼───┤
│ total │ 1 │
└───────┴───┘
`
	hideNoFooter = `
┌───────┬───────┐
│ NAME  │ COUNT │
├───────┼───────┤
│ alice │ 1     │
└───────┴───────┘
`
	hideNeither = `
┌───────┬───┐
│ alice │ 1 │
└───────┴───┘
`
)

func hideTable(buf *bytes.Buffer, opts ...tablewriter.Option) *tablewriter.Table {
	table := tablewriter.NewTable(buf, opts...)
	table.Header("name", "count")
	table.Append("alice", "1")
	table.Footer("total", "1")
	return table
}

func renderHidden(t *testing.T, table *tablewriter.Table, buf *bytes.Buffer, name, want string) {
	t.Helper()
	buf.Reset()
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !visualCheck(t, name, buf.String(), want) {
		t.Error(buf.String())
	}
}

// Hiding the header or footer works whether it is asked for before or after
// the content is set.
func TestHideHeaderFooterAfterContent(t *testing.T) {
	t.Run("header hidden with Configure", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Configure(func(cfg *tablewriter.Config) { cfg.Behavior.Header.Hide = tw.On })
		renderHidden(t, table, &buf, "header", hideNoHeader)
	})

	t.Run("footer hidden with Configure", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Configure(func(cfg *tablewriter.Config) { cfg.Behavior.Footer.Hide = tw.On })
		renderHidden(t, table, &buf, "footer", hideNoFooter)
	})

	t.Run("both hidden with Options", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Options(
			tablewriter.WithHeaderControl(tw.Control{Hide: tw.On}),
			tablewriter.WithFooterControl(tw.Control{Hide: tw.On}))
		renderHidden(t, table, &buf, "both", hideNeither)
	})

	t.Run("shown again", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Behavior.Header.Hide = tw.On
			cfg.Behavior.Footer.Hide = tw.On
		})
		renderHidden(t, table, &buf, "hidden", hideNeither)
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Behavior.Header.Hide = tw.Off
			cfg.Behavior.Footer.Hide = tw.Off
		})
		renderHidden(t, table, &buf, "shown", hideFull)
	})

	t.Run("hidden before content, as before", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf,
			tablewriter.WithHeaderControl(tw.Control{Hide: tw.On}),
			tablewriter.WithFooterControl(tw.Control{Hide: tw.On}))
		renderHidden(t, table, &buf, "option first", hideNeither)
	})
}
