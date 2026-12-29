package command

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

func renderParsed(t *testing.T, input string, streaming bool) string {
	t.Helper()
	result, err := ParseInput(input, InputConfig{Format: "auto", HasHeader: true, InferColumns: true})
	if err != nil {
		t.Fatalf("ParseInput() error: %v", err)
	}
	var buf bytes.Buffer
	opts := []tablewriter.Option{
		tablewriter.WithRenderer(NewRenderer(RendererConfig{Type: "blueprint", SymbolStyle: "ascii", Border: true})),
	}
	if streaming {
		opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	}
	if err := RenderTable(tablewriter.NewTable(&buf, opts...), result.Data); err != nil {
		t.Fatalf("RenderTable() error: %v", err)
	}
	return buf.String()
}

// The web tool set the header before starting a streaming table, which only
// draws a header it is given after Start: with streaming ticked the table came
// out without its header row.
func TestRenderTableStreamingKeepsHeader(t *testing.T) {
	for _, input := range []string{
		"Name,Age\nAlice,30\nBob,24\n",
		`[{"Name":"Alice","Age":30},{"Name":"Bob","Age":24}]`,
	} {
		got := renderParsed(t, input, true)
		want := "+--------+--------+\n" +
			"|  NAME  |  AGE   |\n" +
			"+--------+--------+\n" +
			"| Alice  | 30     |\n" +
			"| Bob    | 24     |\n" +
			"+--------+--------+\n"
		if got != want {
			t.Errorf("input %q\ngot:\n%s\nwant:\n%s", input, got, want)
		}
	}
}

func TestRenderTableBatch(t *testing.T) {
	got := renderParsed(t, "Name,Age\nAlice,30\nBob,24\n", false)
	want := "+-------+-----+\n" +
		"| NAME  | AGE |\n" +
		"+-------+-----+\n" +
		"| Alice | 30  |\n" +
		"| Bob   | 24  |\n" +
		"+-------+-----+\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderTableStreamingWithoutHeader(t *testing.T) {
	result, err := ParseInput("Alice,30\nBob,24\n", InputConfig{Format: "csv", InferColumns: true})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	if err := RenderTable(table, result.Data); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); !strings.Contains(got, "Alice") || !strings.Contains(got, "Bob") {
		t.Errorf("rows missing:\n%s", got)
	}
}
