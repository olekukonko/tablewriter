package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// captionLine returns the one line of the output that is not part of the table.
func captionLine(t *testing.T, out string) string {
	t.Helper()
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if !strings.ContainsAny(line, "┌│├└") {
			return line
		}
	}
	t.Fatalf("no caption line in:\n%s", out)
	return ""
}

// An alignment given with the caption wins over the one its spot implies.
// That has to hold for tw.AlignLeft too, which is also tw.AlignDefault.
func TestCaptionExplicitAlignWinsOverSpot(t *testing.T) {
	const (
		left   = "cap               "
		center = "        cap       "
		right  = "               cap"
	)
	cases := []struct {
		name  string
		spot  tw.Spot
		align tw.Align
		want  string
	}{
		{"center spot, left", tw.SpotBottomCenter, tw.AlignLeft, left},
		{"top center spot, left", tw.SpotTopCenter, tw.AlignLeft, left},
		{"right spot, left", tw.SpotTopRight, tw.AlignLeft, left},
		{"bottom right spot, left", tw.SpotBottomRight, tw.AlignLeft, left},
		{"no spot, left", tw.SpotNone, tw.AlignLeft, left},
		{"left spot, left", tw.SpotBottomLeft, tw.AlignLeft, left},
		{"center spot, right", tw.SpotBottomCenter, tw.AlignRight, right},
		{"left spot, center", tw.SpotTopLeft, tw.AlignCenter, center},
		{"center spot, no align", tw.SpotBottomCenter, tw.AlignNone, center},
		{"right spot, no align", tw.SpotTopRight, tw.AlignNone, right},
		{"right spot, empty align", tw.SpotBottomRight, "", right},
		{"left spot, empty align", tw.SpotTopLeft, "", left},
		{"no spot, empty align", tw.SpotNone, "", center},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, stream := range []bool{false, true} {
				var buf bytes.Buffer
				widths := tw.NewMapper[int, int]()
				widths.Set(0, 7)
				widths.Set(1, 8)
				opts := []tablewriter.Option{tablewriter.WithColumnWidths(widths)}
				if stream {
					opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
				}
				table := tablewriter.NewTable(&buf, opts...)
				table.Caption(tw.Caption{Text: "cap", Spot: tc.spot, Align: tc.align})
				if stream {
					if err := table.Start(); err != nil {
						t.Fatalf("Start: %v", err)
					}
				}
				table.Header("name", "number")
				if err := table.Append("alice", "2"); err != nil {
					t.Fatalf("Append: %v", err)
				}
				var err error
				if stream {
					err = table.Close()
				} else {
					err = table.Render()
				}
				if err != nil {
					t.Fatalf("render: %v", err)
				}
				if got := captionLine(t, buf.String()); got != tc.want {
					t.Errorf("stream=%v: caption line = %q, want %q\n%s", stream, got, tc.want, buf.String())
				}
			}
		})
	}
}

func TestCaptionWithAlignLeft(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Caption(tw.Caption{Text: "cap", Spot: tw.SpotBottomCenter}.WithAlign(tw.AlignLeft))
	table.Header("name", "number")
	if err := table.Append("alice", "2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if got := captionLine(t, buf.String()); !strings.HasPrefix(got, "cap") {
		t.Errorf("caption line = %q, want it to start with the caption\n%s", got, buf.String())
	}
}
