package renderer_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
)

// Control characters such as NUL or backspace are not allowed in XML, so one
// in a cell used to produce an SVG that XML parsers reject.
func TestSVGDropsCharactersInvalidInXML(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewSVG()))
	table.Header("Name", "Note")
	table.Append("al\x00ice", "back\x08space \x0c\x1f end")
	table.Append("bad \xff utf8", "kept: <b> & é 日本 \ufffd")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	out := buf.String()

	decoder := xml.NewDecoder(strings.NewReader(out))
	var text []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("output is not well-formed XML: %v\n%q", err, out)
		}
		if data, ok := token.(xml.CharData); ok {
			if s := strings.TrimSpace(string(data)); s != "" {
				text = append(text, s)
			}
		}
	}

	got := strings.Join(text, "|")
	for _, want := range []string{"alice", "backspace  end", "bad  utf8", "kept: <b> & é 日本 \ufffd"} {
		if !strings.Contains(got, want) {
			t.Errorf("cell text %q is missing from %q", want, got)
		}
	}
}
