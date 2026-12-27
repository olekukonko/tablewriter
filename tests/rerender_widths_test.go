package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// A table can be rendered more than once. Each render measures the content
// it is given, not the content of the render before it.

func TestRerenderAfterShorterHeaderAndFooter(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header("a very long header name", "b")
	if err := table.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	table.Footer("a long footer text", "f")
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
┌─────────────────────────┬───┐
│ A VERY LONG HEADER NAME │ B │
├─────────────────────────┼───┤
│ 1                       │ 2 │
├─────────────────────────┼───┤
│      a long footer text │ f │
└─────────────────────────┴───┘
`
	if !visualCheck(t, "first render", buf.String(), expected) {
		t.Error(buf.String())
	}

	buf.Reset()
	table.Header("h", "b")
	table.Footer("f", "f")
	if err := table.Render(); err != nil {
		t.Fatalf("second Render: %v", err)
	}
	expected = `
┌───┬───┐
│ H │ B │
├───┼───┤
│ 1 │ 2 │
├───┼───┤
│ f │ f │
└───┴───┘
`
	if !visualCheck(t, "second render", buf.String(), expected) {
		t.Error(buf.String())
	}
}

func TestRerenderAfterNarrowerPadding(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithPadding(tw.Padding{Left: "    ", Right: "    "}))
	if err := table.Append("1", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
┌─────────┬─────────┐
│    1    │    2    │
└─────────┴─────────┘
`
	if !visualCheck(t, "wide padding", buf.String(), expected) {
		t.Error(buf.String())
	}

	buf.Reset()
	table.Options(tablewriter.WithPadding(tw.Padding{Left: " ", Right: " "}))
	if err := table.Render(); err != nil {
		t.Fatalf("second Render: %v", err)
	}
	expected = `
┌───┬───┐
│ 1 │ 2 │
└───┴───┘
`
	if !visualCheck(t, "narrow padding", buf.String(), expected) {
		t.Error(buf.String())
	}
}

// Rendering an unchanged table twice, and adding rows in between, still works.
func TestRerenderUnchangedAndGrown(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header("name", "n")
	if err := table.Append("al", "1"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	first := buf.String()

	buf.Reset()
	if err := table.Render(); err != nil {
		t.Fatalf("second Render: %v", err)
	}
	if buf.String() != first {
		t.Errorf("unchanged table rendered differently:\n%s\nwant:\n%s", buf.String(), first)
	}

	buf.Reset()
	if err := table.Append("a longer name", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("third Render: %v", err)
	}
	expected := `
┌───────────────┬───┐
│     NAME      │ N │
├───────────────┼───┤
│ al            │ 1 │
│ a longer name │ 2 │
└───────────────┴───┘
`
	if !visualCheck(t, "grown", buf.String(), expected) {
		t.Error(buf.String())
	}
}
