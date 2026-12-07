// File: tests/caption_overflow_test.go
package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// TestCaptionWordWiderThanTableNotTruncated guards against silently dropping
// caption text when a single word (or an unbreakable run such as CJK text) is
// wider than the rendered table. WrapString keeps such words whole, so the
// caption printer must not truncate the resulting line.
func TestCaptionWordWiderThanTableNotTruncated(t *testing.T) {
	const word = "supercalifragilisticexpialidocious"

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Header([]string{"A"})
	table.Append([]string{"x"})
	table.Caption(tw.Caption{Text: word, Spot: tw.SpotBottomCenter})
	table.Render()

	// Remove layout whitespace so the assertion is independent of padding.
	flat := strings.Join(strings.Fields(buf.String()), "")
	if !strings.Contains(flat, word) {
		t.Fatalf("caption text was truncated: want output to contain %q, got:\n%s", word, buf.String())
	}
}
