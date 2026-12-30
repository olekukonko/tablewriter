package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestBlueprintAlignNoneUsesSectionDefaults(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRenderer(renderer.NewBlueprint()))
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Header.Alignment.Global = tw.AlignNone
		cfg.Footer.Alignment.Global = tw.AlignNone
	})
	table.Header([]string{"H"})
	table.Append([]string{"xxxxx"})
	table.Footer([]string{"F"})
	if err := table.Render(); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	expected := `
┌───────┐
│   H   │
├───────┤
│ xxxxx │
├───────┤
│     F │
└───────┘
`
	if !visualCheck(t, "BlueprintAlignNoneUsesSectionDefaults", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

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

func TestDefaultConfigMerging(t *testing.T) {
	tests := []struct {
		name     string
		config   tw.Rendition
		expected tw.Rendition
	}{
		{
			name:   "EmptyConfig",
			config: tw.Rendition{},
			expected: tw.Rendition{
				Borders: tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On},
				Settings: tw.Settings{
					Separators: tw.Separators{
						ShowHeader:     tw.On,
						ShowFooter:     tw.On,
						BetweenRows:    tw.Off,
						BetweenColumns: tw.On,
					},
					Lines: tw.Lines{
						ShowTop:        tw.On,
						ShowBottom:     tw.On,
						ShowHeaderLine: tw.On,
						ShowFooterLine: tw.On,
					},
					// TrimWhitespace: tw.On,
					CompactMode: tw.Off,
				},
				Symbols: tw.NewSymbols(tw.StyleLight),
			},
		},
		{
			name: "PartialBorders",
			config: tw.Rendition{
				Borders: tw.Border{Top: tw.Off},
			},
			expected: tw.Rendition{
				Borders: tw.Border{Left: tw.On, Right: tw.On, Top: tw.Off, Bottom: tw.On},
				Settings: tw.Settings{
					Separators: tw.Separators{
						ShowHeader:     tw.On,
						ShowFooter:     tw.On,
						BetweenRows:    tw.Off,
						BetweenColumns: tw.On,
					},
					Lines: tw.Lines{
						ShowTop:        tw.On,
						ShowBottom:     tw.On,
						ShowHeaderLine: tw.On,
						ShowFooterLine: tw.On,
					},
					// TrimWhitespace: tw.On,
					CompactMode: tw.Off,
				},
				Symbols: tw.NewSymbols(tw.StyleLight),
			},
		},
		{
			name: "PartialSettingsLines",
			config: tw.Rendition{
				Settings: tw.Settings{
					Lines: tw.Lines{ShowFooterLine: tw.Off},
				},
			},
			expected: tw.Rendition{
				Borders: tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On},
				Settings: tw.Settings{
					Separators: tw.Separators{
						ShowHeader:     tw.On,
						ShowFooter:     tw.On,
						BetweenRows:    tw.Off,
						BetweenColumns: tw.On,
					},
					Lines: tw.Lines{
						ShowTop:        tw.On,
						ShowBottom:     tw.On,
						ShowHeaderLine: tw.On,
						ShowFooterLine: tw.Off,
					},
					// TrimWhitespace: tw.On,
					CompactMode: tw.Off,
				},
				Symbols: tw.NewSymbols(tw.StyleLight),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := renderer.NewBlueprint(tt.config)
			got := r.Config()

			// Compare Borders
			if got.Borders != tt.expected.Borders {
				t.Errorf("%s: Borders mismatch - expected %+v, got %+v", tt.name, tt.expected.Borders, got.Borders)
			}
			// Compare Settings.Lines
			if got.Settings.Lines != tt.expected.Settings.Lines {
				t.Errorf("%s: Settings.Lines mismatch - expected %+v, got %+v", tt.name, tt.expected.Settings.Lines, got.Settings.Lines)
			}
			// Compare Settings.Separators
			if got.Settings.Separators != tt.expected.Settings.Separators {
				t.Errorf("%s: Settings.Separators mismatch - expected %+v, got %+v", tt.name, tt.expected.Settings.Separators, got.Settings.Separators)
			}
			// Check Symbols (basic presence check)
			if (tt.expected.Symbols == nil) != (got.Symbols == nil) {
				t.Errorf("%s: Symbols mismatch - expected nil: %v, got nil: %v", tt.name, tt.expected.Symbols == nil, got.Symbols == nil)
			}
		})
	}
}
