package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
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
		center = "        cap       "
		left   = "cap               "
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

// TestTableCaptions comprehensive tests for caption functionality
func TestTableCaptions(t *testing.T) {
	data := [][]string{
		{"Alice", "30", "New York"},
		{"Bob", "24", "San Francisco"},
		{"Charlie", "35", "London"},
	}
	headers := []string{"Name", "Age", "City"}
	shortCaption := "User Data"
	longCaption := "This is a detailed caption for the user data table, intended to demonstrate text wrapping and alignment features."

	baseTableSetup := func(buf *bytes.Buffer) *tablewriter.Table {
		table := tablewriter.NewTable(buf,
			tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{Symbols: tw.NewSymbols(tw.StyleASCII)})),
			tablewriter.WithDebug(true),
		)
		table.Header(headers)
		for _, v := range data {
			table.Append(v)
		}
		return table
	}

	t.Run("NoCaption", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Render()
		expected := `
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("LegacySetCaption_BottomCenter", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Caption(tw.Caption{Text: shortCaption}) // Legacy, defaults to BottomCenter, auto width
		table.Render()
		// Width of table: 7+3+15 + 4 borders/separators = 29. "User Data" is 9.
		// (29-9)/2 = 10 padding left.
		expected := `
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
			User Data    
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionBottomCenter_AutoWidthBottom", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Caption(tw.Caption{Text: shortCaption, Spot: tw.SpotBottomCenter, Align: tw.AlignCenter})
		table.Render()
		expected := `
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
          User Data
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionTopCenter_AutoWidthTop", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Caption(tw.Caption{Text: shortCaption, Spot: tw.SpotTopCenter, Align: tw.AlignCenter})
		table.Render()
		expected := `
			User Data            
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionBottomLeft_AutoWidth", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Caption(tw.Caption{Text: shortCaption, Spot: tw.SpotBottomLeft, Align: tw.AlignLeft})
		table.Render()
		expected := `
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
User Data  
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionTopRight_AutoWidth", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Caption(tw.Caption{Text: shortCaption, Spot: tw.SpotTopRight, Align: tw.AlignRight})
		table.Render()
		expected := `
                       User Data
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionBottomCenter_LongCaption_AutoWidth", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		table.Caption(tw.Caption{Text: longCaption, Spot: tw.SpotBottomCenter, Align: tw.AlignCenter})
		table.Render()
		// Table width is 29. Long caption will wrap to this.
		// "This is a detailed caption for" (29)
		// "the user data table, intended" (29)
		// "to demonstrate text wrapping" (28)
		// "and alignment features." (25)
		expected := `
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
  This is a detailed caption for 
  the user data table, intended  
 to demonstrate text wrapping and
	   alignment features.  
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionTopLeft_LongCaption_MaxWidth20", func(t *testing.T) {
		var buf bytes.Buffer
		table := baseTableSetup(&buf)
		// captionMaxWidth 20, table width is 29. Caption wraps to 20. Padded to 29 (table width) for alignment.
		table.Caption(tw.Caption{Text: longCaption, Spot: tw.SpotTopLeft, Align: tw.AlignLeft, Width: 20})
		table.Render()

		// The visual check normalizes spaces, so the alignment padding to table width is tricky to test visually for left/right aligned captions.
		// It's more about the wrapping width for the caption text itself.
		// The printTopBottomCaption will align the *block* of wrapped text.
		// Let's adjust the expected output: the lines are padded to actualTableWidth.
		// The caption lines themselves are max 20 wide.
		expectedAdjusted := `
This is a detailed               
caption for the user             
data table, intended             
to demonstrate                   
text wrapping and                
alignment features.              
+---------+-----+---------------+
|  NAME   | AGE |     CITY      |
+---------+-----+---------------+
| Alice   | 30  | New York      |
| Bob     | 24  | San Francisco |
| Charlie | 35  | London        |
+---------+-----+---------------+
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expectedAdjusted) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionBottomCenter_EmptyTable", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewWriter(&buf)
		// No header, no data
		table.Caption(tw.Caption{Text: shortCaption, Spot: tw.SpotBottomCenter, Align: tw.AlignCenter})
		table.Render()
		// Expected: table is empty box, caption centered to its own width or a default.
		// Empty table with default borders prints:
		// +--+
		// +--+
		// If actualTableWidth is 0, captionWrapWidth becomes natural width of caption (9 for "User Data")
		// Then paddingTargetWidth also becomes 9.
		expected := `
+--+
+--+
User Data
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})

	t.Run("CaptionTopLeft_EmptyTable_MaxWidth10", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewWriter(&buf)
		table.Caption(tw.Caption{Text: "A very long caption text.", Spot: tw.SpotTopLeft, Align: tw.AlignLeft, Width: 10})
		table.Render()
		// Table is empty, captionMaxWidth is 10.
		// "A very"
		// "long"
		// "caption"
		// "text."
		// Each line left-aligned within width 10.
		expected := `
A very
long
caption
text.
+--+
+--+
`
		if !visualCheckCaption(t, t.Name(), buf.String(), expected) {
			t.Log(table.Debug().String())
		}
	})
}

func TestMarkdownCaptionIsNotTableRow(t *testing.T) {
	tests := []struct {
		name     string
		stream   bool
		spot     tw.Spot
		expected string
	}{
		{
			name:   "batch top",
			stream: false,
			spot:   tw.SpotTopCenter,
			expected: `
cap

| NAME |    DESCRIPTION     |
|:-----|:-------------------|
| a    | a long enough cell |
`,
		},
		{
			name:   "batch bottom",
			stream: false,
			spot:   tw.SpotBottomCenter,
			expected: `
| NAME |    DESCRIPTION     |
|:-----|:-------------------|
| a    | a long enough cell |

cap
`,
		},
		{
			name:   "streaming top",
			stream: true,
			spot:   tw.SpotTopCenter,
			expected: `
cap

|  NAME  |  DESCRIPTION  |
|:-------|:--------------|
| a      | a long enough cell |
`,
		},
		{
			name:   "streaming bottom",
			stream: true,
			spot:   tw.SpotBottomCenter,
			expected: `
|  NAME  |  DESCRIPTION  |
|:-------|:--------------|
| a      | a long enough cell |

cap
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithRenderer(renderer.NewMarkdown()),
				tablewriter.WithStreaming(tw.StreamConfig{Enable: tt.stream}))
			table.Caption(tw.Caption{Text: "cap", Spot: tt.spot})
			if tt.stream {
				if err := table.Start(); err != nil {
					t.Fatal(err)
				}
			}
			table.Header("Name", "Description")
			table.Append("a", "a long enough cell")
			var err error
			if tt.stream {
				err = table.Close()
			} else {
				err = table.Render()
			}
			if err != nil {
				t.Fatal(err)
			}
			visualCheckCaption(t, t.Name(), buf.String(), tt.expected)
		})
	}
}
