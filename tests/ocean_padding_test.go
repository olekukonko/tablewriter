package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// The column widths count an empty padding as no cell, but Ocean drew it as a
// space and took that cell from the content: "bb" came out as "b", and with
// no padding on either side the two-letter column was blank.
func TestOceanEmptyPaddingKeepsContent(t *testing.T) {
	tests := []struct {
		name    string
		padding tw.Padding
		want    string
	}{
		{
			"no left padding",
			tw.Padding{Left: "", Right: " "},
			`
┌───┬──────┐
│ID │NAME  │
├───┼──────┤
│bb │alice │
│   │total │
└───┴──────┘
`,
		},
		{
			"no right padding",
			tw.Padding{Left: " ", Right: ""},
			`
┌───┬──────┐
│ ID│ NAME │
├───┼──────┤
│ bb│ alice│
│   │ total│
└───┴──────┘
`,
		},
		{
			"no padding",
			tw.Padding{Left: "", Right: ""},
			`
┌──┬─────┐
│ID│NAME │
├──┼─────┤
│bb│alice│
│  │total│
└──┴─────┘
`,
		},
		{
			"no padding, overwrite",
			tw.Padding{Left: "", Right: "", Overwrite: true},
			`
┌──┬─────┐
│ID│NAME │
├──┼─────┤
│bb│alice│
│  │total│
└──┴─────┘
`,
		},
		{
			"default padding",
			tw.Padding{Left: " ", Right: " "},
			`
┌────┬───────┐
│ ID │ NAME  │
├────┼───────┤
│ bb │ alice │
│    │ total │
└────┴───────┘
`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewOcean()),
				tablewriter.WithPadding(tc.padding),
			)
			table.Header("id", "name")
			if err := table.Append("bb", "alice"); err != nil {
				t.Fatal(err)
			}
			table.Footer("", "total")
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			if !visualCheck(t, "OceanEmptyPadding", buf.String(), tc.want) {
				t.Error(table.Debug())
			}
		})
	}
}
