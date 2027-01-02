package renderer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter/tw"
)

func TestHTMLClassEscaping(t *testing.T) {
	const class = `a"&b`
	h := NewHTML(HTMLConfig{
		TableClass: class, HeaderClass: class, BodyClass: class, FooterClass: class,
		RowClass: class, HeaderRowClass: class, FooterRowClass: class,
	})
	var buf bytes.Buffer
	if err := h.Start(&buf); err != nil {
		t.Fatal(err)
	}
	h.Header([][]string{{"head"}}, tw.Formatting{})
	h.Row([]string{"body"}, tw.Formatting{})
	h.Footer([][]string{{"foot"}}, tw.Formatting{})
	if got := strings.Count(buf.String(), `class="a&#34;&amp;b"`); got != 7 {
		t.Fatalf("escaped %d classes, want 7: %s", got, buf.String())
	}
}

// Cells colored for a terminal kept their escape sequences in the HTML output,
// where a browser shows them as stray characters such as "[31m".
func TestHTMLDropsANSISequences(t *testing.T) {
	tests := []struct {
		name string
		cell string
		want string
	}{
		{"color", "\x1b[31mred\x1b[0m", "red"},
		{"bold and color", "\x1b[1;32mok\x1b[0m done", "ok done"},
		{"hyperlink", "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\", "link"},
		{"with markup characters", "\x1b[31ma < b\x1b[0m", "a &lt; b"},
		{"across a line break", "\x1b[31mone\ntwo\x1b[0m", "one<br>two"},
		{"plain text", "plain [31m text", "plain [31m text"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, escape := range []bool{true, false} {
				want := tc.want
				if !escape {
					want = strings.ReplaceAll(want, "&lt;", "<")
				}
				h := NewHTML(HTMLConfig{EscapeContent: escape})
				var buf bytes.Buffer
				if err := h.Start(&buf); err != nil {
					t.Fatal(err)
				}
				h.Header([][]string{{tc.cell}}, tw.Formatting{})
				h.Row([]string{tc.cell}, tw.Formatting{})
				h.Footer([][]string{{tc.cell}}, tw.Formatting{})
				if err := h.Close(); err != nil {
					t.Fatal(err)
				}
				got := buf.String()
				if strings.ContainsRune(got, '\x1b') {
					t.Errorf("escape=%v: output keeps an escape character: %q", escape, got)
				}
				for _, cell := range []string{">" + want + "</th>", ">" + want + "</td>"} {
					if n := strings.Count(got, cell); n == 0 {
						t.Errorf("escape=%v: output has no %q: %q", escape, cell, got)
					}
				}
			}
		})
	}
}

func TestHTMLLiteralBreakPlaceholder(t *testing.T) {
	const marker = "[[--HTML_RENDERER_BR_PLACEHOLDER--]]"
	var buf strings.Builder
	h := &HTML{config: HTMLConfig{EscapeContent: true}, w: &buf}
	h.renderRowCell([]string{marker + "\nA&B"}, nil, tw.Row, 0)
	if got := buf.String(); !strings.Contains(got, ">"+marker+"<br>A&amp;B</td>") {
		t.Fatalf("unexpected content: %q", got)
	}
}
