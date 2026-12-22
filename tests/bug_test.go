package tests

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/fatih/color"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

type Cleaner string

// Note: Format() overrides String() if both exist.
func (c Cleaner) Format() string {
	return clean(string(c))
}

type Age int

// Age int will be ignore and string will be used
func (a Age) String() string {
	return fmt.Sprintf("%dyrs", a)
}

type Person struct {
	Name string
	Age  int
	City string
}

type Profile struct {
	Name Cleaner
	Age  Age
	City string
}

func TestBug252(t *testing.T) {
	var buf bytes.Buffer
	type Person struct {
		Name string
		Age  int
		City string
	}

	header := []string{"Name", "Age", "City"}
	alice := Person{Name: "Alice", Age: 25, City: "New York"}
	bob := Profile{Name: Cleaner("Bo   b"), Age: Age(30), City: "Boston"}

	t.Run("Normal", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
		table.Header(header)
		table.Append("Alice", "25", "New York")
		table.Append("Bob", "30", "Boston")
		table.Render()

		expected := `
	┌───────┬─────┬──────────┐
	│ NAME  │ AGE │   CITY   │
	├───────┼─────┼──────────┤
	│ Alice │ 25  │ New York │
	│ Bob   │ 30  │ Boston   │
	└───────┴─────┴──────────┘
`
		debug := visualCheck(t, "TestBug252-Normal", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})

	t.Run("Mixed", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
		table.Header(header)
		table.Append(alice)
		table.Append("Bob", "30", "Boston")
		table.Render()

		expected := `
	┌───────┬─────┬──────────┐
	│ NAME  │ AGE │   CITY   │
	├───────┼─────┼──────────┤
	│ Alice │ 25  │ New York │
	│ Bob   │ 30  │ Boston   │
	└───────┴─────┴──────────┘
`
		debug := visualCheck(t, "TestBug252-Mixed", buf.String(), expected)
		if !debug {
			// t.Error(table.Debug())
		}
	})

	t.Run("Profile", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
		table.Header(header)
		table.Append(Cleaner("A   lice"), Cleaner("2   5 yrs"), "New York")
		table.Append(bob)
		table.Render()

		expected := `
		┌───────┬───────┬──────────┐
		│ NAME  │  AGE  │   CITY   │
		├───────┼───────┼──────────┤
		│ Alice │ 25yrs │ New York │
		│ Bob   │ 30yrs │ Boston   │
		└───────┴───────┴──────────┘

`
		debug := visualCheck(t, "TestBasicTableDefault", buf.String(), expected)
		if !debug {
			// t.Error(table.Debug())
		}
	})

	type Override struct {
		Fish string `json:"name"`
		Name string `json:"-"`
		Age  Age
		City string
	}
	t.Run("Override", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
		table.Header(header)
		table.Append(Cleaner("A   lice"), Cleaner("2   5 yrs"), "New York")
		table.Append(Override{
			Fish: "Bob",
			Name: "Skip",
			Age:  Age(25),
			City: "Boston",
		})
		table.Render()

		expected := `
        ┌───────┬───────┬──────────┐
        │ NAME  │  AGE  │   CITY   │
        ├───────┼───────┼──────────┤
        │ Alice │ 25yrs │ New York │
        │ Bob   │ 25yrs │ Boston   │
        └───────┴───────┴──────────┘

`
		debug := visualCheck(t, "TestBug252-Override", buf.String(), expected)
		if !debug {
			// t.Error(table.Debug())
		}
	})

	t.Run("Override-Streaming", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true), tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))

		err := table.Start()
		if err != nil {
			t.Error(err)
		}

		table.Header(header)
		table.Append(Cleaner("A   lice"), Cleaner("2   5 yrs"), "New York")
		table.Append(Override{
			Fish: "Bob",
			Name: "Skip",
			Age:  Age(25),
			City: "Boston",
		})
		expected := `
        ┌────────┬────────┬────────┐
        │  NAME  │  AGE   │  CITY  │
        ├────────┼────────┼────────┤
        │ Alice  │ 25yrs  │ New    │
        │        │        │ York   │
        │ Bob    │ 25yrs  │ Boston │
        └────────┴────────┴────────┘


`
		err = table.Close()
		if err != nil {
			t.Error(err)
		}
		debug := visualCheck(t, "TestBug252-Override-Streaming", buf.String(), expected)
		if !debug {
			// t.Error(table.Debug())
		}
	})
}

func TestBug254(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"  LEFT", "RIGHT  ", "  BOTH  "},
	}
	t.Run("Normal", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRowMaxWidth(20),
			tablewriter.WithTrimSpace(tw.On),
			tablewriter.WithAlignment(tw.Alignment{tw.AlignCenter, tw.AlignCenter, tw.AlignCenter}),
		)
		table.Bulk(data)
		table.Render()

		expected := `
		┌──────┬───────┬──────┐
		│ LEFT │ RIGHT │ BOTH │
		└──────┴───────┴──────┘

`
		debug := visualCheck(t, "TestBug252-Normal", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})

	t.Run("Mixed", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRowMaxWidth(20),
			tablewriter.WithTrimSpace(tw.Off),
			tablewriter.WithAlignment(tw.Alignment{tw.AlignCenter, tw.AlignCenter, tw.AlignCenter}),
		)
		table.Bulk(data)
		table.Render()

		expected := `
	┌────────┬─────────┬──────────┐
	│   LEFT │ RIGHT   │   BOTH   │
	└────────┴─────────┴──────────┘
`
		debug := visualCheck(t, "TestBug252-Mixed", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})
}

func TestBug260(t *testing.T) {
	var buf bytes.Buffer

	tableRendition := tw.Rendition{
		Borders: tw.BorderNone,
		Settings: tw.Settings{
			Separators: tw.Separators{
				ShowHeader:     tw.Off,
				ShowFooter:     tw.Off,
				BetweenRows:    tw.Off,
				BetweenColumns: tw.Off,
			},
		},
		Symbols: tw.NewSymbols(tw.StyleNone),
	}

	t.Run("Normal", func(t *testing.T) {
		buf.Reset()
		tableRenderer := renderer.NewBlueprint(tableRendition)
		table := tablewriter.NewTable(
			&buf,
			tablewriter.WithRenderer(tableRenderer),
			tablewriter.WithTableMax(64),
			tablewriter.WithTrimSpace(tw.Off),
			tablewriter.WithDebug(true),
			tablewriter.WithPadding(tw.PaddingNone),
		)

		table.Append([]string{
			"INFO:",
			"The original machine had a base-plate of prefabulated aluminite, surmounted by a malleable logarithmic casing in such a way that the two main spurving bearings were in a direct line with the pentametric fan.",
		})

		table.Append("INFO:",
			"The original machine had a base-plate of prefabulated aluminite, surmounted by a malleable logarithmic casing in such a way that the two main spurving bearings were in a direct line with the pentametric fan.",
		)

		table.Render()

		expected := `
		INFO:The original machine had a base-plate of prefabulated     
			 aluminite, surmounted by a malleable logarithmic casing in
			 such a way that the two main spurving bearings were in a  
			 direct line with the pentametric fan.                     
		INFO:The original machine had a base-plate of prefabulated     
			 aluminite, surmounted by a malleable logarithmic casing in
			 such a way that the two main spurving bearings were in a  
			 direct line with the pentametric fan.    
`
		debug := visualCheck(t, "TestBug252-Mixed", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})

	t.Run("Mixed", func(t *testing.T) {
		buf.Reset()
		tableRenderer := renderer.NewBlueprint(tableRendition)
		table := tablewriter.NewTable(
			&buf,
			tablewriter.WithRenderer(tableRenderer),
			tablewriter.WithTableMax(64),
			tablewriter.WithTrimSpace(tw.Off),
			tablewriter.WithDebug(true),
			tablewriter.WithPadding(tw.PaddingNone),
		)

		table.Append([]string{
			"INFO:",
			"The original machine had a base-plate of prefabulated aluminite, surmounted by a malleable logarithmic casing in such a way that the two main spurving bearings were in a direct line with the pentametric fan.",
		})

		table.Append("INFO: ",
			"The original machine had a base-plate of prefabulated aluminite, surmounted by a malleable logarithmic casing in such a way that the two main spurving bearings were in a direct line with the pentametric fan.",
		)

		table.Render()

		expected := `
		INFO: The original machine had a base-plate of prefabulated     
			  aluminite, surmounted by a malleable logarithmic casing in
			  such a way that the two main spurving bearings were in a  
			  direct line with the pentametric fan.                     
		INFO: The original machine had a base-plate of prefabulated     
			  aluminite, surmounted by a malleable logarithmic casing in
			  such a way that the two main spurving bearings were in a  
			  direct line with the pentametric fan.  
`
		debug := visualCheck(t, "TestBug252-Mixed", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})
}

func TestBug267(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"a", "b", "c"},
		{"aa", "bb", "cc"},
	}
	t.Run("WithoutMaxWith", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf,
			tablewriter.WithTrimSpace(tw.On),
			tablewriter.WithConfig(tablewriter.Config{Row: tw.CellConfig{Padding: tw.CellPadding{
				Global: tw.PaddingNone,
			}}}),
		)
		table.Bulk(data)
		table.Render()

		expected := `
		┌──┬──┬──┐
		│a │b │c │
		│aa│bb│cc│
		└──┴──┴──┘

`
		debug := visualCheck(t, "TestBug252-Normal", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})

	t.Run("WithMaxWidth", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRowMaxWidth(20),
			tablewriter.WithTrimSpace(tw.Off),
			tablewriter.WithAlignment(tw.Alignment{tw.AlignCenter, tw.AlignCenter, tw.AlignCenter}),
			tablewriter.WithDebug(false),
			tablewriter.WithConfig(tablewriter.Config{Row: tw.CellConfig{Padding: tw.CellPadding{
				Global: tw.PaddingNone,
			}}}),
		)
		table.Bulk(data)
		table.Render()

		expected := `
            ┌──┬──┬──┐
            │a │b │c │
            │aa│bb│cc│
            └──┴──┴──┘
`
		debug := visualCheck(t, "TestBug252-Mixed", buf.String(), expected)
		if !debug {
			t.Error(table.Debug())
		}
	})
}

func TestBug271(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
		Header: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
		},
		Footer: tw.CellConfig{
			Merging: tw.CellMerging{
				Mode: tw.MergeHorizontal,
			},
			Alignment: tw.CellAlignment{PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.AlignLeft}},
		},
	}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenRows: tw.On,
				},
			},
		})),
	)
	table.Header([]string{"Info", "Info", "Info", "Info"})
	table.Append([]string{"1/1/2014", "Domain name", "Successful", "Successful"})
	table.Footer([]string{"", "", "TOTAL", "$145.93"}) // Fixed from Append
	table.Render()

	expected := `
        ┌──────────────────────────────────────────────────┐
        │                       INFO                       │
        ├──────────┬─────────────┬────────────┬────────────┤
        │ 1/1/2014 │ Domain name │ Successful │ Successful │
        ├──────────┴─────────────┴────────────┼────────────┤
        │                               TOTAL │ $145.93    │
        └─────────────────────────────────────┴────────────┘

`
	check := visualCheck(t, "HorizontalMergeAlignFooter", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

func TestBug289(t *testing.T) {
	var buf bytes.Buffer

	data := [][]string{
		{"Name", "Version", "Rev", "Tracking", "Publisher", "Notes"},
		{"amberol", "0.10.3", "30", "latest/stable", "alexmurray✪", "-"},
		{"android-studio", "2023.1.1", "148", "latest/stable", "snapcrafters✪", "classic"},
		{"arianna", "23.08.3", "37", "latest/stable", "kde✓", "-"},
		{"ascii-draw", "0.2.0", "66", "latest/stable", "nokse22", "-"},
		{"bare", "1.0", "5", "latest/stable", "canonical✓", "base"},
		{"beekeeper-studio", "4.1.10", "244", "latest/stable", "matthew-rathbone", "-"},
		{"blender", "4.0.2", "4300", "latest/stable", "blenderfoundati✓", "classic"},
	}

	colorCfg := renderer.ColorizedConfig{
		Header: renderer.Tint{
			FG: renderer.Colors{color.Bold}, // Bold headers
			BG: renderer.Colors{},
		},
		Column: renderer.Tint{
			FG: renderer.Colors{color.Reset},
			BG: renderer.Colors{color.Reset},
		},
		Footer: renderer.Tint{
			FG: renderer.Colors{color.Bold},
			BG: renderer.Colors{},
		},
		Borders: tw.BorderNone,
		Settings: tw.Settings{
			Separators: tw.Separators{
				ShowHeader:     tw.Off,
				ShowFooter:     tw.Off,
				BetweenRows:    tw.Off,
				BetweenColumns: tw.Off,
			},
			Lines: tw.Lines{
				ShowTop:        tw.Off,
				ShowBottom:     tw.Off,
				ShowHeaderLine: tw.Off,
				ShowFooterLine: tw.Off,
			},
		},
	}

	options := []tablewriter.Option{
		tablewriter.WithRenderer(renderer.NewColorized(colorCfg)),
		tablewriter.WithConfig(tablewriter.Config{
			MaxWidth: 80,
			Header: tw.CellConfig{
				Alignment: tw.CellAlignment{
					Global:    tw.AlignLeft,
					PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.Skip, tw.Skip},
				},
				Formatting: tw.CellFormatting{
					AutoWrap:   tw.WrapNone,
					AutoFormat: tw.On,
				},
				Merging: tw.CellMerging{
					Mode: tw.MergeNone,
				},
				Padding: tw.CellPadding{
					Global: tw.Padding{
						Left:      tw.Empty,
						Right:     "  ",
						Top:       tw.Empty,
						Bottom:    tw.Empty,
						Overwrite: true,
					},
				},
			},
			Row: tw.CellConfig{
				Formatting: tw.CellFormatting{AutoWrap: tw.WrapNormal}, // Wrap long content
				Alignment: tw.CellAlignment{
					Global:    tw.AlignLeft,
					PerColumn: []tw.Align{tw.Skip, tw.Skip, tw.AlignRight, tw.Skip, tw.Skip},
				},
				Padding: tw.CellPadding{
					Global: tw.Padding{
						Left:      tw.Empty,
						Right:     "  ",
						Top:       tw.Empty,
						Bottom:    tw.Empty,
						Overwrite: true,
					},
				},
			},
			Footer: tw.CellConfig{
				Alignment: tw.CellAlignment{Global: tw.AlignRight},
			},
		}),
	}

	table := tablewriter.NewTable(&buf, options...)
	table.Header(data[0])
	table.Bulk(data[1:])
	table.Render()

	expected := `
	NAME              VERSION    REV  TRACKING       PUBLISHER         NOTES    
	amberol           0.10.3      30  latest/stable  alexmurray✪       -        
	android-studio    2023.1.1   148  latest/stable  snapcrafters✪     classic  
	arianna           23.08.3     37  latest/stable  kde✓              -        
	ascii-draw        0.2.0       66  latest/stable  nokse22           -        
	bare              1.0          5  latest/stable  canonical✓        base     
	beekeeper-studio  4.1.10     244  latest/stable  matthew-rathbone  -        
	blender           4.0.2     4300  latest/stable  blenderfoundati✓  classic
`
	check := visualCheck(t, "HorizontalMergeAlignFooter", buf.String(), expected)
	if !check {
		t.Error(table.Debug())
	}
}

// TestBug368 verifies that header auto-formatting leaves ANSI escape
// sequences byte-for-byte unchanged while still formatting the visible text.
// See https://github.com/olekukonko/tablewriter/issues/368
func TestBug368(t *testing.T) {
	tests := []struct {
		name       string
		header     []string
		wantHeader string // visible header text expected in the output
	}{
		{
			name:       "colored short header",
			header:     []string{"\x1b[31mHdr\x1b[0m", "second"},
			wantHeader: "\x1b[31mHDR\x1b[0m",
		},
		{
			name:       "colored camelCase header",
			header:     []string{"\x1b[32mmyHeader\x1b[0m", "plain"},
			wantHeader: "\x1b[32mMY HEADER\x1b[0m",
		},
		{
			name:       "colored header with multiple sequences",
			header:     []string{"\x1b[1m\x1b[34mfirstName\x1b[0m", "x"},
			wantHeader: "\x1b[1m\x1b[34mFIRST NAME\x1b[0m",
		},
		{
			name:       "OSC hyperlink header",
			header:     []string{"\x1b]8;;http://example.com\x1b\\myHeader\x1b]8;;\x1b\\", "second"},
			wantHeader: "\x1b]8;;http://example.com\x1b\\MY HEADER\x1b]8;;\x1b\\",
		},
		{
			name:       "OSC title header",
			header:     []string{"\x1b]0;myTitle\x07myHeader", "second"},
			wantHeader: "\x1b]0;myTitle\x07MY HEADER",
		},
		{
			name:       "plain header unchanged",
			header:     []string{"myHeader", "second"},
			wantHeader: "MY HEADER",
		},
		{
			name:       "ANSI sequence embedded between words",
			header:     []string{"first \x1b[31msecond\x1b[0m", "x"},
			wantHeader: "FIRST \x1b[31mSECOND\x1b[0m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf)
			table.Header(tt.header)
			table.Append([]string{"x", "y"})
			table.Render()
			out := buf.String()

			// No corrupted sequences such as "\x1b[31 M" (space inside,
			// terminator uppercased to 'M').
			if strings.Contains(out, "\x1b[31 M") || strings.Contains(out, "\x1b[0 M") ||
				strings.Contains(out, "\x1b[32 M") || strings.Contains(out, "\x1b[34 M") ||
				strings.Contains(out, "\x1b[1 M") {
				t.Fatalf("ANSI escape sequences corrupted in output:\n%s", out)
			}
			if !strings.Contains(out, tt.wantHeader) {
				t.Fatalf("expected header %q in output:\n%s", tt.wantHeader, out)
			}
			// All rendered lines must share the same display width.
			lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
			wantWidth := twwidth.Width(lines[0])
			for _, line := range lines {
				if w := twwidth.Width(line); w != wantWidth {
					t.Fatalf("misaligned line %q (width %d, want %d):\n%s", line, w, wantWidth, out)
				}
			}
		})
	}
}

// TestBugCRLFInCell checks that a cell with Windows line endings renders the
// same as one with plain newlines, with no stray carriage return in the output.
func TestBugCRLFInCell(t *testing.T) {
	render := func(newline string, opts ...tablewriter.Option) string {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, opts...)
		table.Header([]string{"Name", "Note"})
		table.Append([]string{"a", "line1" + newline + "line2"})
		table.Footer([]string{"Total", "x" + newline + "y"})
		table.Render()
		return buf.String()
	}

	tests := []struct {
		name string
		opts []tablewriter.Option
	}{
		{"Blueprint", nil},
		{"Markdown", []tablewriter.Option{tablewriter.WithRenderer(renderer.NewMarkdown())}},
		{"HTML", []tablewriter.Option{tablewriter.WithRenderer(renderer.NewHTML())}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render("\r\n", tt.opts...)
			want := render("\n", tt.opts...)
			if strings.Contains(got, "\r") {
				t.Errorf("output contains a carriage return: %q", got)
			}
			if got != want {
				t.Errorf("CRLF output differs from LF output\nCRLF: %q\nLF:   %q", got, want)
			}
		})
	}

	t.Run("Streaming", func(t *testing.T) {
		stream := func(newline string) string {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
			if err := table.Start(); err != nil {
				t.Fatal(err)
			}
			table.Header([]string{"Name", "Note"})
			table.Append([]string{"a", "line1" + newline + "line2"})
			if err := table.Close(); err != nil {
				t.Fatal(err)
			}
			return buf.String()
		}
		got := stream("\r\n")
		want := stream("\n")
		if strings.Contains(got, "\r") {
			t.Errorf("output contains a carriage return: %q", got)
		}
		if got != want {
			t.Errorf("CRLF output differs from LF output\nCRLF: %q\nLF:   %q", got, want)
		}
	})
}

// TestBugMergedHeaderOverDistribution tests that batch mode correctly handles
// over-distribution correction when merging headers, terminating early when
// no eligible columns remain for reduction.
func TestBugMergedHeaderOverDistribution(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{
				Merging: tw.CellMerging{Mode: tw.MergeHorizontal},
			},
		}),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Settings: tw.Settings{
				Separators: tw.Separators{BetweenRows: tw.Off},
			},
		})),
	)
	// Short merged header spanning many columns with narrow content
	table.Header([]string{"Merged", "Merged", "Merged", "Merged"})
	table.Append([]string{"A", "B", "C", "D"})
	table.Append([]string{"1", "2", "3", "4"})
	table.Render()

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")

	// All lines should have the same width (consistent table rendering)
	if len(lines) == 0 {
		t.Fatal("no output lines")
	}
	firstWidth := twwidth.Width(lines[0])
	for i, line := range lines {
		w := twwidth.Width(line)
		if w != firstWidth {
			t.Errorf("line %d has width %d, expected %d: %s", i, w, firstWidth, line)
		}
	}

	expected := `
		┌───────────────────────────────────┐
		│              MERGED               │
		├────────┬────────┬────────┬────────┤
		│ A      │ B      │ C      │ D      │
		│ 1      │ 2      │ 3      │ 4      │
		└────────┴────────┴────────┴────────┘
	`
	if !visualCheck(t, "MergedHeaderOverDistribution", output, expected) {
		t.Error(table.Debug())
	}
}

// TestBugRenditionDebugLeak verifies that Blueprint.Rendition() does not emit debug
// output when WithDebug(false) is applied via Options(). Previously, when a table was
// created with WithDebug(true) and then reconfigured via Options() with WithDebug(false)
// and WithRendition(), the renderer's logger was still enabled during option application,
// causing unwanted debug messages from Blueprint.Rendition().
func TestBugRenditionDebugLeak(t *testing.T) {
	t.Run("OptionsReconfigure", func(t *testing.T) {
		var buf bytes.Buffer
		// Create a table with debug enabled so the renderer gets an enabled logger
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))

		// Reconfigure with debug disabled and a rendition change
		table.Options(
			tablewriter.WithDebug(false),
			tablewriter.WithRendition(tw.Rendition{
				Borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
			}),
		)

		table.Header([]string{"Name", "Age"})
		table.Append("Alice", "25")
		table.Render()

		debugBuf := table.Debug()
		if strings.Contains(debugBuf.String(), "Blueprint.Rendition updated") {
			t.Errorf("debug output leaked from Blueprint.Rendition despite WithDebug(false):\n%s", debugBuf.String())
		}
	})

	t.Run("OptionsReconfigureOcean", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithDebug(true),
			tablewriter.WithRenderer(renderer.NewOcean()),
		)

		table.Options(
			tablewriter.WithDebug(false),
			tablewriter.WithRendition(tw.Rendition{
				Borders: tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off},
			}),
		)

		table.Header([]string{"Name", "Age"})
		table.Append("Alice", "25")
		table.Render()

		debugBuf := table.Debug()
		if strings.Contains(debugBuf.String(), "Rendition updated") {
			t.Errorf("debug output leaked from Ocean.Rendition despite WithDebug(false):\n%s", debugBuf.String())
		}
	})
}

// TestBugStreamWidthReduction tests that streaming mode correctly reduces column widths
// to respect the global width constraint, even when multiple columns are at minimum width
// and the round-robin distribution needs to skip them to find reducible columns.
func TestBugStreamWidthReduction(t *testing.T) {
	for _, tt := range []struct {
		name    string
		global  int
		headers []string
		row     []string
	}{
		{
			name:    "NarrowWith5Cols",
			global:  12,
			headers: []string{"AAAAAA", "BB", "CC", "DD", "EE"},
			row:     []string{"123456", "12", "12", "12", "12"},
		},
		{
			name:    "VeryNarrowWith3Cols",
			global:  10,
			headers: []string{"Name", "Value", "X"},
			row:     []string{"LongNameHere", "SomeValue!", "Y"},
		},
		{
			name:    "TightWith4Cols",
			global:  10,
			headers: []string{"AA", "BB", "CC", "DD"},
			row:     []string{"11", "22", "33", "44"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			st := createStreamTable(t, &buf,
				tablewriter.WithConfig(tablewriter.Config{
					Row: tw.CellConfig{
						Formatting: tw.CellFormatting{AutoWrap: tw.WrapTruncate},
					},
					Stream: tw.StreamConfig{Enable: true},
					Widths: tw.CellWidth{Global: tt.global},
				}),
			)
			if err := st.Start(); err != nil {
				t.Fatalf("Start failed: %v", err)
			}
			st.Header(tt.headers)
			st.Append(tt.row)
			if err := st.Close(); err != nil {
				t.Fatalf("Close failed: %v", err)
			}

			output := buf.String()
			lines := strings.Split(strings.TrimSpace(output), "\n")
			for i, line := range lines {
				// Subtract 2 for left and right border characters
				lineWidth := twwidth.Width(line) - 2
				if lineWidth > tt.global {
					t.Errorf("line %d exceeds global width %d (got %d): %s", i, tt.global, lineWidth, line)
				}
			}
		})
	}
}

// TestDebugTraceKeepsCellLogs verifies that the per-cell and per-line debug
// messages are still written when debug is on. They are skipped when it is off.
func TestDebugTraceKeepsCellLogs(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
	table.Header([]string{"Name", "Age"})
	table.Append("Alice", "25")
	table.Append("Bob", "7")
	table.Render()

	trace := table.Debug().String()
	for _, want := range []string{
		"Append (Batch) received",
		"prepareContent: Processing cells",
		"PrepareWithMerges START",
		"PrepareWithMerges END: position",
		"convertCellsToStrings: Conversion and filtering completed",
		"Updating widths for row",
		"Using global padding",
		"Updated width from",
		"buildCellContexts: Building contexts",
		"Rendering row 0 line 0",
		"Formatting cell: content=",
		"Applied right padding",
		"Formatted cell final result",
		"renderLine: Prefix=",
		"renderLine: Added separator",
		"renderLine: Rendered col",
		"renderLine: Rendered regular col",
		"renderLine: Suffix=",
		"renderLine: Final rendered line",
	} {
		if !strings.Contains(trace, want) {
			t.Errorf("debug trace is missing %q", want)
		}
	}
}
