package tests

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

type failingTableWriter struct {
	bytes.Buffer
	failAt int
	calls  int
	err    error
	short  bool
}

func (w *failingTableWriter) Total() int { return w.Len() }

func (w *failingTableWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.failAt > 0 && w.calls >= w.failAt {
		if w.short {
			return len(p) - 1, nil
		}
		return 0, w.err
	}
	return w.Buffer.Write(p)
}

// A cleanup error must not hide an earlier failure to write the table.
type closeErrorRenderer struct {
	tw.Renderer
	err error
}

func (r closeErrorRenderer) Close() error {
	_ = r.Renderer.Close()
	return r.err
}

// A table that has only a footer draws its own top border. When the footer
// starts with a horizontal merge, the border still has to branch where the
// footer's remaining columns begin, exactly as the bottom border does.
func TestFooterOnlyMergedTopBorder(t *testing.T) {
	cases := []struct {
		name   string
		footer []string
		top    string
		bottom string
	}{
		{"merge at the start", []string{"a", "a", "c"}, "┌───────┬───┐", "└───────┴───┘"},
		{"merge at the end", []string{"a", "c", "c"}, "┌───┬───────┐", "└───┴───────┘"},
		{"merge in the middle", []string{"x", "a", "a", "c"}, "┌───┬───────┬───┐", "└───┴───────┴───┘"},
		{"two merges", []string{"a", "a", "c", "c"}, "┌───────┬───────┐", "└───────┴───────┘"},
		{"everything merged", []string{"a", "a", "a"}, "┌───────────┐", "└───────────┘"},
		{"nothing merged", []string{"a", "b", "c"}, "┌───┬───┬───┐", "└───┴───┴───┘"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithFooterMergeMode(tw.MergeHorizontal))
			table.Footer(tc.footer)
			if err := table.Render(); err != nil {
				t.Fatalf("Render: %v", err)
			}
			lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
			if len(lines) != 3 {
				t.Fatalf("expected 3 lines, got %d:\n%s", len(lines), buf.String())
			}
			if lines[0] != tc.top {
				t.Errorf("top border = %q, want %q\n%s", lines[0], tc.top, buf.String())
			}
			if lines[2] != tc.bottom {
				t.Errorf("bottom border = %q, want %q\n%s", lines[2], tc.bottom, buf.String())
			}
		})
	}
}

// Regression Test
// Without rows, one line must separate the header from the footer.
func TestLineBetweenHeaderAndFooterWithoutRows(t *testing.T) {
	t.Run("plain", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		table.Header([]string{"Item", "Price"})
		table.Footer([]string{"Total", "0"})
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}

		expected := `
	┌───────┬───────┐
	│ ITEM  │ PRICE │
	├───────┼───────┤
	│ Total │     0 │
	└───────┴───────┘
`
		if !visualCheck(t, "LineBetweenHeaderAndFooter", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("merged cells", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
			tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
		)
		table.Header([]string{"Item", "Item", "Price"})
		table.Footer([]string{"", "Total", "0"})
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}

		expected := `
	┌──────────────┬───────┐
	│     ITEM     │ PRICE │
	├──────────────┼───────┤
	│        Total │     0 │
	└──────────────┴───────┘
`
		if !visualCheck(t, "LineBetweenMergedHeaderAndFooter", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("header line disabled", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithRendition(tw.Rendition{
			Settings: tw.Settings{Lines: tw.Lines{ShowHeaderLine: tw.Off}},
		}))
		table.Header([]string{"Item", "Price"})
		table.Footer([]string{"Total", "0"})
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}

		expected := `
	┌───────┬───────┐
	│ ITEM  │ PRICE │
	├───────┼───────┤
	│ Total │     0 │
	└───────┴───────┘
`
		if !visualCheck(t, "LineBetweenHeaderAndFooterHeaderLineOff", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("streaming with the footer set first", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
		if err := table.Start(); err != nil {
			t.Fatalf("Start failed: %v", err)
		}
		table.Footer([]string{"Total", "0"})
		table.Header([]string{"Item", "Price"})
		if err := table.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}

		expected := `
	┌─────────┬────────┐
	│  ITEM   │ PRICE  │
	├─────────┼────────┤
	│   Total │      0 │
	└─────────┴────────┘
`
		if !visualCheck(t, "StreamLineBetweenHeaderAndFooter", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}

// Regression Test
// A padding string wider than one cell must not push aligned text out of the cell.
func TestMultiCharacterPaddingKeepsAlignedContent(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithPadding(tw.Padding{Left: "..", Right: ".."}),
		tablewriter.WithRowAlignment(tw.AlignRight),
	)
	table.Append([]string{"Apples", "3000"})
	table.Append([]string{"Fig", "26"})
	table.Footer([]string{"Total", "3026"})
	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	expected := `
	┌──────────┬────────┐
	│..Apples..│..3000..│
	│.....Fig..│....26..│
	├──────────┼────────┤
	│...Total..│..3026..│
	└──────────┴────────┘
`
	if !visualCheck(t, "MultiCharacterPaddingKeepsAlignedContent", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// / Regression Test
// https://github.com/olekukonko/tablewriter/pull/335
func TestPR335AutoFormatWrapBreakPreservesContentAtGlobalWidth20(t *testing.T) {
	var buf bytes.Buffer
	st := createStreamTable(t, &buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tw.WrapBreak, AutoFormat: tw.On}},
		Stream: tw.StreamConfig{Enable: true},
		Widths: tw.CellWidth{Global: 20},
	}), tablewriter.WithDebug(false))

	if err := st.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	st.Header([]string{"x", "fooBarBazQux"})
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	for _, line := range strings.Split(buf.String(), "\n") {
		if width := twwidth.Width(line); width > 20 {
			t.Errorf("rendered line is %d columns wide, exceeding the configured width of 20: %q", width, line)
		}
	}

	var secondColumn strings.Builder
	for _, line := range strings.Split(buf.String(), "\n") {
		if !strings.Contains(line, "│") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "│"), "│")
		if len(cells) < 2 {
			continue
		}
		secondColumn.WriteString(strings.TrimSpace(cells[1]))
	}
	got := strings.NewReplacer(" ", "", tw.CharBreak, "").Replace(secondColumn.String())
	if got != "FOOBARBAZQUX" {
		t.Fatalf("formatted content was not preserved: got %q; table:\n%s", got, buf.String())
	}
}

func TestRenderPropagatesCounterErrors(t *testing.T) {
	broken := errors.New("counter failed")
	for _, short := range []bool{false, true} {
		counter := &failingTableWriter{failAt: 1, err: broken, short: short}
		table := tablewriter.NewTable(io.Discard, tablewriter.WithCounters(counter))
		table.Header("name")
		if err := table.Append("test"); err != nil {
			t.Fatal(err)
		}
		want := broken
		if short {
			want = io.ErrShortWrite
		}
		if err := table.Render(); !errors.Is(err, want) {
			t.Errorf("Render() error=%v, want %v", err, want)
		}
		if counter.calls != 1 {
			t.Errorf("counter called %d times, want stop at first failure", counter.calls)
		}
	}
}

func TestRenderPropagatesWriteErrors(t *testing.T) {
	broken := errors.New("output unavailable")
	for _, kind := range []string{"blueprint", "markdown", "html", "svg"} {
		for _, caption := range []tw.Spot{tw.SpotNone, tw.SpotTopLeft, tw.SpotBottomLeft} {
			for _, short := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/caption=%d/short=%t", kind, caption, short), func(t *testing.T) {
					w := &failingTableWriter{failAt: 2, err: broken, short: short}
					var opts []tablewriter.Option
					switch kind {
					case "markdown":
						opts = append(opts, tablewriter.WithRenderer(renderer.NewMarkdown()))
					case "html":
						opts = append(opts, tablewriter.WithRenderer(renderer.NewHTML()))
					case "svg":
						opts = append(opts, tablewriter.WithRenderer(renderer.NewSVG()))
					}
					table := tablewriter.NewTable(w, opts...)
					table.Header("name")
					if err := table.Append("test"); err != nil {
						t.Fatal(err)
					}
					if caption != tw.SpotNone {
						table.Caption(tw.Caption{Text: "caption", Spot: caption})
					}
					// SVG emits its complete document in one write.
					if kind == "svg" {
						w.failAt = 1
					}
					want := broken
					if short {
						want = io.ErrShortWrite
					}
					if err := table.Render(); !errors.Is(err, want) {
						t.Fatalf("Render() error=%v, want %v", err, want)
					}
					if w.calls != w.failAt {
						t.Fatalf("writer called %d times, want stop at %d", w.calls, w.failAt)
					}
					// Each Render must use a fresh error state and retain the caller's writer.
					w.failAt = 0
					w.Buffer.Reset()
					if err := table.Render(); err != nil {
						t.Fatalf("retry Render: %v", err)
					}
					if w.Len() == 0 {
						t.Fatal("retry produced no output")
					}
				})
			}
		}
	}
}

func TestRenderWriteErrorBeforeCloseError(t *testing.T) {
	writeErr := errors.New("write failed")
	closeErr := errors.New("close failed")
	for _, failAt := range []int{0, 1} {
		w := &failingTableWriter{failAt: failAt, err: writeErr}
		r := closeErrorRenderer{Renderer: renderer.NewBlueprint(), err: closeErr}
		table := tablewriter.NewTable(w, tablewriter.WithRenderer(r))
		table.Header("name")
		if err := table.Append("test"); err != nil {
			t.Fatal(err)
		}
		want := closeErr
		if failAt > 0 {
			want = writeErr
		}
		if err := table.Render(); !errors.Is(err, want) {
			t.Errorf("Render error=%v, want %v", err, want)
		}
	}
}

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

// Regression Test
// A table with rows and a footer but no header must keep its top border.
func TestTopBorderWithFooterAndNoHeader(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Append([]string{"Apples", "3"})
	table.Append([]string{"Pears", "4"})
	table.Footer([]string{"Total", "7"})
	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	expected := `
	┌────────┬───┐
	│ Apples │ 3 │
	│ Pears  │ 4 │
	├────────┼───┤
	│  Total │ 7 │
	└────────┴───┘
`
	if !visualCheck(t, "TopBorderWithFooterAndNoHeader", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

// Regression Test
// A table with only a footer must keep its top border.
func TestTopBorderWithFooterOnly(t *testing.T) {
	t.Run("plain", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		table.Footer([]string{"Total", "7"})
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}

		expected := `
	┌───────┬───┐
	│ Total │ 7 │
	└───────┴───┘
`
		if !visualCheck(t, "TopBorderWithFooterOnly", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("multi-line footer", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		table.Footer([]string{"Total\nitems", "7"})
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}

		expected := `
	┌───────┬───┐
	│ Total │ 7 │
	│ items │   │
	└───────┴───┘
`
		if !visualCheck(t, "TopBorderWithMultiLineFooterOnly", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("top border disabled", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithRendition(tw.Rendition{
			Borders: tw.Border{Top: tw.Off},
		}))
		table.Footer([]string{"Total", "7"})
		if err := table.Render(); err != nil {
			t.Fatalf("Render failed: %v", err)
		}

		expected := `
	│ Total │ 7 │
	└───────┴───┘
`
		if !visualCheck(t, "TopBorderDisabledWithFooterOnly", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}

// Regression Test
// The top border must have a junction where a merged header cell ends.
func TestTopBorderWithMergedHeader(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithHeaderMergeMode(tw.MergeHorizontal))
	table.Header([]string{"ID", "Name", "Name", "Age"})
	table.Append([]string{"1", "Ann", "Lee", "31"})
	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	expected := `
	┌────┬─────────────┬─────┐
	│ ID │    NAME     │ AGE │
	├────┼──────┬──────┼─────┤
	│ 1  │ Ann  │ Lee  │ 31  │
	└────┴──────┴──────┴─────┘
`
	if !visualCheck(t, "TopBorderWithMergedHeader", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestWrapBreakAndNewlinesKeepHyperlinksInsideCells(t *testing.T) {
	for _, tt := range []struct {
		name     string
		wrap     int
		maxWidth int
		term     string
		text     string
		pieces   []string
	}{
		{"WrapBreak ST", tw.WrapBreak, 20, "\x1b\\", "ABCDEFGHIJKLMNOPQRST", []string{"ABCDEFG↩", "HIJKLMN↩", "OPQRST"}},
		{"WrapBreak BEL", tw.WrapBreak, 20, "\x07", "ABCDEFGHIJKLMNOPQRST", []string{"ABCDEFG↩", "HIJKLMN↩", "OPQRST"}},
		{"explicit newlines", tw.WrapNormal, 0, "\x1b\\", "alpha beta\ngamma delta", []string{"alpha beta", "gamma delta"}},
		{"explicit newlines WrapNone", tw.WrapNone, 0, "\x07", "alpha beta\ngamma delta", []string{"alpha beta", "gamma delta"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			open := "\x1b]8;id=7;https://example.com" + tt.term
			end := "\x1b]8;;" + tt.term
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
				MaxWidth: tt.maxWidth,
				Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tt.wrap}},
			}))
			if err := table.Append([]string{open + tt.text + end, "plain"}); err != nil {
				t.Fatal(err)
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			out := buf.String()
			for i, line := range strings.Split(out, "\n") {
				if strings.Count(line, open) != strings.Count(line, end) {
					t.Errorf("line %d has unbalanced OSC 8 link: %q", i, line)
				}
			}
			for _, piece := range tt.pieces {
				if !strings.Contains(out, open+piece+end) {
					t.Errorf("expected link around %q only: %q", piece, out)
				}
			}
		})
	}
}

// Regression Test
// WrapBreak must keep blank lines, as the other wrap modes do. Without them the
// lines of a cell no longer match the cell next to it, and empty rows are lost.
func TestWrapBreakKeepsBlankLines(t *testing.T) {
	expected := `
	┌──────┬───────┐
	│ STEP │ NOTE  │
	├──────┼───────┤
	│ 1    │ first │
	│ 2    │       │
	│ 3    │ third │
	│      │       │
	│ 4    │ last  │
	└──────┴───────┘
`
	for _, tt := range []struct {
		name string
		wrap int
	}{
		{"WrapNormal", tw.WrapNormal},
		{"WrapBreak", tw.WrapBreak},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithRowAutoWrap(tt.wrap), tablewriter.WithRowMaxWidth(12))
			table.Header([]string{"Step", "Note"})
			for _, row := range [][]string{{"1\n2\n3", "first\n\nthird"}, {"", ""}, {"4", "last"}} {
				if err := table.Append(row); err != nil {
					t.Fatal(err)
				}
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			if !visualCheck(t, tt.name+"KeepsBlankLines", buf.String(), expected) {
				t.Error(table.Debug())
			}
		})
	}
}

func TestWrapBreakKeepsGraphemes(t *testing.T) {
	for _, cluster := range []string{"👨‍👩‍👧‍👦", "👍🏽", "🇮🇳", "e\u0301"} {
		for _, width := range []int{3, 4} {
			t.Run(fmt.Sprintf("%s/width%d", cluster, width), func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf, tablewriter.WithRowAutoWrap(tw.WrapBreak), tablewriter.WithRowMaxWidth(width))
				if err := table.Append([]string{cluster + "abc"}); err != nil {
					t.Fatal(err)
				}
				if err := table.Render(); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(buf.String(), cluster) {
					t.Fatalf("grapheme %q was split; table:\n%s", cluster, buf.String())
				}
			})
		}
	}
}

// Regression Test
// #380 balanced SGR only when WrapNormal split a single word wider than the
// column. Word-boundary wraps, WrapBreak, and explicit newlines inside a
// colour span were left unbalanced, so the colour bled into the padding and
// neighbouring cells, and continuation lines lost it.
func TestWrapNormalAndBreakKeepSGRBalanced(t *testing.T) {
	const (
		open  = "\x1b[31m"
		reset = "\x1b[0m"
	)
	for _, tt := range []struct {
		name     string
		wrap     int
		maxWidth int
		content  string
		pieces   []string
	}{
		{
			"WrapNormal word boundary",
			tw.WrapNormal,
			12,
			open + "first second third" + reset + " tail",
			[]string{"first", "second", "third"},
		},
		{
			"WrapBreak long word",
			tw.WrapBreak,
			12,
			open + "ABCDEFGHIJKLMNOPQRST" + reset,
			[]string{"ABCDEFG", "HIJKLMN", "OPQRST"},
		},
		{
			"explicit newlines",
			tw.WrapNormal,
			0,
			open + "alpha beta\ngamma delta\nepsilon zeta" + reset,
			[]string{"alpha", "gamma", "epsilon"},
		},
		{
			"explicit newlines without wrapping",
			tw.WrapNone,
			0,
			open + "alpha beta\ngamma delta\nepsilon zeta" + reset,
			[]string{"alpha", "gamma", "epsilon"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithConfig(tablewriter.Config{
					MaxWidth: tt.maxWidth,
					Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tt.wrap}},
				}),
			)
			if err := table.Append([]string{tt.content}); err != nil {
				t.Fatal(err)
			}
			if err := table.Render(); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			out := buf.String()
			for i, line := range strings.Split(out, "\n") {
				if strings.Count(line, open) != strings.Count(line, reset) {
					t.Errorf("line %d has unbalanced SGR sequences: %q", i, line)
				}
			}
			// Every wrapped piece must keep the colour.
			for _, want := range tt.pieces {
				if !strings.Contains(out, open+want) {
					t.Errorf("piece %q lost the red SGR sequence: %q", want, out)
				}
			}
		})
	}
}

func TestWrapNormalKeepsHyperlinksInsideCells(t *testing.T) {
	for _, tt := range []struct {
		name, term, text string
		pieces, tail     []string
	}{
		{"long word", "\x1b\\", "ABCDEFGHIJKLMNOPQRST", []string{"ABCDEFGH", "IJKLMNOP", "QRST"}, nil},
		{"between words", "\x07", "abcde fghij klmno", []string{"abcde", "fghij", "klmno"}, nil},
		{"closed at break", "\x1b\\", "ABCDEFGH", []string{"ABCDEFGH"}, []string{"IJKLMNOP", "QRST"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			open := "\x1b]8;id=42;https://example.com/a;b" + tt.term
			end := "\x1b]8;;" + tt.term
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
				MaxWidth: 12,
				Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal}},
			}))
			if err := table.Append([]string{open + tt.text + end + strings.Join(tt.tail, "")}); err != nil {
				t.Fatal(err)
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			out := buf.String()
			if strings.Count(out, open) != len(tt.pieces) || strings.Count(out, end) != len(tt.pieces) {
				t.Errorf("unexpected hyperlink count: %q", out)
			}
			for _, piece := range tt.pieces {
				if !strings.Contains(out, open+piece+end) {
					t.Errorf("expected a link around %q only: %q", piece, out)
				}
			}
			if len(tt.tail) > 0 {
				_, tail, _ := strings.Cut(out, end)
				if strings.Contains(tail, "\x1b]8;") {
					t.Errorf("hyperlink reopened after the original close: %q", tail)
				}
				for _, piece := range tt.tail {
					if !strings.Contains(tail, piece) {
						t.Errorf("missing plain text %q after the link: %q", piece, tail)
					}
				}
			}
		})
	}
}

// Regression Test
// The last word of a cell that ends in a multi-byte character followed by
// spaces. The byte index of the last non-space rune points at its first byte,
// so the content of the cell was cut inside that rune and the spaces were read
// from the rest of it. The broken tail reached the wrapper as part of the last
// word, the word no longer fitted the column, and the renderer dropped it: the
// cell "aaa あ " was rendered as "aaa".
func TestWrapNormalKeepsMultiByteLastRuneBeforeTrailingSpaces(t *testing.T) {
	const columnWidth = 7
	for _, tc := range []struct {
		name string
		cell string
	}{
		{"three byte rune and one trailing space", "aaa \u3042 "},
		{"three byte rune and two trailing spaces", "aaa \u3042  "},
		{"four byte rune and one trailing space", "aaa \U0001F600 "},
		{"two byte rune and two trailing spaces", "caf\u00e9  "},
		{"two wide runes and two trailing spaces", "\u3042\u3042  "},
		{"rune only and one trailing space", "\u3042 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			columnWidths := tw.NewMapper[int, int]()
			columnWidths.Set(0, columnWidth)

			table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
				Behavior: tw.Behavior{TrimSpace: tw.Off, TrimTab: tw.On},
				Widths:   tw.CellWidth{PerColumn: columnWidths},
				Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal}},
			}))
			table.Header([]string{"col"})
			table.Append([]string{tc.cell})

			if err := table.Render(); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			rendered := buf.String()
			if !utf8.ValidString(rendered) {
				t.Errorf("the output is not valid UTF-8: %q", rendered)
			}

			// Every rune of the cell is preserved, whole. The wrap may break
			// the line between two words and the trailing spaces may be
			// trimmed, so each word of the cell is looked for on its own: a
			// broken rune would not be found as part of any word.
			content := strings.TrimRight(tc.cell, " ")
			for _, word := range strings.Fields(content) {
				if !strings.Contains(rendered, word) {
					t.Errorf("the word %q did not reach the output whole; table:\n%s", word, rendered)
				}
			}

			// The data of the table is the row after the header separator, and
			// it holds one line per wrapped line of the cell.
			lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")
			rows := lines[3 : len(lines)-1]
			if len(rows) < 2 && twwidth.Width(content) > columnWidth {
				t.Errorf("the cell %q is wider than the column %d but was not wrapped; table:\n%s", content, columnWidth, rendered)
			}
			for i, row := range rows {
				for _, r := range content {
					if !strings.ContainsRune(row, r) && !strings.ContainsRune(strings.Join(rows, ""), r) {
						t.Errorf("the rune %q is not in the data of the table; table:\n%s", r, rendered)
					}
				}
				if got := twwidth.Width(row); got != twwidth.Width(lines[0]) {
					t.Errorf("row line %d is %d columns wide, want %d; table:\n%s", i+1, got, twwidth.Width(lines[0]), rendered)
				}
			}

			// The wrapped content stays inside the column, so every line of
			// the table is as wide as the top border.
			border := twwidth.Width(lines[0])
			if border > columnWidth+4 {
				t.Errorf("the table is %d columns wide, above %d; table:\n%s", border, columnWidth+4, rendered)
			}
			for i, line := range lines {
				if got := twwidth.Width(line); got != border {
					t.Errorf("line %d is %d columns wide, want %d; table:\n%s", i+1, got, border, rendered)
				}
			}
		})
	}
}

// Regression Test
// With TrimSpace off the row wrapper preserves the spaces around the words, so
// the cell goes through twwarp.WrapStringWithSpaces. That function measured the
// last word on a rune cut in two, so a cell ending in a multi-byte character
// was wrapped to a line wider than the column and the renderer dropped the word.
func TestWrapNormalKeepsMultiByteLastWord(t *testing.T) {
	var buf bytes.Buffer
	columnWidths := tw.NewMapper[int, int]()
	columnWidths.Set(0, 7)

	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Behavior: tw.Behavior{TrimSpace: tw.Off, TrimTab: tw.On},
		Widths:   tw.CellWidth{PerColumn: columnWidths},
		Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal}},
	}))
	table.Header([]string{"col"})
	table.Append([]string{"aaa あ"})

	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	rendered := buf.String()
	if !strings.Contains(rendered, "あ") {
		t.Fatalf("the last word of the cell did not reach the output; table:\n%s", rendered)
	}

	lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")
	want := twwidth.Width(lines[0])
	for i, line := range lines[1:] {
		if got := twwidth.Width(line); got != want {
			t.Errorf("line %d is %d columns wide, want %d; table:\n%s", i+1, got, want, rendered)
		}
	}
}

// Regression Test: leading spaces under TrimSpace=Off must count toward the
// column width budget so trailing words are not truncated by the renderer.
func TestWrapNormalIndentedCellFitsColumn(t *testing.T) {
	var buf bytes.Buffer
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 12)
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Behavior: tw.Behavior{TrimSpace: tw.Off, TrimTab: tw.On},
		Widths:   tw.CellWidth{PerColumn: widths},
		Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal}},
	}))
	table.Header("Item")
	table.Append("    hello world foo bar")
	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	for _, word := range []string{"hello", "world", "foo", "bar"} {
		if !strings.Contains(buf.String(), word) {
			t.Fatalf("word %q was lost in rendered table:\n%s", word, buf.String())
		}
	}
}

// Regression Test
// splitLongWords (used by WrapNormal when a word is wider than the column)
// broke a coloured word into pieces that each lacked either the SGR open or
// its reset: the colour bled over the padding and the border until the reset
// arrived on a later line, and the middle pieces lost the colour. Every line
// of a split coloured word must carry balanced SGR sequences.
func TestWrapNormalSplitColoredWordStaysBalanced(t *testing.T) {
	const (
		open  = "\x1b[31m"
		reset = "\x1b[0m"
	)
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(tablewriter.Config{
			MaxWidth: 12,
			Row: tw.CellConfig{
				Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal},
			},
		}),
	)
	table.Append([]string{open + "ABCDEFGHIJKLMNOPQRST" + reset})
	if err := table.Render(); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	out := buf.String()
	for i, line := range strings.Split(out, "\n") {
		if strings.Count(line, open) != strings.Count(line, reset) {
			t.Errorf("line %d has unbalanced SGR sequences: %q", i, line)
		}
	}
	// every piece must keep the colour: its own line carries the red open
	// sequence directly before the piece
	for _, want := range []string{"ABCDEFGH", "IJKLMNOP", "QRST"} {
		if !strings.Contains(out, open+want) {
			t.Errorf("piece %q lost the red SGR sequence: %q", want, out)
		}
	}
	// every letter of the word must survive the split
	stripped := ansiColorRegex.ReplaceAllString(out, "")
	for _, want := range []string{"ABCDEFGH", "IJKLMNOP", "QRST"} {
		if !strings.Contains(stripped, want) {
			t.Errorf("output is missing %q: %q", want, stripped)
		}
	}
}

func TestWrapNormalPreservesLongNumbersWithNoBreakSpaces(t *testing.T) {
	for _, space := range []rune{'\u00a0', '\u2007', '\u202f'} {
		t.Run(fmt.Sprintf("%U", space), func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithMaxWidth(10), tablewriter.WithRowAutoWrap(tw.WrapNormal))
			integer := "12" + string(space) + "345"
			if err := table.Append([]string{integer + ".67"}); err != nil {
				t.Fatal(err)
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}

			// Six columns of content fit between the borders and padding.
			want := "┌────────┐\n│ " + integer + " │\n│ .67    │\n└────────┘\n"
			if got := buf.String(); got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// Regression Test
// twwarp.WrapString widens its limit to the longest word, so a word wider than
// a fixed column made WrapNormal build lines wider than the column, and the
// renderer cut the end of those lines off. Words that do not fit must be split
// instead, so every character of the cell reaches the output.
func TestWrapNormalSplitsWordsWiderThanColumn(t *testing.T) {
	const content = "a very long description text that wraps"
	columnWidths := tw.NewMapper[int, int]()
	columnWidths.Set(1, 10)

	configs := map[string]tablewriter.Option{
		"MaxWidth":      tablewriter.WithMaxWidth(20),
		"Widths.Global": tablewriter.WithConfig(tablewriter.Config{Widths: tw.CellWidth{Global: 20}}),
		"Widths.Column": tablewriter.WithConfig(tablewriter.Config{Widths: tw.CellWidth{PerColumn: columnWidths}}),
		"TrimSpaceOff": tablewriter.WithConfig(tablewriter.Config{
			Behavior: tw.Behavior{TrimSpace: tw.Off, TrimTab: tw.On},
			Widths:   tw.CellWidth{PerColumn: columnWidths},
		}),
	}
	for name, opt := range configs {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, opt)
			table.Append([]string{"alpha", content})
			if err := table.Render(); err != nil {
				t.Fatalf("Render failed: %v", err)
			}

			var second strings.Builder
			for _, line := range strings.Split(buf.String(), "\n") {
				if width := twwidth.Width(line); width > 20 {
					t.Errorf("rendered line is %d columns wide, exceeding 20: %q", width, line)
				}
				cells := strings.Split(strings.Trim(line, "│"), "│")
				if len(cells) < 2 {
					continue
				}
				second.WriteString(strings.TrimSpace(cells[1]))
			}
			want := strings.ReplaceAll(content, " ", "")
			if got := strings.ReplaceAll(second.String(), " ", ""); got != want {
				t.Fatalf("cell content was lost: got %q, want %q; table:\n%s", got, want, buf.String())
			}
		})
	}
}

// Regression Test
// A short word before a word of more than 46340 columns made Render run forever
// in twwarp.WrapWords when the table had a max width.
func TestWrapNormalVeryLongWord(t *testing.T) {
	const length = 50000
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithMaxWidth(80))
	if err := table.Append([]string{"1", "token: " + strings.Repeat("x", length)}); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- table.Render() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Render failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Render did not return")
	}

	out := buf.String()
	if !strings.Contains(out, "token:") {
		t.Error("the short word did not reach the output")
	}
	if got := strings.Count(out, "x"); got != length {
		t.Errorf("got %d characters of the long word, want %d", got, length)
	}
	for i, line := range strings.Split(out, "\n") {
		if width := twwidth.Width(line); width > 80 {
			t.Fatalf("line %d is %d columns wide, exceeding 80", i+1, width)
		}
	}
}

// Regression Test
// twwidth.Truncate counts the suffix in its width budget, so WrapTruncate
// must not take the ellipsis off the budget a second time: a truncated cell
// has to fill the column's max width instead of leaving a cell empty.
func TestWrapTruncateFillsColumnMaxWidth(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRowAutoWrap(tw.WrapTruncate),
		tablewriter.WithRowMaxWidth(10),
	)
	table.Append([]string{"abcdefghijklmnop", "x"})
	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	expected := `
	┌──────────┬───┐
	│ abcdefg… │ x │
	└──────────┴───┘
`
	visualCheck(t, "WrapTruncateFillsColumnMaxWidth", buf.String(), expected)
}

func TestWrapNormalKeepsTextJoinedByNoBreakSpaces(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithMaxWidth(12))
	table.Append("distance\u00a0100\u00a0km")
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	want := "┌──────────┐\n" +
		"│ distance │\n" +
		"│ \u00a0100\u00a0km  │\n" +
		"└──────────┘\n"
	if got := buf.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Regression Test
// With TrimSpace off the leading spaces of a cell are repeated on every wrapped
// line, so a long word has to be split to the width left beside them. It was
// split to the full column width and the renderer cut off the rest.
func TestWrapNormalIndentedLongWordFitsColumn(t *testing.T) {
	for _, stream := range []bool{false, true} {
		var buf bytes.Buffer
		widths := tw.NewMapper[int, int]()
		widths.Set(0, 12)
		table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
			Behavior: tw.Behavior{TrimSpace: tw.Off},
			Widths:   tw.CellWidth{PerColumn: widths},
			Row:      tw.CellConfig{Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal}},
			Stream:   tw.StreamConfig{Enable: stream},
		}))
		if stream {
			if err := table.Start(); err != nil {
				t.Fatal(err)
			}
		}
		table.Append([]string{"src"})
		table.Append([]string{"  renderer"})
		table.Append([]string{"    blueprint.go"})
		finish := table.Render
		if stream {
			finish = table.Close
		}
		if err := finish(); err != nil {
			t.Fatal(err)
		}

		expected := `
┌────────────┐
│ src        │
│   renderer │
│     bluepr │
│     int.go │
└────────────┘
`
		visualCheck(t, "WrapNormalIndentedLongWordFitsColumn", buf.String(), expected)
	}
}
