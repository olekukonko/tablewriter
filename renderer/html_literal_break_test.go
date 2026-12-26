package renderer

import (
	"github.com/olekukonko/tablewriter/tw"
	"testing"
)

func TestHTMLLiteralBreakPlaceholder(t *testing.T) {
	const marker = "[[--HTML_RENDERER_BR_PLACEHOLDER--]]"
	h := &HTML{config: HTMLConfig{EscapeContent: true}}
	_, _, got := h.renderRowCell(marker+"\nA&B", tw.CellContext{}, false, 0)
	if got != marker+"<br>A&amp;B" {
		t.Fatalf("unexpected content: %q", got)
	}
}
