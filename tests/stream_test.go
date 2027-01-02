package tests

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// streamStartWriteRenderer writes during Start and deliberately ignores the
// write error, as renderers with void section methods do.
type streamStartWriteRenderer struct {
	tw.Renderer
	payload []byte
}

func (r *streamStartWriteRenderer) Start(w io.Writer) error {
	_, _ = w.Write(r.payload)
	return r.Renderer.Start(w)
}

// streamCloseWriteRenderer writes during Close and deliberately ignores the
// write error.
type streamCloseWriteRenderer struct {
	tw.Renderer
	w io.Writer
}

func (r *streamCloseWriteRenderer) Close() error {
	_, _ = r.w.Write([]byte("close\n"))
	return r.Renderer.Close()
}

func (r *streamCloseWriteRenderer) Start(w io.Writer) error {
	r.w = w
	return r.Renderer.Start(w)
}

type streamMaxWidthItem struct {
	ID   int
	Note string `tw:"max_width=10"`
}

type streamByteCounter struct{ n int }

func (c *streamByteCounter) Total() int { return c.n }

func (c *streamByteCounter) Write(p []byte) (int, error) {
	c.n += len(p)
	return len(p), nil
}

// createStreamTable creates a TableStream with the  renderer for testing.
func createStreamTable(t *testing.T, w *bytes.Buffer, opts ...tablewriter.Option) *tablewriter.Table {
	t.Helper()
	opts = append(opts, tablewriter.WithRenderer(renderer.NewBlueprint()))
	return tablewriter.NewTable(w, opts...)
}

func newStreamingTable(w io.Writer, opts ...tablewriter.Option) *tablewriter.Table {
	allOpts := []tablewriter.Option{
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	}
	allOpts = append(allOpts, opts...)
	return tablewriter.NewTable(w, allOpts...)
}

// streamRows renders the rows in streaming mode, without a header, so that
// the column widths come from the first row.
func streamRows(t *testing.T, rows []any, opts ...tablewriter.Option) string {
	t.Helper()
	var buf bytes.Buffer
	opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
	table := tablewriter.NewTable(&buf, opts...)
	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, row := range rows {
		if err := table.Append(row); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	if err := table.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return buf.String()
}

// Batch mode is the reference: the same options give the same cells there.
func TestBatchColumnMaxWidthReference(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRowMaxWidth(10))
	if err := table.Append("1", "a rather long note here"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Append("2", "short"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	expected := `
┌───┬──────────┐
│ 1 │ a rather │
│   │ long     │
│   │ note     │
│   │ here     │
│ 2 │ short    │
└───┴──────────┘
`
	if !visualCheck(t, "batch reference", buf.String(), expected) {
		t.Error(buf.String())
	}
}

func TestBorders(t *testing.T) {
	data := [][]string{{"A", "B"}, {"C", "D"}}
	// widths := map[int]int{0: 3, 1: 3} // Content (1) + padding (1+1) = 3

	tests := []struct {
		name     string
		borders  tw.Border
		expected string
	}{
		{
			name:    "All Off",
			borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
			expected: `
A │ B
C │ D
`,
		},
		{
			name:    "No Left/Right",
			borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.On, Bottom: tw.On},
			expected: `
───┬───
A │ B
C │ D
───┴───
`,
		},
		{
			name:    "No Top/Bottom",
			borders: tw.Border{Left: tw.On, Right: tw.On, Top: tw.Off, Bottom: tw.Off},
			expected: `
│ A │ B │
│ C │ D │
`,
		},
		{
			name:    "Only Left",
			borders: tw.Border{Left: tw.On, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
			expected: `
│ A │ B
│ C │ D
`,
		},
		{
			name:    "Default",
			borders: tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On},
			expected: `
┌───┬───┐
│ A │ B │
│ C │ D │
└───┴───┘
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			r := renderer.NewBlueprint(
				tw.Rendition{
					Borders: tt.borders,
				},
			)
			st := tablewriter.NewTable(&buf,
				tablewriter.WithConfig(tablewriter.Config{Row: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}}}),
				tablewriter.WithRenderer(r),
				tablewriter.WithDebug(false),
			)

			st.Append(data[0])
			st.Append(data[1])
			err := st.Render()
			if err != nil {
				t.Fatalf("End failed: %v", err)
			}

			if !visualCheck(t, "StreamBorders_"+tt.name, buf.String(), tt.expected) {
				fmt.Printf("--- DEBUG LOG for %s ---\n", tt.name)
				fmt.Println(st.Debug().String())
				t.Fail()
			}
		})
	}
}

func TestStreamAppendPropagatesWriteErrors(t *testing.T) {
	broken := errors.New("output unavailable")
	for _, caption := range []tw.Spot{tw.SpotNone, tw.SpotTopLeft, tw.SpotBottomLeft} {
		for _, short := range []bool{false, true} {
			t.Run(fmt.Sprintf("caption=%d/short=%t", caption, short), func(t *testing.T) {
				w := &failingTableWriter{failAt: 1, err: broken, short: short}
				table := newStreamingTable(w)
				if caption != tw.SpotNone {
					table.Caption(tw.Caption{Text: "caption", Spot: caption})
				}
				if err := table.Start(); err != nil {
					t.Fatalf("Start: %v", err)
				}

				want := broken
				if short {
					want = io.ErrShortWrite
				}
				if err := table.Append([]string{"test"}); !errors.Is(err, want) {
					t.Fatalf("Append() error=%v, want %v", err, want)
				}
				if w.calls != w.failAt {
					t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
				}
				// Close reports the sticky failure and must not resume writing.
				if err := table.Close(); !errors.Is(err, want) {
					t.Fatalf("Close() error=%v, want %v", err, want)
				}
				if w.calls != w.failAt {
					t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
				}

				// A new stream after Close starts with fresh error state.
				w.failAt = 0
				w.Buffer.Reset()
				if err := table.Start(); err != nil {
					t.Fatalf("retry Start: %v", err)
				}
				if err := table.Append([]string{"test"}); err != nil {
					t.Fatalf("retry Append: %v", err)
				}
				if err := table.Close(); err != nil {
					t.Fatalf("retry Close: %v", err)
				}
				if w.Len() == 0 {
					t.Fatal("retry produced no output")
				}
			})
		}
	}
}

// TestStreamBasic tests basic streaming table rendering with header, rows, and footer.
func TestStreamBasic(t *testing.T) {
	var buf bytes.Buffer

	t.Run("TestStreamBasic", func(t *testing.T) {
		buf.Reset()
		st := createStreamTable(t, &buf,
			tablewriter.WithConfig(tablewriter.Config{
				Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
				Row:    tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
				Footer: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
			}),
			tablewriter.WithDebug(false),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		)

		err := st.Start()
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header([]string{"Name", "Age", "City"})
		st.Append([]string{"Alice", "25", "New York"})
		st.Append([]string{"Bob", "30", "Boston"})
		st.Footer([]string{"Total", "55", "*"})
		err = st.Close()
		if err != nil {
			t.Fatalf("End failed: %v", err)
		}

		// Widths: Name(5)+2=7, Age(3)+2=5, City(8)+2=10
		expected := `
		┌────────┬────────┬────────┐
		│  NAME  │  AGE   │  CITY  │
		├────────┼────────┼────────┤
		│ Alice  │ 25     │ New    │
		│        │        │ York   │
		│ Bob    │ 30     │ Boston │
		├────────┼────────┼────────┤
		│ Total  │ 55     │ *      │
		└────────┴────────┴────────┘
`
		if !visualCheck(t, "StreamBasic", buf.String(), expected) {
			fmt.Println(st.Debug())
			t.Fail()
		}
	})

	t.Run("TestStreamBasicGlobal", func(t *testing.T) {
		buf.Reset()
		st := createStreamTable(t, &buf,
			tablewriter.WithConfig(tablewriter.Config{
				Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
				Row:    tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
				Footer: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignRight}},
			}),
			tablewriter.WithDebug(false),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		)

		err := st.Start()
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header([]string{"Name", "Age", "City"})
		st.Append([]string{"Alice", "25", "New York"})
		st.Append([]string{"Bob", "30", "Boston"})
		st.Footer([]string{"Total", "55", "*"})

		err = st.Close()
		if err != nil {
			t.Fatalf("End failed: %v", err)
		}

		// Widths: Name(5)+2=7, Age(3)+2=5, City(8)+2=10
		expected := `
		┌────────┬────────┬────────┐
		│  NAME  │  AGE   │  CITY  │
		├────────┼────────┼────────┤
		│ Alice  │ 25     │ New    │
		│        │        │ York   │
		│ Bob    │ 30     │ Boston │
		├────────┼────────┼────────┤
		│  Total │     55 │      * │
		└────────┴────────┴────────┘
`
		if !visualCheck(t, "StreamBasic", buf.String(), expected) {
			fmt.Println(st.Debug())
			t.Fail()
		}
	})
}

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

func TestStreamClosePropagatesCaptionWriteErrors(t *testing.T) {
	broken := errors.New("output unavailable")
	for _, short := range []bool{false, true} {
		t.Run(fmt.Sprintf("short=%t", short), func(t *testing.T) {
			w := &failingTableWriter{err: broken}
			r := renderer.NewBlueprint(tw.Rendition{
				Borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
			})
			table := newStreamingTable(w, tablewriter.WithRenderer(r))
			table.Caption(tw.Caption{Text: "caption", Spot: tw.SpotBottomLeft})
			if err := table.Start(); err != nil {
				t.Fatalf("Start: %v", err)
			}
			if err := table.Append([]string{"test"}); err != nil {
				t.Fatalf("Append: %v", err)
			}

			w.failAt = w.calls + 1
			w.short = short
			want := broken
			if short {
				want = io.ErrShortWrite
			}
			if err := table.Close(); !errors.Is(err, want) {
				t.Fatalf("Close() error=%v, want %v", err, want)
			}
			if w.calls != w.failAt {
				t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
			}
		})
	}
}

func TestStreamClosePropagatesRendererCloseWriteErrors(t *testing.T) {
	broken := errors.New("output unavailable")
	w := &failingTableWriter{err: broken}
	r := &streamCloseWriteRenderer{Renderer: renderer.NewBlueprint(tw.Rendition{
		Borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
	})}
	table := newStreamingTable(w, tablewriter.WithRenderer(r))
	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := table.Append([]string{"test"}); err != nil {
		t.Fatalf("Append: %v", err)
	}

	w.failAt = w.calls + 1
	if err := table.Close(); !errors.Is(err, broken) {
		t.Fatalf("Close() error=%v, want %v", err, broken)
	}
	if w.calls != w.failAt {
		t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
	}
}

func TestStreamClosePropagatesWriteErrors(t *testing.T) {
	broken := errors.New("output unavailable")
	for _, short := range []bool{false, true} {
		t.Run(fmt.Sprintf("short=%t", short), func(t *testing.T) {
			w := &failingTableWriter{err: broken}
			table := newStreamingTable(w)
			if err := table.Start(); err != nil {
				t.Fatalf("Start: %v", err)
			}
			if err := table.Append([]string{"test"}); err != nil {
				t.Fatalf("Append: %v", err)
			}

			w.failAt = w.calls + 1
			w.short = short
			want := broken
			if short {
				want = io.ErrShortWrite
			}
			if err := table.Close(); !errors.Is(err, want) {
				t.Fatalf("Close() error=%v, want %v", err, want)
			}
			if w.calls != w.failAt {
				t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
			}
		})
	}
}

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

// TestStreamCustomPadding tests streaming table with custom padding.
func TestStreamCustomPadding(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{
			Padding: tw.CellPadding{Global: tw.Padding{Left: ">>", Right: "<<"}},
		},
		Row: tw.CellConfig{
			Padding: tw.CellPadding{Global: tw.Padding{Left: ">>", Right: "<<"}},
		},
		Stream: tw.StreamConfig{
			Enable: true,
		},
		Widths: tw.CellWidth{
			PerColumn: map[int]int{0: 7, 1: 7},
		},
	}),
		tablewriter.WithDebug(false))

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"Head1", "Head2"}) // Truncates: 5>3 -> "He…"
	st.Append([]string{"R1C1", "R1C2"})   // Truncates: 4>3 -> "R1…"
	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	expected := `
		┌───────┬───────┐
		│>>HE…<<│>>HE…<<│
		├───────┼───────┤
		│>>R1C<<│>>R1C<<│
		│>>1<<<<│>>2<<<<│
		└───────┴───────┘
`
	if !visualCheck(t, "StreamCustomPadding", buf.String(), expected) {
		fmt.Println("--- DEBUG LOG ---")
		fmt.Println(st.Debug().String())
		t.Fail()
	}
}

// TestStreamEmptyCells tests streaming table with empty and sparse cells.
func TestStreamEmptyCells(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
		Row:    tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
		Stream: tw.StreamConfig{
			Enable: true,
		},
		Widths: tw.CellWidth{
			Global: 20,
		},
	}),
		tablewriter.WithDebug(false))

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"H1", "", "H3"})     // Widths: 2+2=4, 0+2=2->3, 2+2=4
	st.Append([]string{"", "R1C2", ""})     // Needs: 0+2=2, 4+2=6, 0+2=2
	st.Append([]string{"R2C1", "", "R2C3"}) // Needs: 4+2=6, 0+2=2, 4+2=6
	st.Append([]string{"", "", ""})         // Needs: 0+2=2, 0+2=2, 0+2=2
	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	expected := `
        ┌──────┬─────┬─────┐
        │ H 1  │     │ H 3 │
        ├──────┼─────┼─────┤
        │      │ R1C │     │
        │      │ 2   │     │
        │ R2C1 │     │ R2C │
        │      │     │ 3   │
        │      │     │     │
        └──────┴─────┴─────┘
`
	if !visualCheck(t, "StreamEmptyCells", buf.String(), expected) {
		fmt.Println("--- DEBUG LOG ---")
		fmt.Println(st.Debug().String())
		t.Fail()
	}
}

func TestStreamFooterBottomPaddingMatchesBatch(t *testing.T) {
	cfg := tablewriter.Config{
		Footer: tw.CellConfig{
			Padding: tw.CellPadding{
				Global:    tw.Padding{Left: " ", Right: " "},
				PerColumn: []tw.Padding{{Bottom: "^"}, {Bottom: "."}},
			},
		},
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int]().Set(0, 5).Set(1, 5),
		},
	}

	var batchBuf bytes.Buffer
	bt := tablewriter.NewTable(&batchBuf, tablewriter.WithConfig(cfg))
	bt.Header("A", "B")
	if err := bt.Append([]string{"x", "y"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	bt.Footer("F", "G")
	if err := bt.Render(); err != nil {
		t.Fatalf("batch Render failed: %v", err)
	}

	var streamBuf bytes.Buffer
	st := tablewriter.NewTable(&streamBuf,
		tablewriter.WithConfig(cfg),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header("A", "B")
	if err := st.Append([]string{"x", "y"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	st.Footer("F", "G")
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if streamBuf.String() != batchBuf.String() {
		t.Fatalf("streaming footer bottom padding does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s",
			batchBuf.String(), streamBuf.String())
	}
}

func TestStreamFooterMergeHorizontal(t *testing.T) {
	cfg := tablewriter.Config{
		Footer: tw.CellConfig{
			Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
		},
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int]().Set(0, 7).Set(1, 7).Set(2, 7),
		},
	}

	var batchBuf bytes.Buffer
	bt := tablewriter.NewTable(&batchBuf, tablewriter.WithConfig(cfg))
	bt.Header("Item", "Qty", "Price")
	if err := bt.Append([]string{"Apple", "2", "$4"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	bt.Footer("Total", "Total", "$4")
	if err := bt.Render(); err != nil {
		t.Fatalf("batch Render failed: %v", err)
	}

	var streamBuf bytes.Buffer
	st := tablewriter.NewTable(&streamBuf,
		tablewriter.WithConfig(cfg),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header("Item", "Qty", "Price")
	if err := st.Append([]string{"Apple", "2", "$4"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	st.Footer("Total", "Total", "$4")
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if streamBuf.String() != batchBuf.String() {
		t.Fatalf("streaming footer with MergeHorizontal does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s",
			batchBuf.String(), streamBuf.String())
	}
}

// A streamed table that only receives a footer must still open with a top
// border, as it does when it starts with a header or a row.
func TestStreamFooterOnlyTopBorder(t *testing.T) {
	render := func(t *testing.T, opts ...tablewriter.Option) string {
		t.Helper()
		var buf bytes.Buffer
		opts = append([]tablewriter.Option{tablewriter.WithStreaming(tw.StreamConfig{Enable: true})}, opts...)
		st := tablewriter.NewTable(&buf, opts...)
		if err := st.Start(); err != nil {
			t.Fatalf("Start: %v", err)
		}
		st.Footer("Total", "7")
		if err := st.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		return buf.String()
	}

	t.Run("blueprint", func(t *testing.T) {
		expected := `
	┌─────────┬────────┐
	│   Total │      7 │
	└─────────┴────────┘
`
		if !visualCheck(t, "StreamFooterOnlyTopBorder", render(t), expected) {
			t.Fail()
		}
	})

	t.Run("ocean", func(t *testing.T) {
		expected := `
	┌─────────┬────────┐
	│   Total │      7 │
	└─────────┴────────┘
`
		got := render(t, tablewriter.WithRenderer(renderer.NewOcean()))
		if !visualCheck(t, "StreamFooterOnlyTopBorderOcean", got, expected) {
			t.Fail()
		}
	})

	t.Run("top border disabled", func(t *testing.T) {
		expected := `
	│   Total │      7 │
	└─────────┴────────┘
`
		got := render(t, tablewriter.WithRendition(tw.Rendition{Borders: tw.Border{Top: tw.Off}}))
		if !visualCheck(t, "StreamFooterOnlyTopBorderDisabled", got, expected) {
			t.Fail()
		}
	})
}

func TestStreamFooterTopPaddingMatchesBatch(t *testing.T) {
	cfg := tablewriter.Config{
		Footer: tw.CellConfig{
			Padding: tw.CellPadding{Global: tw.Padding{Left: " ", Right: " ", Top: "-"}},
		},
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int]().Set(0, 7),
		},
	}

	var batchBuf bytes.Buffer
	bt := tablewriter.NewTable(&batchBuf, tablewriter.WithConfig(cfg))
	bt.Header("H")
	if err := bt.Append([]string{"A"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	bt.Footer("F")
	if err := bt.Render(); err != nil {
		t.Fatalf("batch Render failed: %v", err)
	}

	var streamBuf bytes.Buffer
	st := tablewriter.NewTable(&streamBuf,
		tablewriter.WithConfig(cfg),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header("H")
	if err := st.Append([]string{"A"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	st.Footer("F")
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if streamBuf.String() != batchBuf.String() {
		t.Fatalf("streaming footer top padding does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s",
			batchBuf.String(), streamBuf.String())
	}
}

func TestStreamFormating(t *testing.T) {
	var buf bytes.Buffer

	st := createStreamTable(t, &buf,
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
			Row:    tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
			Footer: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
			Widths: tw.CellWidth{PerColumn: map[int]int{0: 12, 1: 8, 2: 10}},
		}),

		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{
			Enable: true,
		}),
	)

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	data := [][]any{
		{Name{"Al  i  CE", " Ma  SK"}, Age(25), "New York"},
		{Name{"bOb", "mar   le   y"}, Age(30), "Boston"},
	}

	st.Header([]string{"Name", "Age", "City"})
	st.Bulk(data)

	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	// Widths: Name(5)+2=7, Age(3)+2=5, City(8)+2=10
	expected := `
		┌────────────┬────────┬──────────┐
		│    NAME    │  AGE   │   CITY   │
		├────────────┼────────┼──────────┤
		│ Alice Mask │ 25yrs  │ New York │
		│ Bob Marley │ 30yrs  │ Boston   │
		└────────────┴────────┴──────────┘
`
	if !visualCheck(t, "StreamBasic", buf.String(), expected) {
		fmt.Println(st.Debug())
		t.Fail()
	}
}

func TestStreamHeaderMergeHorizontal(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		var buf bytes.Buffer
		st := tablewriter.NewTable(&buf,
			tablewriter.WithConfig(tablewriter.Config{
				Header: tw.CellConfig{
					Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
				},
				Widths: tw.CellWidth{
					PerColumn: tw.NewMapper[int, int]().Set(0, 7).Set(1, 7).Set(2, 7),
				},
			}),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		)
		if err := st.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header("Name", "Name", "n")
		if err := st.Append([]string{"Alice", "Smith", "1"}); err != nil {
			t.Fatalf("Append failed: %v", err)
		}
		if err := st.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}

		expected := `
			┌───────────────┬───────┐
			│     NAME      │   N   │
			├───────┬───────┼───────┤
			│ Alice │ Smith │ 1     │
			└───────┴───────┴───────┘
		`
		if !visualCheck(t, "StreamHeaderMergeHorizontal/basic", buf.String(), expected) {
			t.Fail()
		}
	})

	t.Run("with_padding", func(t *testing.T) {
		var buf bytes.Buffer
		st := tablewriter.NewTable(&buf,
			tablewriter.WithConfig(tablewriter.Config{
				Header: tw.CellConfig{
					Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
					Padding: tw.CellPadding{
						Global: tw.Padding{Top: " ", Bottom: " ", Left: " ", Right: " "},
					},
				},
				Widths: tw.CellWidth{
					PerColumn: tw.NewMapper[int, int]().Set(0, 7).Set(1, 7).Set(2, 7),
				},
			}),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		)
		if err := st.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header("Name", "Name", "n")
		if err := st.Append([]string{"Alice", "Smith", "1"}); err != nil {
			t.Fatalf("Append failed: %v", err)
		}
		if err := st.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}

		expected := `
			┌───────────────┬───────┐
			│               │       │
			│     NAME      │   N   │
			│               │       │
			├───────┬───────┼───────┤
			│ Alice │ Smith │ 1     │
			└───────┴───────┴───────┘
		`
		if !visualCheck(t, "StreamHeaderMergeHorizontal/with_padding", buf.String(), expected) {
			t.Fail()
		}
	})
}

func TestStreamHeaderWriteErrorReportedByAppend(t *testing.T) {
	broken := errors.New("output unavailable")
	w := &failingTableWriter{failAt: 1, err: broken}
	table := newStreamingTable(w)
	if err := table.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	table.Header([]string{"name"})
	if w.calls != w.failAt {
		t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
	}
	if err := table.Append([]string{"test"}); !errors.Is(err, broken) {
		t.Fatalf("Append() error=%v, want %v", err, broken)
	}
	if w.calls != w.failAt {
		t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
	}
	if err := table.Close(); !errors.Is(err, broken) {
		t.Fatalf("Close() error=%v, want %v", err, broken)
	}
}

// A column maximum limits the width a streamed table gives the column, as it
// does when the table is rendered in one go.
func TestStreamHonoursColumnMaxWidth(t *testing.T) {
	rows := []any{
		[]string{"1", "a rather long note here"},
		[]string{"2", "short"},
	}
	const capped = `
┌────────┬──────────┐
│ 1      │ a rather │
│        │ long     │
│        │ note     │
│        │ here     │
│ 2      │ short    │
└────────┴──────────┘
`
	t.Run("per column", func(t *testing.T) {
		out := streamRows(t, rows, tablewriter.WithConfig(
			tablewriter.NewConfigBuilder().ForColumn(1).WithMaxWidth(10).Build().Build()))
		if !visualCheck(t, "per column", out, capped) {
			t.Error(out)
		}
	})

	t.Run("row maximum", func(t *testing.T) {
		out := streamRows(t, rows, tablewriter.WithRowMaxWidth(10))
		if !visualCheck(t, "row maximum", out, capped) {
			t.Error(out)
		}
	})

	t.Run("struct tag", func(t *testing.T) {
		out := streamRows(t, []any{
			streamMaxWidthItem{1, "a rather long note here"},
			streamMaxWidthItem{2, "short"},
		})
		if !visualCheck(t, "struct tag", out, capped) {
			t.Error(out)
		}
	})

	t.Run("maximum above the content changes nothing", func(t *testing.T) {
		with := streamRows(t, rows, tablewriter.WithRowMaxWidth(60))
		without := streamRows(t, rows)
		if with != without {
			t.Errorf("a maximum wider than the content changed the table:\n%s\nwant:\n%s", with, without)
		}
	})
}

func TestStreamMaxWidth(t *testing.T) {
	headers := []string{
		"Very Long First Column Header Name",
		"Another Very Long Second Column Header",
	}
	row := []string{
		"Some long content in the first column",
		"Some long content in the second column",
	}

	assertMaxLineWidth := func(t *testing.T, out string, maxW int) {
		t.Helper()
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) == 0 {
			t.Fatal("expected non-empty rendered table")
		}
		for i, line := range lines {
			if w := twwidth.Width(line); w > maxW {
				t.Errorf("line %d width %d exceeds max width %d: %q", i, w, maxW, line)
			}
		}
	}

	t.Run("WithMaxWidth", func(t *testing.T) {
		var buf bytes.Buffer
		st := tablewriter.NewTable(&buf,
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
			tablewriter.WithMaxWidth(30),
		)
		if err := st.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header(headers)
		if err := st.Append(row); err != nil {
			t.Fatalf("Append failed: %v", err)
		}
		if err := st.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
		assertMaxLineWidth(t, buf.String(), 30)
	})

	t.Run("ConfigMaxWidth", func(t *testing.T) {
		var buf bytes.Buffer
		st := tablewriter.NewTable(&buf,
			tablewriter.WithConfig(tablewriter.Config{MaxWidth: 30}),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		)
		if err := st.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header(headers)
		if err := st.Append(row); err != nil {
			t.Fatalf("Append failed: %v", err)
		}
		if err := st.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
		assertMaxLineWidth(t, buf.String(), 30)
	})

	t.Run("WidthsGlobalPrecedenceOverMaxWidth", func(t *testing.T) {
		var buf bytes.Buffer
		st := tablewriter.NewTable(&buf,
			tablewriter.WithConfig(tablewriter.Config{
				MaxWidth: 25,
				Widths:   tw.CellWidth{Global: 40},
			}),
			tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
		)
		if err := st.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		st.Header(headers)
		if err := st.Append(row); err != nil {
			t.Fatalf("Append failed: %v", err)
		}
		if err := st.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) == 0 {
			t.Fatal("expected non-empty rendered table")
		}
		topW := twwidth.Width(lines[0])
		if topW <= 25 || topW > 40 {
			t.Errorf("expected Widths.Global(40) to take precedence over MaxWidth(25), got width %d", topW)
		}
	})
}

func TestStreamMergedFooterBottomPaddingMatchesBatch(t *testing.T) {
	cfg := tablewriter.Config{
		Footer: tw.CellConfig{
			Padding: tw.CellPadding{Global: tw.Padding{Left: " ", Right: " ", Bottom: "="}},
			Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
		},
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int]().Set(0, 5).Set(1, 5),
		},
	}

	var batchBuf bytes.Buffer
	bt := tablewriter.NewTable(&batchBuf, tablewriter.WithConfig(cfg))
	bt.Header("A", "B")
	if err := bt.Append([]string{"x", "y"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	bt.Footer("F", "F")
	if err := bt.Render(); err != nil {
		t.Fatalf("batch Render failed: %v", err)
	}

	var streamBuf bytes.Buffer
	st := tablewriter.NewTable(&streamBuf,
		tablewriter.WithConfig(cfg),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header("A", "B")
	if err := st.Append([]string{"x", "y"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	st.Footer("F", "F")
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if streamBuf.String() != batchBuf.String() {
		t.Fatalf("streaming merged footer bottom padding does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s",
			batchBuf.String(), streamBuf.String())
	}
}

// TestStreamNoHeaderASCII tests streaming table without header using ASCII symbols.
func TestStreamNoHeaderASCII(t *testing.T) {
	var buf bytes.Buffer
	st := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(tablewriter.Config{Row: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}}}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{Symbols: tw.NewSymbols(tw.StyleASCII)})),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Append([]string{"Regular", "line", "1"}) // Widths: 7+2=9, 4+2=6, 1+2=3
	st.Append([]string{"Thick", "thick", "2"})

	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	expected := `
	+-----------+--------+--------+
	| Regular   | line   | 1      |
	| Thick     | thick  | 2      |
	+-----------+--------+--------+
`
	if !visualCheck(t, "StreamNoHeaderASCII", buf.String(), expected) {
		fmt.Println(st.Debug().String())
		t.Fail()
	}
}

// TestStreamOnlyHeader tests streaming table with only a header.
func TestStreamOnlyHeader(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
	}),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"Header1", "Header2"}) // Widths: 7+2=9, 7+2=9
	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	expected := `
        ┌────────────┬────────────┐
        │  HEADER 1  │  HEADER 2  │
        └────────────┴────────────┘
`
	if !visualCheck(t, "StreamOnlyHeader", buf.String(), expected) {
		fmt.Println("--- DEBUG LOG ---")
		fmt.Println(st.Debug().String())
		t.Fail()
	}
}

// A nil row has no cells, but as the first row of a stream it set the table to
// one column and every later row lost the rest of its cells.
func TestStreamNilFirstRow(t *testing.T) {
	type product struct {
		Name  string
		Price int
	}
	tea := &product{"tea", 1}
	header := func(table *tablewriter.Table) error { table.Header("Name", "Price"); return nil }
	footer := func(table *tablewriter.Table) error { table.Footer("Total", "1"); return nil }
	row := func(row any) func(*tablewriter.Table) error {
		return func(table *tablewriter.Table) error { return table.Append(row) }
	}

	tests := []struct {
		name  string
		steps []func(*tablewriter.Table) error
		want  string
	}{
		{"nil pointer then row", []func(*tablewriter.Table) error{row((*product)(nil)), row(tea)}, `
┌────────┬────────┐
│        │        │
│ tea    │ 1      │
└────────┴────────┘
`},
		{"several nil rows then row", []func(*tablewriter.Table) error{row(nil), row((*product)(nil)), row(tea), row(nil)}, `
┌────────┬────────┐
│        │        │
│        │        │
│ tea    │ 1      │
│        │        │
└────────┴────────┘
`},
		{"nil then empty row", []func(*tablewriter.Table) error{row(nil), row([]string{}), row(tea)}, `
┌────────┬────────┐
│        │        │
│ tea    │ 1      │
└────────┴────────┘
`},
		{"nil then header", []func(*tablewriter.Table) error{row(nil), header, row(tea)}, `
┌────────┬─────────┐
│        │         │
│  NAME  │  PRICE  │
├────────┼─────────┤
│ tea    │ 1       │
└────────┴─────────┘
`},
		{"nil then footer", []func(*tablewriter.Table) error{row(nil), footer}, `
┌─────────┬────────┐
│         │        │
├─────────┼────────┤
│   Total │      1 │
└─────────┴────────┘
`},
		{"only nil", []func(*tablewriter.Table) error{row(nil)}, `
┌────────┐
│        │
└────────┘
`},
	}
	for _, tt := range tests {
		for _, strict := range []bool{false, true} {
			// A nil row after the column count is set is an error in strict mode.
			if strict && tt.name == "several nil rows then row" {
				continue
			}
			t.Run(fmt.Sprintf("%s/strict=%t", tt.name, strict), func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf,
					tablewriter.WithStreaming(tw.StreamConfig{Enable: true, StrictColumns: strict}))
				if err := table.Start(); err != nil {
					t.Fatalf("Start: %v", err)
				}
				for _, step := range tt.steps {
					if err := step(table); err != nil {
						t.Fatal(err)
					}
				}
				if err := table.Close(); err != nil {
					t.Fatalf("Close: %v", err)
				}
				visualCheck(t, tt.name, buf.String(), tt.want)
			})
		}
	}
}

// TestStreamOnlyHeaderNoHeaderLine tests streaming table with only a header and no header line.
func TestStreamOnlyHeaderNoHeaderLine(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
	}),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"Header1", "Header2"}) // Fits: 7<=9, 7<=9
	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	expected := `
		┌────────────┬────────────┐
		│  HEADER 1  │  HEADER 2  │
		└────────────┴────────────┘
`
	if !visualCheck(t, "StreamOnlyHeaderNoHeaderLine", buf.String(), expected) {
		fmt.Println("--- DEBUG LOG ---")
		fmt.Println(st.Debug().String())
		t.Fail()
	}
}

func TestStreamPartialPerColumnWidths(t *testing.T) {
	tests := []struct {
		name     string
		widths   tw.CellWidth
		header   []string
		rows     [][]string
		expected string
	}{
		{
			name:   "middle column fixed with header",
			widths: tw.CellWidth{PerColumn: tw.NewMapper[int, int]().Set(1, 10)},
			header: []string{"ID", "Desc", "Status"},
			rows:   [][]string{{"1", "alpha", "OK"}},
			expected: `
				┌────────┬──────────┬──────────┐
				│   ID   │   DESC   │  STATUS  │
				├────────┼──────────┼──────────┤
				│ 1      │ alpha    │ OK       │
				└────────┴──────────┴──────────┘
			`,
		},
		{
			name:   "first column fixed without header",
			widths: tw.CellWidth{PerColumn: tw.NewMapper[int, int]().Set(0, 6)},
			rows:   [][]string{{"A1", "beta", "READY"}},
			expected: `
				┌──────┬────────┬─────────┐
				│ A1   │ beta   │ READY   │
				└──────┴────────┴─────────┘
			`,
		},
		{
			// The global width limits the table even when every column is set in PerColumn.
			name: "global width applies with full PerColumn",
			widths: tw.CellWidth{
				Global:    20,
				PerColumn: tw.NewMapper[int, int]().Set(0, 12).Set(1, 12).Set(2, 12),
			},
			header: []string{"ID", "Desc", "Status"},
			rows:   [][]string{{"1", "alpha", "OK"}},
			expected: `
				┌──────┬─────┬─────┐
				│  ID  │ DE… │ ST… │
				├──────┼─────┼─────┤
				│ 1    │ alp │ OK  │
				│      │ ha  │     │
				└──────┴─────┴─────┘
			`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
				Stream: tw.StreamConfig{Enable: true},
				Widths: tt.widths,
			}))
			if err := st.Start(); err != nil {
				t.Fatalf("Start: %v", err)
			}
			if tt.header != nil {
				st.Header(tt.header)
			}
			for _, row := range tt.rows {
				if err := st.Append(row); err != nil {
					t.Fatalf("Append: %v", err)
				}
			}
			if err := st.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			if !visualCheck(t, "StreamPartialPerColumnWidths/"+tt.name, buf.String(), tt.expected) {
				t.Fail()
			}
		})
	}
}

func TestStreamRowMergeUsesPreparedContent(t *testing.T) {
	cfg := tablewriter.Config{
		Behavior: tw.Behavior{TrimSpace: tw.On},
		Row: tw.CellConfig{
			Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
		},
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int]().Set(0, 7).Set(1, 7).Set(2, 7),
		},
	}

	var batchBuf bytes.Buffer
	bt := tablewriter.NewTable(&batchBuf, tablewriter.WithConfig(cfg))
	bt.Header("Group", "Group", "Value")
	if err := bt.Append([]string{"Group ", "Group", "10"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	if err := bt.Append([]string{"Other", "Other ", "20"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	if err := bt.Render(); err != nil {
		t.Fatalf("batch Render failed: %v", err)
	}

	var streamBuf bytes.Buffer
	st := tablewriter.NewTable(&streamBuf,
		tablewriter.WithConfig(cfg),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header("Group", "Group", "Value")
	if err := st.Append([]string{"Group ", "Group", "10"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	if err := st.Append([]string{"Other", "Other ", "20"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if streamBuf.String() != batchBuf.String() {
		t.Fatalf("streaming row merge does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s",
			batchBuf.String(), streamBuf.String())
	}
}

func TestStreamRowPaddingAndTrimLineMatchBatch(t *testing.T) {
	cfg := tablewriter.Config{
		Behavior: tw.Behavior{TrimLine: tw.On},
		Row: tw.CellConfig{
			Padding: tw.CellPadding{Global: tw.Padding{Left: " ", Right: " ", Top: "-", Bottom: "="}},
		},
		Widths: tw.CellWidth{
			PerColumn: tw.NewMapper[int, int]().Set(0, 7),
		},
	}

	var batchBuf bytes.Buffer
	bt := tablewriter.NewTable(&batchBuf, tablewriter.WithConfig(cfg))
	if err := bt.Append([]string{"a\n\nb"}); err != nil {
		t.Fatalf("batch Append failed: %v", err)
	}
	if err := bt.Render(); err != nil {
		t.Fatalf("batch Render failed: %v", err)
	}

	var streamBuf bytes.Buffer
	st := tablewriter.NewTable(&streamBuf,
		tablewriter.WithConfig(cfg),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)
	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if err := st.Append([]string{"a\n\nb"}); err != nil {
		t.Fatalf("stream Append failed: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if streamBuf.String() != batchBuf.String() {
		t.Fatalf("streaming row padding does not match batch output:\n--- batch ---\n%s\n--- stream ---\n%s",
			batchBuf.String(), streamBuf.String())
	}
}

func TestStreamSlowOutput(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
		Row:    tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignLeft}},
	}),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}),
	)

	// Test Start()
	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	buf.Reset()

	// Test Header()
	time.Sleep(100 * time.Millisecond)
	st.Header([]string{"Event", "Timestamp"})
	lastLine := getLastContentLine(&buf)
	if !strings.Contains(lastLine, "EVENT") || !strings.Contains(lastLine, "TIMESTAMP") {
		t.Errorf("Header missing expected columns:\nGot: %q", lastLine)
	}
	buf.Reset()

	// Test Rows
	for i := 1; i <= 3; i++ {
		time.Sleep(100 * time.Millisecond)
		err = st.Append([]string{fmt.Sprintf("Row %d", i), time.Now().Format("15:04:05.000")})
		if err != nil {
			t.Fatalf("Row %d failed: %v", i, err)
		}

		// The timestamp is wider than the TIMESTAMP column, so the row wraps
		// onto a second line; look for the row in everything it printed.
		if !strings.Contains(buf.String(), fmt.Sprintf("Row %d", i)) {
			t.Errorf("Row %d content missing:\nGot: %q", i, buf.String())
		}
		buf.Reset()
	}

	err = st.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

// Widths are derived from the first data, so a stream that never receives any
// has no columns and must not draw a lone border.
func TestStreamStartCloseWithoutData(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Stream: tw.StreamConfig{Enable: true},
		Widths: tw.CellWidth{PerColumn: tw.NewMapper[int, int]().Set(0, 6).Set(1, 6)},
	}))
	if err := st.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got := buf.String(); got != "" {
		t.Errorf("expected no output, got:\n%s", got)
	}
}

func TestStreamStartPropagatesWriteErrors(t *testing.T) {
	broken := errors.New("output unavailable")
	for _, short := range []bool{false, true} {
		t.Run(fmt.Sprintf("short=%t", short), func(t *testing.T) {
			w := &failingTableWriter{failAt: 1, err: broken, short: short}
			r := &streamStartWriteRenderer{
				Renderer: renderer.NewBlueprint(),
				payload:  []byte("start\n"),
			}
			table := newStreamingTable(w, tablewriter.WithRenderer(r))
			want := broken
			if short {
				want = io.ErrShortWrite
			}

			if err := table.Start(); !errors.Is(err, want) {
				t.Fatalf("Start() error=%v, want %v", err, want)
			}
			if w.calls != w.failAt {
				t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
			}
			// A failed Start does not leave an active stream behind.
			if err := table.Close(); err != nil {
				t.Fatalf("Close() after failed Start: %v", err)
			}
			if w.calls != w.failAt {
				t.Fatalf("Close() after failed Start wrote to destination: calls=%d", w.calls)
			}

			// Each Start must use fresh error state and retain the caller's writer.
			w.failAt = 0
			w.Buffer.Reset()
			if err := table.Start(); err != nil {
				t.Fatalf("retry Start: %v", err)
			}
			if err := table.Append([]string{"test"}); err != nil {
				t.Fatalf("retry Append: %v", err)
			}
			if err := table.Close(); err != nil {
				t.Fatalf("retry Close: %v", err)
			}
			if w.Len() == 0 {
				t.Fatal("retry produced no output")
			}
		})
	}
}

func TestStreamTableDefault(t *testing.T) {
	var buf bytes.Buffer

	t.Run("disabled", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: false}))

		// err := table.Start()
		// if err != nil {
		//	t.Fatalf("Start failed: %v", err)
		//}

		table.Header([]string{"Name", "Age", "City"})
		table.Append([]string{"Alice", "25", "New York"})
		table.Append([]string{"Bob", "30", "Boston"})

		// err = table.Close()
		// if err != nil {
		//	t.Fatalf("End failed: %v", err)
		//}

		table.Render()
		expected := `
	┌───────┬─────┬──────────┐
	│ NAME  │ AGE │   CITY   │
	├───────┼─────┼──────────┤
	│ Alice │ 25  │ New York │
	│ Bob   │ 30  │ Boston   │
	└───────┴─────┴──────────┘
`
		debug := visualCheck(t, "TestStreamTableDefault", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})

	t.Run("enabled", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}), tablewriter.WithDebug(false))

		err := table.Start()
		if err != nil {
			t.Fatalf("Start failed: %v", err)
		}

		table.Header([]string{"Name", "Age", "City"})
		table.Append([]string{"Alice", "25", "New York"})
		table.Append([]string{"Bob", "30", "Boston"})

		err = table.Close()
		if err != nil {
			t.Fatalf("End failed: %v", err)
		}

		expected := `
		┌────────┬────────┬────────┐
		│  NAME  │  AGE   │  CITY  │
		├────────┼────────┼────────┤
		│ Alice  │ 25     │ New    │
		│        │        │ York   │
		│ Bob    │ 30     │ Boston │
		└────────┴────────┴────────┘
`
		debug := visualCheck(t, "BasicTableRendering", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})
}

// TestStreamTruncation tests streaming table with long content truncation.
func TestStreamTruncation(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf,
		tablewriter.WithConfig(
			tablewriter.Config{
				Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
				Row: tw.CellConfig{
					Alignment: tw.CellAlignment{
						Global: tw.AlignLeft,
					},
					Formatting:   tw.CellFormatting{AutoWrap: tw.WrapTruncate},
					ColMaxWidths: tw.CellWidth{Global: 13},
				},
				Stream: tw.StreamConfig{
					Enable: true,
				},
				Widths: tw.CellWidth{
					PerColumn: map[int]int{0: 4, 1: 15, 2: 8},
				},
			}))

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"ID", "Description", "Status"})                     // Fits: 2<=4, 11<=15, 6<=8
	st.Append([]string{"1", "This description is quite long", "OK"})       // Truncates: 1<=4, 30>15 -> "This descript…", 2<=8
	st.Append([]string{"2", "Short desc", "DONE"})                         // Fits: 1<=4, 10<=15, 4<=8
	st.Append([]string{"3", "Another long one needing truncation", "ERR"}) // Truncates: 1<=4, 35>15 -> "Another long …", 3<=8
	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	// Widths: [4, 15, 8]
	expected := `
        ┌────┬───────────────┬────────┐
        │ ID │  DESCRIPTION  │ STATUS │
        ├────┼───────────────┼────────┤
        │ 1  │ This descrip… │ OK     │
        │ 2  │ Short desc    │ DONE   │
        │ 3  │ Another long… │ ERR    │
        └────┴───────────────┴────────┘
`
	if !visualCheck(t, "StreamTruncation", buf.String(), expected) {
		fmt.Println("--- DEBUG LOG ---")
		fmt.Println(st.Debug().String())
		t.Fail()
	}
}

// TestStreamWithFooterAlign tests streaming table with footer and custom alignments.
func TestStreamWithFooterAlign(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Alignment: tw.CellAlignment{Global: tw.AlignCenter}},
		Row: tw.CellConfig{
			Alignment: tw.CellAlignment{
				Global:    tw.AlignLeft,
				PerColumn: []tw.Align{tw.AlignLeft, tw.AlignCenter, tw.AlignRight},
			},
		},
		Footer: tw.CellConfig{
			Alignment: tw.CellAlignment{
				Global:    tw.AlignRight,
				PerColumn: []tw.Align{tw.AlignLeft, tw.AlignCenter, tw.AlignRight},
			},
		},
	}),
		tablewriter.WithDebug(false),
		tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))

	err := st.Start()
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"Item", "Qty", "Price"})   // Widths: 4+2=6, 3+2=5, 5+2=7
	st.Append([]string{"Item 1", "2", "1000.00"}) // Needs: 6+2=8, 1+2=3, 7+2=9
	st.Append([]string{"Item 2", "10", "25.50"})  // Needs: 6+2=8, 2+2=4, 5+2=7
	st.Footer([]string{"", "Total", "1025.50"})   // Needs: 0+2=2, 5+2=7, 7+2=9
	err = st.Close()
	if err != nil {
		t.Fatalf("End failed: %v", err)
	}

	// Max widths: [8, 7, 9]
	expected := `
		┌────────┬────────┬─────────┐
		│  ITEM  │  QTY   │  PRICE  │
		├────────┼────────┼─────────┤
		│ Item 1 │   2    │ 1000.00 │
		│ Item 2 │   10   │   25.50 │
		├────────┼────────┼─────────┤
		│        │ Total  │ 1025.50 │
		└────────┴────────┴─────────┘
`
	if !visualCheck(t, "StreamWithFooterAlign", buf.String(), expected) {
		fmt.Println("--- DEBUG LOG ---")
		fmt.Println(st.Debug().String())
		t.Fail()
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

func TestStreamWriteErrorBeforeCloseError(t *testing.T) {
	writeErr := errors.New("write failed")
	closeErr := errors.New("close failed")
	for _, failWrite := range []bool{false, true} {
		t.Run(fmt.Sprintf("failWrite=%t", failWrite), func(t *testing.T) {
			w := &failingTableWriter{err: writeErr}
			r := closeErrorRenderer{Renderer: renderer.NewBlueprint(), err: closeErr}
			table := newStreamingTable(w, tablewriter.WithRenderer(r))
			if err := table.Start(); err != nil {
				t.Fatalf("Start: %v", err)
			}
			if err := table.Append([]string{"test"}); err != nil {
				t.Fatalf("Append: %v", err)
			}

			want := closeErr
			if failWrite {
				w.failAt = w.calls + 1
				want = writeErr
			}
			if err := table.Close(); !errors.Is(err, want) {
				t.Fatalf("Close() error=%v, want %v", err, want)
			}
		})
	}
}
