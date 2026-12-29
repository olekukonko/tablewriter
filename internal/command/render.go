package command

import (
	"fmt"

	"github.com/olekukonko/tablewriter"
)

// RenderTable writes the parsed input to table, in streaming mode when the
// table is configured for it and as a batch otherwise.
//
// A streaming table only draws a header it is given after Start, so the header
// is set there; one set before Start is kept for a batch render that never
// happens, and the table comes out without it.
func RenderTable(table *tablewriter.Table, data TableData) error {
	hasHeader := data.HasHeader && len(data.Header) > 0

	if !table.Config().Stream.Enable {
		if hasHeader {
			table.Header(data.Header)
		}
		if err := table.Bulk(data.Rows); err != nil {
			return fmt.Errorf("appending batch records: %w", err)
		}
		if err := table.Render(); err != nil {
			return fmt.Errorf("rendering batch table: %w", err)
		}
		return nil
	}

	if err := table.Start(); err != nil {
		return fmt.Errorf("starting streaming table: %w", err)
	}
	if hasHeader {
		table.Header(data.Header)
	}
	for i, record := range data.Rows {
		if err := table.Append(record); err != nil {
			table.Close()
			return fmt.Errorf("appending stream record %d: %w", i, err)
		}
	}
	if err := table.Close(); err != nil {
		return fmt.Errorf("closing streaming table: %w", err)
	}
	return nil
}
