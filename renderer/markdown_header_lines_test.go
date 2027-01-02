package renderer

import (
	"testing"

	"github.com/olekukonko/tablewriter/tw"
)

func TestMarkdownBatchedHeaderLines(t *testing.T) {
	m := NewMarkdown()
	m.Header([][]string{{"Order", "Unit"}, {"ID", "price"}}, tw.Formatting{})
	if got := m.pendingHeader; len(got) != 2 || got[0] != "Order ID" || got[1] != "Unit price" {
		t.Fatalf("unexpected header: %v", got)
	}
}

func TestMarkdownBatchedHeaderAfterSingleLine(t *testing.T) {
	m := NewMarkdown()
	m.Header([][]string{{"Total"}}, tw.Formatting{})
	m.Header([][]string{{"unit"}, {"price"}}, tw.Formatting{})
	if got := m.pendingHeader; len(got) != 1 || got[0] != "Total unit price" {
		t.Fatalf("expected each line exactly once, got %v", got)
	}
}
