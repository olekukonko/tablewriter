package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// When AutoHide hides every column, Blueprint drew the left corner of each
// horizontal line but not the right one, while the content lines kept both
// borders. The frame came out as "┌", "││", "└".
func TestBlueprintAllColumnsHiddenClosesFrame(t *testing.T) {
	tests := []struct {
		name string
		rows [][]string
		want string
	}{
		{"no rows", nil, "┌┐\n││\n├┤\n││\n└┘\n"},
		{"blank rows", [][]string{{"", " "}, {"", ""}}, "┌┐\n││\n├┤\n││\n││\n├┤\n││\n└┘\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewBlueprint()),
				tablewriter.WithAutoHide(tw.On),
			)
			table.Header("Name", "Age")
			for _, row := range tc.rows {
				if err := table.Append(row); err != nil {
					t.Fatal(err)
				}
			}
			table.Footer("Total", "0")
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			if got := buf.String(); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// A table with only a left border keeps drawing just that border.
func TestBlueprintAllColumnsHiddenWithoutRightBorder(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Borders: tw.Border{Left: tw.On, Right: tw.Off, Top: tw.On, Bottom: tw.On},
		})),
		tablewriter.WithAutoHide(tw.On),
	)
	table.Header("Name", "Age")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "┌\n│\n└\n"; got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}
