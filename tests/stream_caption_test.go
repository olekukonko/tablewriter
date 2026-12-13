package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

func TestStreamCaption(t *testing.T) {
	render := func(t *testing.T, spot tw.Spot) string {
		t.Helper()
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
		if spot != tw.SpotNone {
			table.Caption(tw.Caption{Text: "Users", Spot: spot})
		}
		if err := table.Start(); err != nil {
			t.Fatalf("Start: %v", err)
		}
		table.Header([]string{"Name", "Status"})
		if err := table.Append([]string{"alice", "active"}); err != nil {
			t.Fatalf("Append: %v", err)
		}
		if err := table.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		return buf.String()
	}

	plain := render(t, tw.SpotNone)
	tests := []struct {
		name string
		spot tw.Spot
		top  bool
	}{
		{"Top", tw.SpotTopCenter, true},
		{"Bottom", tw.SpotBottomCenter, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := render(t, tc.spot)
			var caption string
			if tc.top && strings.HasSuffix(got, plain) {
				caption = strings.TrimSuffix(got, plain)
			} else if !tc.top && strings.HasPrefix(got, plain) {
				caption = strings.TrimPrefix(got, plain)
			}
			if strings.TrimSpace(caption) != "Users" || strings.Count(caption, "\n") != 1 {
				t.Fatalf("caption missing or misplaced:\n%s", got)
			}
			// The caption is centered over the full table width.
			want := len([]rune(strings.SplitN(plain, "\n", 2)[0]))
			if w := len([]rune(strings.TrimSuffix(caption, "\n"))); w != want {
				t.Errorf("caption width = %d, want table width %d:\n%s", w, want, got)
			}
		})
	}
}
