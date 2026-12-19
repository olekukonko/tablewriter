package tests

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestMarkdownBorderlessHiddenColumns(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		option            tablewriter.Option
	}{
		{"auto hide", "SKU,Tag,Note\nA12,,\n,,\nB34,,\n", "| SKU \n|:----\n| A12 \n|     |\n| B34 \n", tablewriter.WithAutoHide(tw.On)},
		{"zero widths", "Tag,SKU,Note\na,A12,x\nb,,y\nc,B34,z\n", "| SKU \n|:----\n| A12 \n|     |\n| B34 \n", tablewriter.WithColumnWidths(tw.Mapper[int, int]{0: 0, 2: 0})},
		{"original single column", "SKU\nA12\nB34\n", " SKU \n:----\n A12 \n B34 \n", tablewriter.WithAutoHide(tw.On)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table, err := tablewriter.NewCSVReader(&buf, csv.NewReader(strings.NewReader(tc.input)), true,
				tablewriter.WithRenderer(renderer.NewMarkdown(tw.Rendition{Borders: tw.Border{Left: tw.Off, Right: tw.Off}})), tc.option)
			if err != nil {
				t.Fatal(err)
			}
			if err = table.Render(); err != nil {
				t.Fatal(err)
			}
			if got := buf.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
