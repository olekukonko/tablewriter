package tests

import (
	"bytes"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

const (
	hideFull = `
┌───────┬───────┐
│ NAME  │ COUNT │
├───────┼───────┤
│ alice │ 1     │
├───────┼───────┤
│ total │     1 │
└───────┴───────┘
`
	hideNeither = `
┌───────┬───┐
│ alice │ 1 │
└───────┴───┘
`
	hideNoFooter = `
┌───────┬───────┐
│ NAME  │ COUNT │
├───────┼───────┤
│ alice │ 1     │
└───────┴───────┘
`
	hideNoHeader = `
┌───────┬───┐
│ alice │ 1 │
├───────┼───┤
│ total │ 1 │
└───────┴───┘
`
)

func hideTable(buf *bytes.Buffer, opts ...tablewriter.Option) *tablewriter.Table {
	table := tablewriter.NewTable(buf, opts...)
	table.Header("name", "count")
	table.Append("alice", "1")
	table.Footer("total", "1")
	return table
}

func renderHidden(t *testing.T, table *tablewriter.Table, buf *bytes.Buffer, name, want string) {
	t.Helper()
	buf.Reset()
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !visualCheck(t, name, buf.String(), want) {
		t.Error(buf.String())
	}
}

// TestAutoHideColumnPosition checks that a hidden empty column leaves one
// column separator between its neighbours, wherever it sits in the table.
func TestAutoHideColumnPosition(t *testing.T) {
	expected := `
        ┌───────┬─────┐
        │ NAME  │ QTY │
        ├───────┼─────┤
        │ apple │ 3   │
        │ pear  │ 5   │
        └───────┴─────┘
`
	tests := []struct {
		name   string
		header []string
		rows   [][]string
	}{
		{"First", []string{"Notes", "Name", "Qty"}, [][]string{{"", "apple", "3"}, {"", "pear", "5"}}},
		{"Middle", []string{"Name", "Notes", "Qty"}, [][]string{{"apple", "", "3"}, {"pear", "", "5"}}},
		{"Last", []string{"Name", "Qty", "Notes"}, [][]string{{"apple", "3", ""}, {"pear", "5", ""}}},
		{"TwoAdjacent", []string{"Name", "Notes", "Tags", "Qty"}, [][]string{{"apple", "", "", "3"}, {"pear", "", "", "5"}}},
	}
	renderers := []struct {
		name string
		new  func() tw.Renderer
	}{
		{"Blueprint", func() tw.Renderer { return renderer.NewBlueprint() }},
		{"Colorized", func() tw.Renderer { return renderer.NewColorized() }},
		{"Ocean", func() tw.Renderer { return renderer.NewOcean() }},
	}

	for _, r := range renderers {
		for _, tt := range tests {
			t.Run(r.name+"/"+tt.name, func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf,
					tablewriter.WithAutoHide(tw.On),
					tablewriter.WithRenderer(r.new()),
				)
				table.Header(tt.header)
				for _, row := range tt.rows {
					table.Append(row)
				}
				table.Render()

				if !visualCheck(t, "AutoHide_"+r.name+"_"+tt.name, buf.String(), expected) {
					t.Error(table.Debug())
				}
			})
		}
	}
}

func TestAutoHideFeature(t *testing.T) {
	data := [][]string{
		{"A", "The Good", ""},    // Rating is empty
		{"B", "The Bad", " "},    // Rating is whitespace
		{"C", "The Ugly", "   "}, // Rating is whitespace
		{"D", "The Gopher", ""},  // Rating is empty
		// Add a row where Rating is NOT empty to test the opposite case
		{"E", "The Tester", "999"},
	}

	//  Test Case 1: Hide Empty Column
	t.Run("HideWhenEmpty", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.On), // Enable the feature
			tablewriter.WithDebug(false),
		)
		table.Header([]string{"Name", "Sign", "Rating"}) // Header IS included

		// Use only data where the last column IS empty
		emptyData := [][]string{
			{"A", "The Good", ""},
			{"B", "The Bad", " "},
			{"C", "The Ugly", "   "},
			{"D", "The Gopher", ""},
		}
		for _, v := range emptyData {
			table.Append(v)
		}

		table.Render()

		// Expected output: Rating column should be completely gone
		expected := `
            ┌──────┬────────────┐
            │ NAME │    SIGN    │
            ├──────┼────────────┤
            │ A    │ The Good   │
            │ B    │ The Bad    │
            │ C    │ The Ugly   │
            │ D    │ The Gopher │
            └──────┴────────────┘
`
		// Use visualCheck, expect it might fail initially if Blueprint isn't perfect yet
		if !visualCheck(t, "AutoHide_HideWhenEmpty", buf.String(), expected) {
			t.Log("Output for HideWhenEmpty was not as expected (might be OK if Blueprint needs more fixes):")
			t.Error(table.Debug())
		}
	})

	//  Test Case 2: Show Column When Not Empty
	t.Run("ShowWhenNotEmpty", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.On), // Feature enabled
			// tablewriter.WithRenderer(renderer.NewBlueprint()),
		)
		table.Header([]string{"Name", "Sign", "Rating"})

		// Use data where at least one row has content in the last column
		for _, v := range data { // Use the original data mix
			table.Append(v)
		}

		table.Render()

		// Expected output: Rating column should be present because row "E" has content
		expected := `
            ┌──────┬────────────┬────────┐
            │ NAME │    SIGN    │ RATING │
            ├──────┼────────────┼────────┤
            │ A    │ The Good   │        │
            │ B    │ The Bad    │        │
            │ C    │ The Ugly   │        │
            │ D    │ The Gopher │        │
            │ E    │ The Tester │ 999    │
            └──────┴────────────┴────────┘
`
		if !visualCheck(t, "AutoHide_ShowWhenNotEmpty", buf.String(), expected) {
			t.Log("Output for ShowWhenNotEmpty was not as expected (might be OK if Blueprint needs more fixes):")
			t.Error(table.Debug())
		}
	})

	//  Test Case 3: Feature Disabled
	t.Run("DisabledShowsEmpty", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.Off), // Feature explicitly disabled
			// tablewriter.WithRenderer(renderer.NewBlueprint()),
		)
		table.Header([]string{"Name", "Sign", "Rating"})

		// Use only data where the last column IS empty
		emptyData := [][]string{
			{"A", "The Good", ""},
			{"B", "The Bad", " "},
			{"C", "The Ugly", "   "},
			{"D", "The Gopher", ""},
		}
		for _, v := range emptyData {
			table.Append(v)
		}

		table.Render()

		// Expected output: Rating column should be present but empty
		expected := `
            ┌──────┬────────────┬────────┐
            │ NAME │    SIGN    │ RATING │
            ├──────┼────────────┼────────┤
            │ A    │ The Good   │        │
            │ B    │ The Bad    │        │
            │ C    │ The Ugly   │        │
            │ D    │ The Gopher │        │
            └──────┴────────────┴────────┘
`
		// This one should ideally PASS if the default behavior is preserved
		if !visualCheck(t, "AutoHide_DisabledShowsEmpty", buf.String(), expected) {
			t.Errorf("AutoHide disabled test failed!")
			t.Error(table.Debug())
		}
	})
}

// A merged header or footer cell can cover columns that AutoHide removes. It has
// to keep its text and be as wide as the visible columns it covers.
func TestAutoHideMergedCells(t *testing.T) {
	renderers := map[string]func() tw.Renderer{
		"Blueprint": func() tw.Renderer { return renderer.NewBlueprint() },
		"Colorized": func() tw.Renderer { return renderer.NewColorized(renderer.ColorizedConfig{}) },
		"Ocean":     func() tw.Renderer { return renderer.NewOcean() },
	}
	middleHidden := [][]string{{"1", "", "3"}, {"4", "", "6"}}

	tests := []struct {
		name     string
		header   []string
		footer   []string
		rows     [][]string
		expected string
		ocean    string // when it differs: Ocean draws no line above the footer
	}{
		{
			name:   "StartsInHiddenColumn",
			header: []string{"Name", "Contact", "Contact"},
			rows:   middleHidden,
			expected: `
┌──────┬─────────┐
│ Name │ Contact │
├──────┼─────────┤
│ 1    │ 3       │
│ 4    │ 6       │
└──────┴─────────┘
`,
		},
		{
			name:   "EndsInHiddenColumn",
			header: []string{"Contact", "Contact", "Name"},
			rows:   middleHidden,
			expected: `
┌─────────┬──────┐
│ Contact │ Name │
├─────────┼──────┤
│ 1       │ 3    │
│ 4       │ 6    │
└─────────┴──────┘
`,
		},
		{
			name:   "HiddenColumnInside",
			header: []string{"Contact", "Contact", "Contact"},
			rows:   middleHidden,
			expected: `
┌───────────────────┐
│      Contact      │
├─────────┬─────────┤
│ 1       │ 3       │
│ 4       │ 6       │
└─────────┴─────────┘
`,
		},
		{
			name:   "OnlyHiddenColumns",
			header: []string{"Contact", "Contact", "Name"},
			rows:   [][]string{{"", "", "3"}, {"", "", "6"}},
			expected: `
┌──────┐
│ Name │
├──────┤
│ 3    │
│ 6    │
└──────┘
`,
		},
		{
			name:   "Footer",
			header: []string{"A", "B", "C"},
			footer: []string{"Total", "sum of all", "sum of all"},
			rows:   middleHidden,
			expected: `
┌───────┬────────────┐
│   A   │     C      │
├───────┼────────────┤
│ 1     │ 3          │
│ 4     │ 6          │
├───────┼────────────┤
│ Total │ sum of all │
└───────┴────────────┘
`,
			ocean: `
┌───────┬────────────┐
│   A   │     C      │
├───────┼────────────┤
│ 1     │ 3          │
│ 4     │ 6          │
│ Total │ sum of all │
└───────┴────────────┘
`,
		},
		{
			name:   "NeighboringMerges",
			header: []string{"Name", "Name", "Contact", "Contact"},
			footer: []string{"sum", "sum", "total", "total"},
			rows:   [][]string{{"1", "", "", "4"}, {"5", "", "", "8"}},
			expected: `
┌──────┬─────────┐
│ Name │ Contact │
├──────┼─────────┤
│ 1    │ 4       │
│ 5    │ 8       │
├──────┼─────────┤
│  sum │   total │
└──────┴─────────┘
`,
			ocean: `
┌──────┬─────────┐
│ Name │ Contact │
├──────┼─────────┤
│ 1    │ 4       │
│ 5    │ 8       │
│  sum │   total │
└──────┴─────────┘
`,
		},
		{
			// The footer text stands in the hidden column.
			name:   "FooterTextInHiddenColumn",
			header: []string{"ID", "Note", "Qty"},
			footer: []string{"", "Total", "99"},
			rows:   [][]string{{"1", "", "40"}, {"2", "", "59"}},
			expected: `
┌───────┬─────┐
│  ID   │ Qty │
├───────┼─────┤
│ 1     │ 40  │
│ 2     │ 59  │
├───────┼─────┤
│ Total │  99 │
└───────┴─────┘
`,
			ocean: `
┌───────┬─────┐
│  ID   │ Qty │
├───────┼─────┤
│ 1     │ 40  │
│ 2     │ 59  │
│ Total │  99 │
└───────┴─────┘
`,
		},
	}

	for _, tt := range tests {
		for name, newRenderer := range renderers {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf,
					tablewriter.WithRenderer(newRenderer()),
					tablewriter.WithAutoHide(tw.On),
					tablewriter.WithHeaderAutoFormat(tw.Off),
					tablewriter.WithHeaderMergeMode(tw.MergeHorizontal),
					tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
				)
				table.Header(tt.header)
				if err := table.Bulk(tt.rows); err != nil {
					t.Fatal(err)
				}
				if tt.footer != nil {
					table.Footer(tt.footer)
				}
				if err := table.Render(); err != nil {
					t.Fatal(err)
				}
				expected := tt.expected
				if name == "Ocean" && tt.ocean != "" {
					expected = tt.ocean
				}
				visualCheck(t, t.Name(), buf.String(), expected)
			})
		}
	}
}

// The text of a hidden column does not widen a column with a fixed width, and
// does not make the table wider than MaxWidth.
func TestAutoHideMergeTextKeepsLimits(t *testing.T) {
	tests := []struct {
		name     string
		option   tablewriter.Option
		header   []string
		row      []string
		footer   []string
		expected string
	}{
		{
			name:   "ColumnWidth",
			option: tablewriter.WithColumnWidths(tw.NewMapper[int, int]().Set(0, 4)),
			header: []string{"ID", "Note", "Qty"},
			row:    []string{"1", "", "40"},
			footer: []string{"", "Total", "40"},
			expected: `
┌────┬─────┐
│ ID │ Qty │
├────┼─────┤
│ 1  │ 40  │
├────┼─────┤
│ To │  40 │
└────┴─────┘
`,
		},
		{
			name:   "MaxWidth",
			option: tablewriter.WithMaxWidth(12),
			header: []string{"A", "B", "C", "D", "E"},
			row:    []string{"1", "2", "3", "4", ""},
			footer: []string{"", "", "", "", "Total amount"},
			expected: `
┌──┬─┬─┬───┐
│  │ │ │ D │
├──┼─┼─┼───┤
│  │ │ │ 4 │
├──┴─┴─┴───┤
│ Total am │
└──────────┘
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf,
				tablewriter.WithAutoHide(tw.On),
				tablewriter.WithHeaderAutoFormat(tw.Off),
				tablewriter.WithFooterMergeMode(tw.MergeHorizontal),
				tt.option,
			)
			table.Header(tt.header)
			if err := table.Append(tt.row); err != nil {
				t.Fatal(err)
			}
			table.Footer(tt.footer)
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			visualCheck(t, t.Name(), buf.String(), tt.expected)
		})
	}
}

func TestAutoHideWithMergedCells(t *testing.T) {
	tests := []struct {
		name     string
		mode     int
		header   []string
		rows     [][]string
		expected string
	}{
		{
			name:   "Horizontal",
			mode:   tw.MergeHorizontal,
			header: []string{"Group", "Group", "Notes", "Value"},
			rows:   [][]string{{"Group", "Group", "", "Value"}, {"Other", "Other", "", "Result"}},
			expected: "\n        ┌───────┬───────┬────────┐\n" +
				"        │ GROUP │ GROUP │ VALUE  │\n        ├───────┴───────┼────────┤\n" +
				"        │ Group         │ Value  │\n        │ Other         │ Result │\n        └───────────────┴────────┘\n",
		},
		{
			name:   "Vertical",
			mode:   tw.MergeVertical,
			header: []string{"Group", "Notes", "Value"},
			rows:   [][]string{{"Group", "", "Value"}, {"Group", "", "Result"}},
			expected: "\n        ┌───────┬────────┐\n        │ GROUP │ VALUE  │\n" +
				"        ├───────┼────────┤\n        │ Group │ Value  │\n        │       │ Result │\n" +
				"        └───────┴────────┘\n",
		},
	}
	renderers := []struct {
		name string
		new  func() tw.Renderer
	}{
		{"Blueprint", func() tw.Renderer { return renderer.NewBlueprint() }},
		{"Colorized", func() tw.Renderer { return renderer.NewColorized() }},
		{"Ocean", func() tw.Renderer { return renderer.NewOcean() }},
	}

	for _, r := range renderers {
		for _, tt := range tests {
			t.Run(r.name+"/"+tt.name, func(t *testing.T) {
				var buf bytes.Buffer
				table := tablewriter.NewTable(&buf,
					tablewriter.WithConfig(tablewriter.Config{
						Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tt.mode}},
					}),
					tablewriter.WithAutoHide(tw.On),
					tablewriter.WithRenderer(r.new()),
				)
				table.Header(tt.header)
				table.Bulk(tt.rows)
				table.Render()
				if !visualCheck(t, "AutoHideMerge_"+r.name+"_"+tt.name, buf.String(), tt.expected) {
					t.Error(table.Debug())
				}
			})
		}
	}
}

func TestConfigAutoHideDefault(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)

	// Use the new exported Config() method
	cfg := table.Config()
	if cfg.Behavior.AutoHide.Enabled() {
		t.Errorf("Expected AutoHide default to be false, got true")
	}
}

func TestControl(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"No", "Age", "    City"},
		{"    1", "25", "New York"},
		{"2", "30", "x"},
		{"       3", "28", "     Lagos"},
	}
	t.Run("Trim", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf,
			tablewriter.WithDebug(false),
			tablewriter.WithTrimSpace(tw.On),
			tablewriter.WithHeaderControl(tw.Control{Hide: tw.On}),
		)
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
		┌───┬────┬──────────┐
		│ 1 │ 25 │ New York │
		│ 2 │ 30 │ x        │
		│ 3 │ 28 │ Lagos    │
		└───┴────┴──────────┘

`
		if !visualCheck(t, "UnicodeTableRendering", buf.String(), expected) {
			t.Log(table.Debug())
		}
	})

	t.Run("NoTrim", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf,
			tablewriter.WithTrimSpace(tw.On),
			tablewriter.WithHeaderControl(tw.Control{Hide: tw.Off}),
		)
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
	┌────┬─────┬──────────┐
	│ NO │ AGE │   CITY   │
	├────┼─────┼──────────┤
	│ 1  │ 25  │ New York │
	│ 2  │ 30  │ x        │
	│ 3  │ 28  │ Lagos    │
	└────┴─────┴──────────┘


`
		if !visualCheck(t, "UnicodeTableRendering", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}

func TestEmojiTable(t *testing.T) {
	// Original Boston Test: every line of the table has to be the same width,
	// borders included.
	t.Run("Cityscape", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(true))
		table.Header([]string{"Name 😺", "Age 🎂", "City 🌍"})
		data := [][]string{
			{"Alice 😊", "25", "New York 🌆"},
			{"Bob 😎", "30", "Boston 🏙️"},
			{"Charlie 🤓", "28", "Tokyo 🗼"},
		}
		table.Bulk(data)
		table.Footer([]string{"", "Total 👥", "3"})
		table.Configure(func(config *tablewriter.Config) {
			config.Row.Alignment.Global = tw.AlignLeft
			config.Footer.Alignment.Global = tw.AlignRight
		})
		table.Render()

		expected := `
┌────────────┬──────────┬─────────────┐
│  NAME 😺   │  AGE 🎂  │   CITY 🌍   │
├────────────┼──────────┼─────────────┤
│ Alice 😊   │ 25       │ New York 🌆 │
│ Bob 😎     │ 30       │ Boston 🏙️   │
│ Charlie 🤓 │ 28       │ Tokyo 🗼    │
├────────────┼──────────┼─────────────┤
│            │ Total 👥 │           3 │
└────────────┴──────────┴─────────────┘
`
		if !visualCheck(t, "Cityscape", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	// New Test: Common Emojis
	// This verifies if standard faces/objects also calculate as Width 1
	// causing the "extra space" visual effect in the padding.
	t.Run("CommonEmojis", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf)
		// "Status" is 6 chars wide.
		// "Icon" is 4 chars wide.
		table.Header([]string{"Item", "Status", "Icon"})

		table.Append([]string{"Work", "Done", "✅"})   // Check mark
		table.Append([]string{"Happy", "Great", "😀"}) // Grinning Face
		table.Append([]string{"Food", "Yum", "🍕"})    // Pizza
		table.Append([]string{"Tech", "Fast", "🚀"})   // Rocket

		table.Render()
		expected := `
┌───────┬────────┬──────┐
│ ITEM  │ STATUS │ ICON │
├───────┼────────┼──────┤
│ Work  │ Done   │ ✅   │
│ Happy │ Great  │ 😀   │
│ Food  │ Yum    │ 🍕   │
│ Tech  │ Fast   │ 🚀   │
└───────┴────────┴──────┘
`

		if !visualCheck(t, "CommonEmojis", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}

func TestFilterMasking(t *testing.T) {
	tests := []struct {
		name     string
		filter   tw.Filter
		data     [][]string
		expected string
	}{
		{
			name:   "MaskEmail",
			filter: MaskEmail,
			data: [][]string{
				{"Alice", "alice@example.com", "25"},
				{"Bob", "bob.test@domain.org", "30"},
			},
			expected: `
        ┌───────┬─────────────────────┬─────┐
        │ NAME  │        EMAIL        │ AGE │
        ├───────┼─────────────────────┼─────┤
        │ Alice │ a****@example.com   │ 25  │
        │ Bob   │ b*******@domain.org │ 30  │
        └───────┴─────────────────────┴─────┘
`,
		},
		{
			name:   "MaskPassword",
			filter: MaskPassword,
			data: [][]string{
				{"Alice", "secretpassword", "25"},
				{"Bob", "pass1234", "30"},
			},
			expected: `
        ┌───────┬────────────────┬─────┐
        │ NAME  │    PASSWORD    │ AGE │
        ├───────┼────────────────┼─────┤
        │ Alice │ ************** │ 25  │
        │ Bob   │ ********       │ 30  │
        └───────┴────────────────┴─────┘
`,
		},
		{
			name:   "MaskCard",
			filter: MaskCard,
			data: [][]string{
				{"Alice", "4111-1111-1111-1111", "25"},
				{"Bob", "5105105105105100", "30"},
			},
			expected: `
        ┌───────┬─────────────────────┬─────┐
        │ NAME  │     CREDIT CARD     │ AGE │
        ├───────┼─────────────────────┼─────┤
        │ Alice │ ****-****-****-1111 │ 25  │
        │ Bob   │ 5105105105105100    │ 30  │
        └───────┴─────────────────────┴─────┘
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf, tablewriter.WithConfig(tablewriter.Config{
				Header: tw.CellConfig{
					Formatting: tw.CellFormatting{AutoFormat: tw.On},
					Alignment:  tw.CellAlignment{Global: tw.AlignCenter},
					Padding:    tw.CellPadding{Global: tw.Padding{Left: " ", Right: " "}},
				},
				Row: tw.CellConfig{
					Alignment: tw.CellAlignment{Global: tw.AlignLeft},
					Padding:   tw.CellPadding{Global: tw.Padding{Left: " ", Right: " "}},
					Filter: tw.CellFilter{
						Global: tt.filter,
					},
				},
			}))
			header := []string{"Name", tt.name, "Age"}
			switch tt.name {
			case "MaskEmail":
				header[1] = "Email"
			case "MaskPassword":
				header[1] = "Password"
			case "MaskCard":
				header[1] = "Credit Card"
			}
			table.Header(header)
			table.Bulk(tt.data)
			table.Render()

			if !visualCheck(t, tt.name, buf.String(), tt.expected) {
				t.Error(table.Debug())
			}
		})
	}
}

// Hiding the header or footer works whether it is asked for before or after
// the content is set.
func TestHideHeaderFooterAfterContent(t *testing.T) {
	t.Run("header hidden with Configure", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Configure(func(cfg *tablewriter.Config) { cfg.Behavior.Header.Hide = tw.On })
		renderHidden(t, table, &buf, "header", hideNoHeader)
	})

	t.Run("footer hidden with Configure", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Configure(func(cfg *tablewriter.Config) { cfg.Behavior.Footer.Hide = tw.On })
		renderHidden(t, table, &buf, "footer", hideNoFooter)
	})

	t.Run("both hidden with Options", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Options(
			tablewriter.WithHeaderControl(tw.Control{Hide: tw.On}),
			tablewriter.WithFooterControl(tw.Control{Hide: tw.On}))
		renderHidden(t, table, &buf, "both", hideNeither)
	})

	t.Run("shown again", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf)
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Behavior.Header.Hide = tw.On
			cfg.Behavior.Footer.Hide = tw.On
		})
		renderHidden(t, table, &buf, "hidden", hideNeither)
		table.Configure(func(cfg *tablewriter.Config) {
			cfg.Behavior.Header.Hide = tw.Off
			cfg.Behavior.Footer.Hide = tw.Off
		})
		renderHidden(t, table, &buf, "shown", hideFull)
	})

	t.Run("hidden before content, as before", func(t *testing.T) {
		var buf bytes.Buffer
		table := hideTable(&buf,
			tablewriter.WithHeaderControl(tw.Control{Hide: tw.On}),
			tablewriter.WithFooterControl(tw.Control{Hide: tw.On}))
		renderHidden(t, table, &buf, "option first", hideNeither)
	})
}

func TestMasterClass(t *testing.T) {
	var buf bytes.Buffer
	littleConfig := tablewriter.Config{
		MaxWidth: 30,
		Row: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignCenter},
			Padding: tw.CellPadding{
				Global: tw.Padding{Left: tw.Skip, Right: tw.Skip, Top: tw.Skip, Bottom: tw.Skip},
			},
		},
	}

	bigConfig := tablewriter.Config{
		MaxWidth: 50,
		Header: tw.CellConfig{Formatting: tw.CellFormatting{
			AutoWrap: tw.WrapTruncate,
		}},
		Row: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignCenter},
			Padding: tw.CellPadding{
				Global: tw.Padding{Left: tw.Skip, Right: tw.Skip, Top: tw.Skip, Bottom: tw.Skip},
			},
		},
	}

	little := func(s string) string {
		var b bytes.Buffer
		table := tablewriter.NewTable(&b,
			tablewriter.WithConfig(littleConfig),
			tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
				Borders: tw.BorderNone,
				Settings: tw.Settings{
					Separators: tw.Separators{
						ShowHeader:     tw.Off,
						ShowFooter:     tw.Off,
						BetweenRows:    tw.On,
						BetweenColumns: tw.Off,
					},
					Lines: tw.Lines{
						ShowTop:        tw.Off,
						ShowBottom:     tw.Off,
						ShowHeaderLine: tw.Off,
						ShowFooterLine: tw.On,
					},
				},
			})),
		)
		table.Append([]string{s, s})
		table.Append([]string{s, s})
		table.Render()

		return b.String()
	}

	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(bigConfig),
		tablewriter.WithDebug(true),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Borders: tw.BorderNone,
			Settings: tw.Settings{
				Separators: tw.Separators{
					ShowHeader:     tw.Off,
					ShowFooter:     tw.Off,
					BetweenRows:    tw.Off,
					BetweenColumns: tw.On,
				},
				Lines: tw.Lines{
					ShowTop:        tw.Off,
					ShowBottom:     tw.Off,
					ShowHeaderLine: tw.Off,
					ShowFooterLine: tw.Off,
				},
			},
		})),
	)
	table.Append([]string{little("A"), little("B")})
	table.Append([]string{little("C"), little("D")})
	table.Render()

	expected := `
          A A   │  B B   
         ────── │ ────── 
          A A   │  B B   
          C C   │  D D   
         ────── │ ────── 
          C C   │  D D  
`
	if !visualCheck(t, "Master Class", buf.String(), expected) {
		t.Error(table.Debug())
	}
}

func TestPadding(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"Column A", "Column B"},
		{"aaaaa", "bbbbb"},
		{"a", "b"},
	}

	alignments := tw.Alignment{
		tw.AlignDefault,
		tw.AlignRight,
	}

	t.Run("Right", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(
			&buf,
			tablewriter.WithRendition(tw.Rendition{
				Borders: tw.BorderNone,
				Settings: tw.Settings{
					Lines:      tw.LinesNone,
					Separators: tw.SeparatorsNone,
				},
			}),
			tablewriter.WithPadding(tw.Padding{
				Left:      "",
				Right:     ">",
				Overwrite: true,
			}),
			tablewriter.WithHeaderAutoFormat(tw.Off),
			tablewriter.WithAlignment(alignments),
			tablewriter.WithDebug(true),
		)

		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
		Column A>Column B>
		aaaaa>>>>   bbbbb>
		a>>>>>>>>       b>
`
		if !visualCheck(t, "UnicodeTableRendering", buf.String(), expected) {
			t.Log(table.Debug())
		}
	})

	t.Run("Space", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(
			&buf,
			tablewriter.WithRendition(tw.Rendition{
				Borders: tw.BorderNone,
				Settings: tw.Settings{
					Lines:      tw.LinesNone,
					Separators: tw.SeparatorsNone,
				},
			}),
			tablewriter.WithPadding(tw.Padding{
				Left:      "",
				Right:     "  ",
				Overwrite: true,
			}),
			tablewriter.WithHeaderAutoFormat(tw.Off),
			tablewriter.WithAlignment(alignments),
			tablewriter.WithDebug(true),
		)

		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
		Column A  Column B  
		aaaaa        bbbbb  
		a                b
`
		if !visualCheck(t, "UnicodeTableRendering", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}

func TestSpaces(t *testing.T) {
	var buf bytes.Buffer
	data := [][]string{
		{"No", "Age", "    City"},
		{"    1", "25", "New York"},
		{"2", "30", "x"},
		{"       3", "28", "     Lagos"},
	}
	t.Run("Trim", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithDebug(false), tablewriter.WithTrimSpace(tw.On))
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
           ┌────┬─────┬──────────┐
           │ NO │ AGE │   CITY   │
           ├────┼─────┼──────────┤
           │ 1  │ 25  │ New York │
           │ 2  │ 30  │ x        │
           │ 3  │ 28  │ Lagos    │
           └────┴─────┴──────────┘
`
		if !visualCheck(t, "UnicodeTableRendering", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	t.Run("NoTrim", func(t *testing.T) {
		buf.Reset()
		table := tablewriter.NewTable(&buf, tablewriter.WithTrimSpace(tw.Off))
		table.Header(data[0])
		table.Bulk(data[1:])
		table.Render()

		expected := `
       ┌──────────┬─────┬────────────┐
       │    NO    │ AGE │    CITY    │
       ├──────────┼─────┼────────────┤
       │     1    │ 25  │ New York   │
       │ 2        │ 30  │ x          │
       │        3 │ 28  │      Lagos │
       └──────────┴─────┴────────────┘

`
		visualCheck(t, "UnicodeTableRendering", buf.String(), expected)
	})
}

func TestUnicodeTableDefault(t *testing.T) {
	// Original test case: Mixed ASCII, Latin-1, Emoji/Symbols, and Devanagari
	t.Run("Mixed", func(t *testing.T) {
		var buf bytes.Buffer

		table := tablewriter.NewTable(&buf)
		table.Header([]string{"Name", "Age", "City"})
		table.Append([]string{"Alice", "25", "New York"})
		table.Append([]string{"Bøb", "30", "Tōkyō"})    // Contains ø and ō
		table.Append([]string{"José", "28", "México"}) // Contains é and accented e (e + combining acute)
		table.Append([]string{"张三", "35", "北京"})        // Chinese characters
		table.Append([]string{"अनु", "40", "मुंबई"})    // Devanagari script
		table.Render()

		expected := `
┌───────┬─────┬──────────┐
│ NAME  │ AGE │   CITY   │
├───────┼─────┼──────────┤
│ Alice │ 25  │ New York │
│ Bøb   │ 30  │ Tōkyō    │
│ José  │ 28  │ México   │
│ 张三  │ 35  │ 北京     │
│ अनु    │ 40  │ मुंबई      │
└───────┴─────┴──────────┘
`
		if !visualCheck(t, "UnicodeTableRendering_Mixed", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})

	// New test case: 100% Wide Characters (Chinese)
	// This verifies alignment when every single character is Double Width (2 cells).
	t.Run("PureChinese", func(t *testing.T) {
		var buf bytes.Buffer

		table := tablewriter.NewTable(&buf)
		// Headers: Name, Age, Hometown
		table.Header([]string{"姓名", "年龄", "籍贯"})

		// Row 1: Zhang San, Twenty-Five, Beijing
		table.Append([]string{"张三", "二十五", "北京"})

		// Row 2: Li Si, Thirty, Shanghai
		// Note: "三十" (30) is 2 chars (4 width), "二十五" (25) is 3 chars (6 width).
		// This forces alignment padding on the "30" cell.
		table.Append([]string{"李四", "三十", "上海"})

		table.Render()

		// Logic:
		// Col 1: Max width 4 ("张三"). Visual: 1 space + 4 content + 1 space = 6.
		// Col 2: Max width 6 ("二十五"). Visual: 1 space + 6 content + 1 space = 8.
		// Col 3: Max width 4 ("北京"). Visual: 1 space + 4 content + 1 space = 6.
		// "三十" needs 2 extra spaces padding to match "二十五".
		expected := `
┌──────┬────────┬──────┐
│ 姓名 │  年龄  │ 籍贯 │
├──────┼────────┼──────┤
│ 张三 │ 二十五 │ 北京 │
│ 李四 │ 三十   │ 上海 │
└──────┴────────┴──────┘
`
		if !visualCheck(t, "UnicodeTableRendering_PureChinese", buf.String(), expected) {
			t.Error(table.Debug())
		}
	})
}
