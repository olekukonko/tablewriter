package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type cellOptionSection struct {
	name          string
	withCallbacks func(tw.CellCallbacks) tablewriter.Option
	withFilter    func(tw.CellFilter) tablewriter.Option
	withConfig    func(tw.CellConfig) tablewriter.Option
	section       func(*tablewriter.Config) *tw.CellConfig
}

var cellOptionSections = []cellOptionSection{
	{
		name:          "header",
		withCallbacks: tablewriter.WithHeaderCallbacks,
		withFilter:    tablewriter.WithHeaderFilter,
		withConfig:    tablewriter.WithHeaderConfig,
		section:       func(cfg *tablewriter.Config) *tw.CellConfig { return &cfg.Header },
	},
	{
		name:          "row",
		withCallbacks: tablewriter.WithRowCallbacks,
		withFilter:    tablewriter.WithRowFilter,
		withConfig:    tablewriter.WithRowConfig,
		section:       func(cfg *tablewriter.Config) *tw.CellConfig { return &cfg.Row },
	},
	{
		name:          "footer",
		withCallbacks: tablewriter.WithFooterCallbacks,
		withFilter:    tablewriter.WithFooterFilter,
		withConfig:    tablewriter.WithFooterConfig,
		section:       func(cfg *tablewriter.Config) *tw.CellConfig { return &cfg.Footer },
	},
}

func TestStandaloneCellOptionsOwnPerColumnFunctions(t *testing.T) {
	for _, tc := range cellOptionSections {
		t.Run(tc.name, func(t *testing.T) {
			checkCellOptionOwnership(t, tc, false)
		})
	}
}

func TestFullCellConfigOptionsOwnPerColumnFunctions(t *testing.T) {
	for _, tc := range cellOptionSections {
		t.Run(tc.name, func(t *testing.T) {
			checkCellOptionOwnership(t, tc, true)
		})
	}
}

func checkCellOptionOwnership(t *testing.T, tc cellOptionSection, fullConfig bool) {
	t.Helper()

	callbacks := tw.CellCallbacks{PerColumn: []func(){func() {
		t.Fatal("callback should not be invoked")
	}}}
	filter := tw.CellFilter{PerColumn: []func(string) string{func(value string) string {
		t.Fatal("filter should not be invoked")
		return value
	}}}

	options := []tablewriter.Option{tc.withCallbacks(callbacks), tc.withFilter(filter)}
	if fullConfig {
		options = []tablewriter.Option{tc.withConfig(tw.CellConfig{Callbacks: callbacks, Filter: filter})}
	}

	var firstOutput, secondOutput bytes.Buffer
	first := tablewriter.NewTable(&firstOutput, options...)
	second := tablewriter.NewTable(&secondOutput, options...)

	firstConfig, secondConfig := first.Config(), second.Config()
	for _, cfg := range []*tablewriter.Config{&firstConfig, &secondConfig} {
		cell := tc.section(cfg)
		if len(cell.Callbacks.PerColumn) != 1 || cell.Callbacks.PerColumn[0] == nil ||
			len(cell.Filter.PerColumn) != 1 || cell.Filter.PerColumn[0] == nil {
			t.Fatal("configured column functions were not retained")
		}
	}

	first.Configure(func(cfg *tablewriter.Config) {
		cell := tc.section(cfg)
		cell.Callbacks.PerColumn[0] = nil
		cell.Filter.PerColumn[0] = nil
	})

	firstConfig, secondConfig = first.Config(), second.Config()
	if tc.section(&firstConfig).Callbacks.PerColumn[0] != nil ||
		tc.section(&firstConfig).Filter.PerColumn[0] != nil {
		t.Fatal("first table configuration was not updated")
	}
	if firstOutput.Len() != 0 || secondOutput.Len() != 0 {
		t.Fatal("configuring a table should not write its output")
	}

	if callbacks.PerColumn[0] == nil {
		t.Error("caller callback configuration changed")
	}
	if filter.PerColumn[0] == nil {
		t.Error("caller filter configuration changed")
	}
	if tc.section(&secondConfig).Callbacks.PerColumn[0] == nil {
		t.Error("second table callback configuration changed")
	}
	if tc.section(&secondConfig).Filter.PerColumn[0] == nil {
		t.Error("second table filter configuration changed")
	}
}
