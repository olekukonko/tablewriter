package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// In streaming mode the header line waits for the first row. When no row comes
// and a footer follows the header directly, the line still has to be drawn,
// also when the footer line itself is switched off.
func TestStreamHeaderLineBeforeFooterWithoutRows(t *testing.T) {
	widths := func() tw.Mapper[int, int] {
		m := tw.NewMapper[int, int]()
		m.Set(0, 8)
		m.Set(1, 8)
		return m
	}
	noFooterLine := tw.Rendition{Settings: tw.Settings{Lines: tw.Lines{ShowFooterLine: tw.Off}}}
	noHeaderLine := tw.Rendition{Settings: tw.Settings{Lines: tw.Lines{ShowHeaderLine: tw.Off, ShowFooterLine: tw.Off}}}

	cases := []struct {
		name string
		opts func() []tablewriter.Option
		want string
	}{
		{
			name: "ocean",
			opts: func() []tablewriter.Option {
				return []tablewriter.Option{tablewriter.WithRenderer(renderer.NewOcean())}
			},
			want: `
┌────────┬────────┐
│  NAME  │ COUNT  │
├────────┼────────┤
│  total │      3 │
└────────┴────────┘
`,
		},
		{
			name: "blueprint without a footer line",
			opts: func() []tablewriter.Option {
				return []tablewriter.Option{tablewriter.WithRendition(noFooterLine)}
			},
			want: `
┌────────┬────────┐
│  NAME  │ COUNT  │
├────────┼────────┤
│  total │      3 │
└────────┴────────┘
`,
		},
		{
			name: "blueprint with both lines",
			opts: func() []tablewriter.Option { return nil },
			want: `
┌────────┬────────┐
│  NAME  │ COUNT  │
├────────┼────────┤
│  total │      3 │
└────────┴────────┘
`,
		},
		{
			name: "neither line",
			opts: func() []tablewriter.Option {
				return []tablewriter.Option{tablewriter.WithRendition(noHeaderLine)}
			},
			want: `
┌────────┬────────┐
│  NAME  │ COUNT  │
│  total │      3 │
└────────┴────────┘
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var batch bytes.Buffer
			bt := tablewriter.NewTable(&batch, append(tc.opts(), tablewriter.WithColumnWidths(widths()))...)
			bt.Header("Name", "Count")
			bt.Footer("total", "3")
			if err := bt.Render(); err != nil {
				t.Fatalf("Render: %v", err)
			}

			var stream bytes.Buffer
			st := tablewriter.NewTable(&stream, append(tc.opts(),
				tablewriter.WithColumnWidths(widths()),
				tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))...)
			if err := st.Start(); err != nil {
				t.Fatalf("Start: %v", err)
			}
			st.Header("Name", "Count")
			st.Footer("total", "3")
			if err := st.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}

			if !visualCheck(t, tc.name+" batch", batch.String(), tc.want) {
				t.Error(batch.String())
			}
			if !visualCheck(t, tc.name+" stream", stream.String(), tc.want) {
				t.Error(stream.String())
			}
		})
	}
}

// A row between the header and the footer keeps everything as it was.
func TestStreamHeaderLineBeforeFooterWithRows(t *testing.T) {
	var buf bytes.Buffer
	m := tw.NewMapper[int, int]()
	m.Set(0, 8)
	m.Set(1, 8)
	st := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewOcean()),
		tablewriter.WithColumnWidths(m),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	if err := st.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	st.Header("Name", "Count")
	st.Append("a", "3")
	st.Footer("total", "3")
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	want := `
┌────────┬────────┐
│  NAME  │ COUNT  │
├────────┼────────┤
│ a      │ 3      │
│  total │      3 │
└────────┴────────┘
`
	if !visualCheck(t, "stream with rows", buf.String(), want) {
		t.Error(buf.String())
	}
}
