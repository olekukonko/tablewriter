package renderer

import (
	"github.com/olekukonko/tablewriter/tw"
	"testing"
)

func TestMarkdownBatchedHeaderLines(t *testing.T) {
	m := NewMarkdown()
	m.Header([][]string{{"Order", "Unit"}, {"ID", "price"}}, tw.Formatting{})
	if got := m.pendingHeader; len(got) != 2 || got[0] != "Order ID" || got[1] != "Unit price" {
		t.Fatalf("unexpected header: %v", got)
	}
}
