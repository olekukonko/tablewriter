package command

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
)

func renderSharedTable(t *testing.T, input string, inputCfg InputConfig, rendererCfg RendererConfig) string {
	t.Helper()
	result, err := ParseInput(input, inputCfg)
	if err != nil {
		t.Fatalf("ParseInput() error: %v", err)
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithDebug(false),
		tablewriter.WithHeaderConfig(HeaderCellConfig("none", "normal")),
		tablewriter.WithRowConfig(RowCellConfig("none", "normal")),
		tablewriter.WithRenderer(NewRenderer(rendererCfg)),
	)
	if result.Data.HasHeader && len(result.Data.Header) > 0 {
		table.Header(result.Data.Header)
	}
	if err := table.Bulk(result.Data.Rows); err != nil {
		t.Fatalf("Bulk() error: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	return buf.String()
}

func TestSharedPipelineCSV(t *testing.T) {
	output := renderSharedTable(t,
		"Name,Age\nAlice,30\nBob,24\n",
		InputConfig{Format: "auto", HasHeader: true, InferColumns: true},
		RendererConfig{Type: "blueprint", SymbolStyle: "ascii", Border: true},
	)
	want := "+-------+-----+\n" +
		"| NAME  | AGE |\n" +
		"+-------+-----+\n" +
		"| Alice | 30  |\n" +
		"| Bob   | 24  |\n" +
		"+-------+-----+\n"
	if output != want {
		t.Fatalf("output=\n%s\nwant=\n%s", output, want)
	}
}

func TestSharedPipelineJSONMarkdown(t *testing.T) {
	output := renderSharedTable(t,
		`[{"Name":"Alice","Age":30}]`,
		InputConfig{Format: "auto"},
		RendererConfig{Type: "markdown", SymbolStyle: "light", Border: true},
	)
	for _, want := range []string{
		"| NAME  | AGE |",
		"|:------|:----|",
		"| Alice | 30  |",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output=%q, want substring %q", output, want)
		}
	}
}

func TestSharedPipelineNormalizesRaggedCSV(t *testing.T) {
	output := renderSharedTable(t,
		"Name,Age,City\nAlice,30\nBob,24,Paris\n",
		InputConfig{Format: "auto", HasHeader: true, InferColumns: true},
		RendererConfig{Type: "blueprint", SymbolStyle: "ascii", Border: true},
	)
	for _, want := range []string{
		"| Alice | 30  |       |",
		"| Bob   | 24  | Paris |",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output=%q, want substring %q", output, want)
		}
	}
}

func TestSharedPipelineSymbolStyles(t *testing.T) {
	tests := []struct {
		name       string
		symbol     string
		wantTop    string
		wantHeader string
	}{
		{
			name:       "ascii",
			symbol:     "ascii",
			wantTop:    "+-------+-----+",
			wantHeader: "| NAME  | AGE |",
		},
		{
			name:       "heavy",
			symbol:     "heavy",
			wantTop:    "┏━━━━━━━┳━━━━━┓",
			wantHeader: "┃ NAME  ┃ AGE ┃",
		},
		{
			name:       "rounded",
			symbol:     "rounded",
			wantTop:    "╭───────┬─────╮",
			wantHeader: "│ NAME  │ AGE │",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			output := renderSharedTable(t,
				"Name,Age\nAlice,30\n",
				InputConfig{Format: "csv", HasHeader: true, InferColumns: true},
				RendererConfig{Type: "blueprint", SymbolStyle: tc.symbol, Border: true},
			)
			for _, want := range []string{tc.wantTop, tc.wantHeader} {
				if !strings.Contains(output, want) {
					t.Fatalf("output=%q, want substring %q", output, want)
				}
			}
		})
	}
}

func TestSharedPipelineInputErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		cfg     InputConfig
		wantErr string
	}{
		{
			name:    "invalid JSON",
			input:   `{`,
			cfg:     InputConfig{Format: "auto"},
			wantErr: "unexpected end of JSON input",
		},
		{
			name:    "ragged CSV without inference",
			input:   "Name,Age\nAlice\n",
			cfg:     InputConfig{Format: "csv", HasHeader: true},
			wantErr: "wrong number of fields",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseInput(tc.input, tc.cfg); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ParseInput() error=%v, want %q", err, tc.wantErr)
			}
		})
	}
}
