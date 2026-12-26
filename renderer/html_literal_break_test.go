package renderer

import (
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter/tw"
)

func TestHTMLLiteralBreakPlaceholder(t *testing.T) {
	const marker = "[[--HTML_RENDERER_BR_PLACEHOLDER--]]"
	var buf strings.Builder
	h := &HTML{config: HTMLConfig{EscapeContent: true}, w: &buf}
	h.renderRowCell([]string{marker + "\nA&B"}, nil, tw.Row, 0)
	if got := buf.String(); !strings.Contains(got, ">"+marker+"<br>A&amp;B</td>") {
		t.Fatalf("unexpected content: %q", got)
	}
}
