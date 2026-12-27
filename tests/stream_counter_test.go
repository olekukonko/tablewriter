package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

type streamByteCounter struct{ n int }

func (c *streamByteCounter) Write(p []byte) (int, error) {
	c.n += len(p)
	return len(p), nil
}

func (c *streamByteCounter) Total() int { return c.n }

// Counters follow a streamed table as they follow a rendered one.
func TestStreamCountersSeeOutput(t *testing.T) {
	renderers := map[string]func() tw.Renderer{
		"blueprint": func() tw.Renderer { return renderer.NewBlueprint() },
		"ocean":     func() tw.Renderer { return renderer.NewOcean() },
		"markdown":  func() tw.Renderer { return renderer.NewMarkdown() },
	}
	for name, newRenderer := range renderers {
		for _, spot := range []tw.Spot{tw.SpotNone, tw.SpotTopCenter, tw.SpotBottomLeft} {
			t.Run(name, func(t *testing.T) {
				var buf bytes.Buffer
				bytesSeen := &streamByteCounter{}
				table := tablewriter.NewTable(&buf,
					tablewriter.WithRenderer(newRenderer()),
					tablewriter.WithLineCounter(),
					tablewriter.WithCounters(bytesSeen),
					tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
				if spot != tw.SpotNone {
					table.Caption(tw.Caption{Text: "caption", Spot: spot})
				}
				if err := table.Start(); err != nil {
					t.Fatalf("Start: %v", err)
				}
				table.Header("name", "count")
				if err := table.Append("alice", "1\n2"); err != nil {
					t.Fatalf("Append: %v", err)
				}
				table.Footer("total", "3")
				if err := table.Close(); err != nil {
					t.Fatalf("Close: %v", err)
				}

				if want := strings.Count(buf.String(), "\n"); want == 0 || table.Lines() != want {
					t.Errorf("Lines() = %d, want %d\n%s", table.Lines(), want, buf.String())
				}
				if bytesSeen.Total() != buf.Len() {
					t.Errorf("byte counter = %d, want %d", bytesSeen.Total(), buf.Len())
				}
			})
		}
	}
}

// Without a counter the stream is written as before.
func TestStreamWithoutCounters(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := table.Append("a", "b"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if table.Lines() != -1 {
		t.Errorf("Lines() = %d, want -1 without a line counter", table.Lines())
	}
	if strings.Count(buf.String(), "\n") != 3 {
		t.Errorf("unexpected output:\n%s", buf.String())
	}
}
