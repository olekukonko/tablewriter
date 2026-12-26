package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// A Markdown renderer caches the column alignments of the table it is drawing.
// The next table it draws must not inherit them.

func TestMarkdownStreamRestartForgetsAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))

	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	table.Header("a", "b")
	if err := table.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	buf.Reset()
	if err := table.Start(); err != nil {
		t.Fatalf("second Start: %v", err)
	}
	table.Header("c", "d", "e")
	if err := table.Append("3", "4", "5"); err != nil {
		t.Fatalf("second Append: %v", err)
	}
	if err := table.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	expected := `
|   C    |   D    |   E    |
|:-------|:-------|:-------|
| 3      | 4      | 5      |
`
	if !visualCheck(t, "MarkdownStreamRestart", buf.String(), expected) {
		t.Error(buf.String())
	}
}

func TestMarkdownSharedRendererForgetsAlignment(t *testing.T) {
	var buf bytes.Buffer
	shared := renderer.NewMarkdown()

	first := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(shared),
		tablewriter.WithRowAlignment(tw.AlignRight))
	first.Header("a", "b")
	if err := first.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := first.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
| A | B |
|--:|--:|
| 1 | 2 |
`
	if !visualCheck(t, "MarkdownSharedRenderer first", buf.String(), expected) {
		t.Error(buf.String())
	}

	buf.Reset()
	second := tablewriter.NewTable(&buf, tablewriter.WithRenderer(shared))
	second.Header("c", "d", "e")
	if err := second.Append("3", "4", "5"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := second.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected = `
| C | D | E |
|:--|:--|:--|
| 3 | 4 | 5 |
`
	if !visualCheck(t, "MarkdownSharedRenderer second", buf.String(), expected) {
		t.Error(buf.String())
	}
}

func TestMarkdownRerenderUsesNewAlignment(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewMarkdown()))
	table.Header("name", "n")
	if err := table.Append("alice", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
| NAME  | N |
|:------|:--|
| alice | 2 |
`
	if !visualCheck(t, "MarkdownRerender first", buf.String(), expected) {
		t.Error(buf.String())
	}

	buf.Reset()
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Row.Alignment.Global = tw.AlignRight
	})
	if err := table.Render(); err != nil {
		t.Fatalf("second Render: %v", err)
	}
	expected = `
| NAME  | N |
|------:|--:|
| alice | 2 |
`
	if !visualCheck(t, "MarkdownRerender second", buf.String(), expected) {
		t.Error(buf.String())
	}

	// Rendering the same table again gives the same output.
	again := buf.String()
	buf.Reset()
	if err := table.Render(); err != nil {
		t.Fatalf("third Render: %v", err)
	}
	if buf.String() != again {
		t.Errorf("third render differs:\n%s\nwant:\n%s", buf.String(), again)
	}
}
