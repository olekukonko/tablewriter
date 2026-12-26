package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// CellMerging.Mode must work however the section config reaches the table, not
// only through WithConfig, which copies it to the deprecated field.
func TestMergingModeSetOnSectionConfig(t *testing.T) {
	section := tw.CellConfig{
		Merging: tw.CellMerging{Mode: tw.MergeBoth},
		Padding: tw.CellPadding{Global: tw.Padding{Left: tw.Space, Right: tw.Space}},
	}

	sectionOptions := []tablewriter.Option{
		tablewriter.WithHeaderConfig(section),
		tablewriter.WithRowConfig(section),
		tablewriter.WithFooterConfig(section),
	}
	configure := func(table *tablewriter.Table) {
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Header = section
			cfg.Row = section
			cfg.Footer = section
		})
	}
	fill := func(t *testing.T, table *tablewriter.Table) {
		t.Helper()
		table.Header("Name", "Score", "Score")
		for _, row := range [][]string{{"Ann", "9", "9"}, {"Ann", "7", "8"}} {
			if err := table.Append(row); err != nil {
				t.Fatal(err)
			}
		}
		table.Footer("Total", "31", "31")
	}

	const batch = `
┌───────┬───────────────┐
│ NAME  │     SCORE     │
├───────┼───────────────┤
│ Ann   │ 9             │
│       │ 7     │ 8     │
├───────┼───────┴───────┤
│ Total │            31 │
└───────┴───────────────┘
`

	t.Run("section options", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, sectionOptions...)
		fill(t, table)
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		visualCheck(t, t.Name(), buf.String(), batch)
	})

	t.Run("configure", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		configure(table)
		fill(t, table)
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		visualCheck(t, t.Name(), buf.String(), batch)
	})

	// Streaming has no vertical merges, so "Ann" repeats.
	t.Run("streaming", func(t *testing.T) {
		var buf bytes.Buffer
		options := append([]tablewriter.Option{
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
			tablewriter.WithColumnWidths(tw.Mapper[int, int]{0: 7, 1: 7, 2: 7}),
		}, sectionOptions...)
		table := tablewriter.NewTable(&buf, options...)
		if err := table.Start(); err != nil {
			t.Fatal(err)
		}
		fill(t, table)
		if err := table.Close(); err != nil {
			t.Fatal(err)
		}
		visualCheck(t, t.Name(), buf.String(), `
┌───────┬───────────────┐
│ NAME  │     SCORE     │
├───────┼───────────────┤
│ Ann   │ 9             │
│ Ann   │ 7     │ 8     │
├───────┼───────┴───────┤
│ Total │            31 │
└───────┴───────────────┘
`)
	})
}
