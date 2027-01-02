package tablewriter

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twcache"
	"github.com/olekukonko/tablewriter/tw"
)

type recordingStringerCache struct {
	twcache.Cache[reflect.Type, reflect.Value]
	adds, purges int
}

func (c *recordingStringerCache) Add(k reflect.Type, v reflect.Value) bool {
	c.adds++
	return c.Cache.Add(k, v)
}

func (c *recordingStringerCache) Purge() {
	c.purges++
	c.Cache.Purge()
}

type pointerFormatter struct{ text string }

func (f *pointerFormatter) Format() string { return f.text }

// Helper to get a fresh default CellConfig for a section.
// This uses the defaultConfig() function from the tablewriter package.
func getTestSectionDefaultConfig(section string) tw.CellConfig {
	fullDefaultCfg := defaultConfig()
	switch section {
	case "header":
		return fullDefaultCfg.Header
	case "row":
		return fullDefaultCfg.Row
	case "footer":
		return fullDefaultCfg.Footer
	default:
		return fullDefaultCfg.Row
	}
}

// TestAppendNilStringerAndFormatterCells checks that nil entries and nil
// pointers in []fmt.Stringer and []tw.Formatter rows render as empty cells,
// like they do in []any rows, instead of panicking.
func TestAppendNilStringerAndFormatterCells(t *testing.T) {
	date := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	var nilTime *time.Time
	var nilFormatter *pointerFormatter
	tests := []struct {
		name  string
		input any
		want  []string
	}{
		{"stringer slice", []fmt.Stringer{date, nilTime, nil}, []string{date.String(), "", ""}},
		{"formatter slice", []tw.Formatter{&pointerFormatter{"x"}, nilFormatter, nil}, []string{"x", "", ""}},
		{"single nil stringer", nilTime, []string{""}},
		{"single nil formatter", nilFormatter, []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := NewTable(&bytes.Buffer{})
			if err := table.Append(tt.input); err != nil {
				t.Fatalf("Append failed: %v", err)
			}
			if !reflect.DeepEqual(table.rows[0], tt.want) {
				t.Errorf("cells = %q, want %q", table.rows[0], tt.want)
			}
			if err := table.Render(); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
		})
	}
}

// TestCallStringerConcurrent tests the convertToStringer function under concurrent access.
// It verifies thread-safety of the stringer cache with multiple goroutines.
func TestAppendReusedStringerBuffer(t *testing.T) {
	var buf bytes.Buffer
	row := make([]string, 1)
	table := NewTable(&buf, WithStringer(func(n int) []string {
		row[0] = fmt.Sprintf("item%d", n)
		return row
	}))
	for _, n := range []int{1, 2} {
		if err := table.Append(n); err != nil {
			t.Fatal(err)
		}
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "item1") || !strings.Contains(buf.String(), "item2") {
		t.Fatalf("expected both items, got %q", buf.String())
	}
}

func TestAppendVariadicStringer(t *testing.T) {
	type item string
	table := NewTable(nil, WithStringer(func(items ...item) []string {
		return []string{string(items[0]), string(items[1])}
	}))
	for i := 0; i < 2; i++ {
		if err := table.Append([]item{"left", "right"}); err != nil {
			t.Fatal(err)
		}
		if row := table.rows[i]; len(row) != 2 || row[0] != "left" || row[1] != "right" {
			t.Fatalf("unexpected row %v", row)
		}
	}
}

func TestAutoHeaderPreservesReader(t *testing.T) {
	type Details struct{ Message *strings.Reader }
	type Row struct{ Details }
	table := NewTable(nil)
	table.Configure(func(cfg *Config) { cfg.Behavior.Structs.AutoHeader = tw.On })
	if err := table.Bulk([]Row{{Details{strings.NewReader("first")}}, {Details{strings.NewReader("second")}}}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"first", "second"} {
		if got := table.rows[i][0]; got != want {
			t.Errorf("row %d = %q, want %q", i, got, want)
		}
	}
}

// TestBuildPaddingLineContents tests the buildPaddingLineContents function with various configurations.
// It verifies padding line construction with different widths and merge states.
func TestBuildPaddingLineContents(t *testing.T) {
	table := NewTable(os.Stdout)
	widths := tw.NewMapper[int, int]()
	widths.Set(0, 5)
	widths.Set(1, 10)
	merges := map[int]tw.MergeState{
		1: {Horizontal: tw.MergeStateOption{Present: true, Start: false}},
	}
	t.Run("Basic Padding", func(t *testing.T) {
		line := table.buildPaddingLineContents("-", widths, 2, nil)
		expected := []string{"-----", "----------"}
		if !reflect.DeepEqual(line, expected) {
			t.Errorf("Expected %v, got %v", expected, line)
		}
	})
	t.Run("With Merge", func(t *testing.T) {
		line := table.buildPaddingLineContents("-", widths, 2, merges)
		expected := []string{"-----", ""}
		if !reflect.DeepEqual(line, expected) {
			t.Errorf("Expected %v, got %v", expected, line)
		}
	})
	t.Run("Zero Width", func(t *testing.T) {
		widths.Set(0, 0)
		line := table.buildPaddingLineContents("-", widths, 2, nil)
		expected := []string{"", "----------"}
		if !reflect.DeepEqual(line, expected) {
			t.Errorf("Expected %v, got %v", expected, line)
		}
	})
}

func TestBulkNilEmbeddedPointer(t *testing.T) {
	type Location struct {
		Zip    int
		Hidden string `tw:"-"`
	}
	type Details struct {
		City string `tw:"name=Town"`
		*Location
	}
	type Row struct {
		Name string
		*Details
		Status string `tw:"align=right"`
	}
	alice := Row{"Alice", &Details{"Paris", &Location{75000, "hidden"}}, "active"}
	bob := Row{Name: "Bob", Status: "inactive"}
	for _, rows := range [][]Row{{alice, bob}, {bob, alice}} {
		tbl := NewTable(nil)
		tbl.Configure(func(cfg *Config) { cfg.Behavior.Structs.AutoHeader = tw.On })
		if err := tbl.Bulk(rows); err != nil {
			t.Fatal(err)
		}
		for i, row := range rows {
			want := []string{"Bob", "", "", "inactive"}
			if row.Name == "Alice" {
				want = []string{"Alice", "Paris", "75000", "active"}
			}
			if !reflect.DeepEqual(tbl.rows[i], want) {
				t.Errorf("row %d = %q, want %q", i, tbl.rows[i], want)
			}
		}
		headers := tbl.extractHeadersFromStruct(bob)
		if want := []string{"NAME", "Town", "ZIP", "STATUS"}; !reflect.DeepEqual(headers, want) {
			t.Errorf("headers = %q, want %q", headers, want)
		}
		if got := tbl.config.Row.Alignment.PerColumn; len(got) != 4 || got[3] != tw.AlignRight {
			t.Errorf("alignment = %v", got)
		}
	}
}

// TestCalculateContentMaxWidth tests the calculateContentMaxWidth function in batch and streaming modes.
// It verifies width calculations with various constraints and padding settings.
func TestCalculateContentMaxWidth(t *testing.T) {
	table := NewTable(os.Stdout)
	config := tw.CellConfig{
		Formatting: tw.CellFormatting{
			AutoWrap:   tw.WrapTruncate,
			Alignment:  tw.AlignLeft,
			AutoFormat: tw.Off,
		},
		ColMaxWidths: tw.CellWidth{Global: 10},
		Padding: tw.CellPadding{
			Global: tw.Padding{Left: " ", Right: " "},
		},
	}

	t.Run("Batch Mode with MaxWidth", func(t *testing.T) {
		// Ensure streaming is disabled for this run
		table.config.Stream.Enable = false
		table.hasPrinted = false

		// New signature: (colIdx, config, padLeft, padRight, numCols, resolvedWidths)
		got := table.calculateContentMaxWidth(0, config, 1, 1, nil)
		if got != 8 { // 10 - 1 (left) - 1 (right)
			t.Errorf("Expected width 8, got %d", got)
		}
	})

	t.Run("Streaming Mode", func(t *testing.T) {
		// Update to use the new tw.Mapper type instead of native map
		table.streamWidths = tw.NewMapper[int, int]()
		table.streamWidths.Set(0, 12)

		// Enable streaming state internally
		table.config.Stream.Enable = true
		table.hasPrinted = true

		got := table.calculateContentMaxWidth(0, config, 1, 1, nil)
		if got != 10 { // 12 - 1 (left) - 1 (right)
			t.Errorf("Expected width 10, got %d", got)
		}
	})

	t.Run("No Constraint in Batch", func(t *testing.T) {
		config.ColMaxWidths.Global = 0

		// Reset streaming state
		table.config.Stream.Enable = false
		table.hasPrinted = false

		got := table.calculateContentMaxWidth(0, config, 1, 1, nil)
		if got != 0 {
			t.Errorf("Expected width 0, got %d", got)
		}
	})
}

// TestCallbacks tests the CellCallbacks functionality with the hybrid configuration approach.
// It verifies callbacks are triggered during rendering using WithConfig, Configure, and ConfigBuilder.
func TestCallbacks(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(*Table) // How to configure the table
		expectedGlob int          // Expected global callback count
		expectedCol0 int          // Expected column 0 callback count
	}{
		// Test case: Using WithConfig Option
		{
			name: "WithConfig",
			setup: func(t *Table) {
				t.Header([]string{"Name", "Email", "Age"})
				t.Append([]string{"Alice", "alice@example.com", "25"})
			},
			expectedGlob: 1, // One header line
			expectedCol0: 1, // One callback for column 0
		},
		// Test case: Using Configure method
		{
			name: "Configure",
			setup: func(t *Table) {
				t.Configure(func(cfg *Config) {
					cfg.Header.Callbacks = tw.CellCallbacks{
						Global: t.config.Header.Callbacks.Global, // Preserve from base
						PerColumn: []func(){
							t.config.Header.Callbacks.PerColumn[0], // Preserve column 0
							nil,
							nil,
						},
					}
				})
				t.Header([]string{"Name", "Email", "Age"})
				t.Append([]string{"Bob", "bob@example.com", "30"})
			},
			expectedGlob: 1,
			expectedCol0: 1,
		},
		// Test case: Using ConfigBuilder
		{
			name: "ConfigBuilder",
			setup: func(t *Table) {
				config := NewConfigBuilder().
					Header().
					Build().
					Build()
				t.config = mergeConfig(t.config, config) // Apply builder config
				t.Header([]string{"Name", "Email", "Age"})
				t.Append([]string{"Charlie", "charlie@example.com", "35"})
			},
			expectedGlob: 1,
			expectedCol0: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			globalCount := 0
			col0Count := 0

			// Base configuration with callbacks
			baseConfig := Config{
				Header: tw.CellConfig{
					Callbacks: tw.CellCallbacks{
						Global: func() { globalCount++ },
						PerColumn: []func(){
							func() { col0Count++ }, // Callback for column 0
							nil,
							nil,
						},
					},
				},
			}

			// Create table with base config
			table := NewTable(&buf, WithConfig(baseConfig))

			// Apply test-specific setup
			tt.setup(table)

			// Render to trigger callbacks
			table.Render()

			// Verify callback counts
			if globalCount != tt.expectedGlob {
				t.Errorf("%s: Expected global callback to run %d time(s), got %d", tt.name, tt.expectedGlob, globalCount)
			}
			if col0Count != tt.expectedCol0 {
				t.Errorf("%s: Expected column 0 callback to run %d time(s), got %d", tt.name, tt.expectedCol0, col0Count)
			}
		})
	}
}

// TestCallStringer tests the convertToStringer function with caching enabled and disabled.
// It verifies stringer invocation and cache behavior for custom types.
func TestCallStringer(t *testing.T) {
	table := &Table{
		logger:        ll.New("test").Disable(),
		stringer:      func(s interface{}) []string { return []string{fmt.Sprintf("%v", s)} },
		stringerCache: twcache.NewLRU[reflect.Type, reflect.Value](tw.DefaultCacheStringCapacity),
	}
	input := struct{ Name string }{Name: "test"}
	cells, err := table.convertToStringer(input)
	if err != nil {
		t.Errorf("convertToStringer failed: %v", err)
	}
	if len(cells) != 1 || cells[0] != "{test}" {
		t.Errorf("convertToStringer returned unexpected cells: %v", cells)
	}

	// Test cache hit
	cells, err = table.convertToStringer(input)
	if err != nil {
		t.Errorf("convertToStringer failed on cache hit: %v", err)
	}
	if len(cells) != 1 || cells[0] != "{test}" {
		t.Errorf("convertToStringer returned unexpected cells on cache hit: %v", cells)
	}

	// Test disabled cache
	cells, err = table.convertToStringer(input)
	if err != nil {
		t.Errorf("convertToStringer failed without cache: %v", err)
	}
	if len(cells) != 1 || cells[0] != "{test}" {
		t.Errorf("convertToStringer returned unexpected cells without cache: %v", cells)
	}
}

func TestCallStringerConcurrent(t *testing.T) {
	table := &Table{
		logger:        ll.New("test").Disable(),
		stringer:      func(s interface{}) []string { return []string{fmt.Sprintf("%v", s)} },
		stringerCache: twcache.NewLRU[reflect.Type, reflect.Value](tw.DefaultCacheStringCapacity),
	}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			input := struct{ ID int }{ID: i}
			cells, err := table.convertToStringer(input)
			if err != nil {
				t.Errorf("convertToStringer failed for ID %d: %v", i, err)
			}
			expected := fmt.Sprintf("{%d}", i)
			if len(cells) != 1 || cells[0] != expected {
				t.Errorf("convertToStringer returned unexpected cells for ID %d: got %v, want [%s]", i, cells, expected)
			}
		}(i)
	}
	wg.Wait()
}

// TestConvertToString tests the convertToString function with various input types.
// It verifies correct string conversion for nil, strings, SQL null types, and errors.
func TestConvertToString(t *testing.T) {
	table := &Table{logger: ll.New("test").Disable()}
	type namedByte byte
	rawJSON := json.RawMessage(`{"a":1}`)
	var nilJSON json.RawMessage
	tests := []struct {
		input    interface{}
		expected string
	}{
		{nil, ""},
		{"test", "test"},
		{[]byte("bytes"), "bytes"},
		{json.RawMessage(`{"a":1}`), `{"a":1}`},
		{&rawJSON, `{"a":1}`},
		{json.RawMessage(nil), ""},
		{json.RawMessage("null"), "null"},
		{&nilJSON, ""},
		{(*json.RawMessage)(nil), ""},
		{sql.Null[json.RawMessage]{Valid: true}, ""},
		{sql.RawBytes("raw"), "raw"},
		{sql.Null[json.RawMessage]{V: rawJSON, Valid: true}, `{"a":1}`},
		{net.IPv4(10, 0, 0, 1), "10.0.0.1"},
		{[]namedByte{1, 2}, "[1 2]"},
		{errors.New("err"), "err"},
		{sql.NullString{String: "valid", Valid: true}, "valid"},
		{sql.NullString{Valid: false}, ""},
		{sql.NullInt64{Int64: 64, Valid: true}, "64"},
		{sql.NullInt64{Valid: false}, ""},
		{sql.NullInt32{Int32: 32, Valid: true}, "32"},
		{sql.NullInt32{Valid: false}, ""},
		{sql.NullInt16{Int16: 16, Valid: true}, "16"},
		{sql.NullInt16{Valid: false}, ""},
		{sql.NullByte{Byte: 8, Valid: true}, "8"},
		{sql.NullByte{Valid: false}, ""},
		{sql.NullFloat64{Float64: 3.14, Valid: true}, "3.14"},
		{sql.NullFloat64{Valid: false}, ""},
		{sql.NullBool{Bool: true, Valid: true}, "true"},
		{sql.NullBool{Valid: false}, ""},
		{&sql.NullInt32{Int32: 42, Valid: true}, "42"},
		{&sql.NullInt32{Valid: false}, ""},
		{(*sql.NullInt32)(nil), ""},
		{&sql.NullByte{Byte: 255, Valid: true}, "255"},
		{&sql.NullByte{Valid: false}, ""},
		{(*sql.NullByte)(nil), ""},
		{sql.Null[string]{V: "valid", Valid: true}, "valid"},
		{sql.Null[string]{Valid: false}, ""},
		{sql.Null[int]{V: 42, Valid: true}, "42"},
		{sql.Null[int]{Valid: false}, ""},
		{sql.Null[float64]{V: 3.14, Valid: true}, "3.14"},
		{sql.Null[bool]{V: true, Valid: true}, "true"},
		{sql.Null[time.Time]{V: time.Unix(0, 0).UTC(), Valid: true}, "1970-01-01 00:00:00 +0000 UTC"},
		{sql.Null[time.Time]{Valid: false}, ""},
		{&sql.Null[string]{V: "ptr", Valid: true}, "ptr"},
		{&sql.Null[string]{Valid: false}, ""},
		{(*sql.Null[string])(nil), ""},
	}
	for _, tt := range tests {
		result := table.convertToString(tt.input)
		if tt.expected != result {
			t.Errorf("ConvertToString: expected %v, got '%v'", tt.expected, result)
		}
	}
}

// TestEnsureStreamWidthsCalculated tests the ensureStreamWidthsCalculated function.
// It verifies stream width initialization in streaming mode with various inputs.
func TestEnsureStreamWidthsCalculated(t *testing.T) {
	table := NewTable(os.Stdout, WithStreaming(tw.StreamConfig{Enable: true}))
	sampleData := []string{"A", "B"}
	config := tw.CellConfig{}
	t.Run("Already Initialized", func(t *testing.T) {
		table.streamWidths = tw.NewMapper[int, int]().Set(0, 5).Set(1, 5)
		table.streamNumCols = 2
		err := table.ensureStreamWidthsCalculated(sampleData, config)
		if err != nil {
			t.Errorf("Expected nil, got %v", err)
		}
	})
	t.Run("Initialize New", func(t *testing.T) {
		table.streamWidths = nil
		table.streamNumCols = 0
		err := table.ensureStreamWidthsCalculated(sampleData, config)
		if err != nil {
			t.Errorf("Expected nil, got %v", err)
		}
		if table.streamNumCols != 2 {
			t.Errorf("Expected streamNumCols=2, got %d", table.streamNumCols)
		}
		if table.streamWidths.Len() < 2 {
			t.Errorf("Expected at least 2 widths, got %d", table.streamWidths.Len())
		}
	})
	t.Run("Zero Columns", func(t *testing.T) {
		table.streamWidths = nil
		table.streamNumCols = 0
		err := table.ensureStreamWidthsCalculated([]string{}, config)
		if err == nil || err.Error() != "failed to determine column count for streaming" {
			t.Errorf("Expected error for zero columns, got %v", err)
		}
	})
}

func TestExtractFieldsAndValuesFromStruct_NilPointer(t *testing.T) {
	tbl := NewTable(nil)
	type S struct{ A string }

	var nilPtr *S
	headers, values := tbl.extractFieldsAndValuesFromStruct(nilPtr)
	if headers != nil || values != nil {
		t.Errorf("expected nil, nil for a nil pointer, got headers=%#v values=%#v", headers, values)
	}
}

func TestExtractFieldsAndValuesFromStruct_NonStruct(t *testing.T) {
	tbl := NewTable(nil)
	headers, values := tbl.extractFieldsAndValuesFromStruct(42)
	if headers != nil || values != nil {
		t.Errorf("expected nil, nil for a non-struct input, got headers=%#v values=%#v", headers, values)
	}
}

func TestHeaderAutoFormatKeepsPunctuationTogether(t *testing.T) {
	tests := []struct {
		header string
		want   string
	}{
		{"Size (MB)", "SIZE (MB)"},
		{"Price ($)", "PRICE ($)"},
		{"e-mail", "E-MAIL"},
		{"Last-Seen", "LAST-SEEN"},
		{"CPU %", "CPU %"},
		{"user.name", "USER NAME"},
		{"userName", "USER NAME"},
		{"user_name", "USER NAME"},
		{"First Name", "FIRST NAME"},
	}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			var buf bytes.Buffer
			table := NewTable(&buf, WithConfig(Config{Header: tw.CellConfig{
				Formatting: tw.CellFormatting{AutoFormat: tw.On},
			}}))
			table.Header(tt.header)
			table.Append("x")
			if err := table.Render(); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			lines := strings.Split(buf.String(), "\n")
			if len(lines) < 2 {
				t.Fatalf("unexpected output: %q", buf.String())
			}
			got := strings.TrimSpace(strings.Trim(lines[1], "│"))
			if got != tt.want {
				t.Errorf("header %q rendered as %q, want %q", tt.header, got, tt.want)
			}
		})
	}
}

// TestMergeCellConfig comprehensively tests the mergeCellConfig function.
func TestMergeCellConfig(t *testing.T) {
	tests := []struct {
		name           string
		baseConfig     func() tw.CellConfig
		inputConfig    tw.CellConfig
		expectedConfig func() tw.CellConfig
	}{
		{
			name:        "EmptyInput_OnRowDefaultBase",
			baseConfig:  func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				return cfg
			},
		},
		{
			name:       "OverrideMergeModeNone_OnRowDefaultBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Merging: tw.CellMerging{Mode: tw.MergeNone},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Merging.Mode = tw.MergeNone
				return cfg
			},
		},
		{
			name:       "OverrideMergeModeVertical_OnRowDefaultBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{MergeMode: tw.MergeVertical},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.MergeMode = tw.MergeVertical
				return cfg
			},
		},
		{
			name:       "OverrideMergeModeHorizontal_OnRowDefaultBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{MergeMode: tw.MergeHorizontal},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.MergeMode = tw.MergeHorizontal
				return cfg
			},
		},
		{
			name:       "OverrideMergeModeBoth_OnRowDefaultBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{MergeMode: tw.MergeBoth},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.MergeMode = tw.MergeBoth
				return cfg
			},
		},
		{
			name:       "OverrideMergeModeHierarchical_OnRowDefaultBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{MergeMode: tw.MergeHierarchical},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.MergeMode = tw.MergeHierarchical
				return cfg
			},
		},
		{
			name:       "ConfigBuilderOutput_MergingIntoRowDefault",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") }, // Base AutoFormat = tw.Off (-1)
			inputConfig: NewConfigBuilder().
				WithHeaderAlignment(tw.AlignCenter).
				WithHeaderMergeMode(tw.MergeHorizontal).
				Build().Header, // Src AutoFormat = tw.On (1) from defaultConfig().Header
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Alignment.Global = tw.AlignCenter
				cfg.Formatting.AutoWrap = tw.WrapTruncate // from defaultConfig().Header
				cfg.Formatting.AutoFormat = tw.On         // from src (Builder's Header)
				cfg.Formatting.MergeMode = tw.MergeHorizontal
				// Padding.Global is same in default row and header, so it's effectively overwritten by itself.
				return cfg
			},
		},
		{
			name:        "Row_EmptyInput_OnRowBase",
			baseConfig:  func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				return cfg
			},
		},
		{
			name:       "Row_OverrideAlignment_OnRowBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{Alignment: tw.AlignCenter},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.Alignment = tw.AlignCenter
				return cfg
			},
		},
		{
			name:       "Row_OverrideColumnAligns_OnRowBase_WithSkip",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				ColumnAligns: []tw.Align{tw.AlignRight, tw.Skip, tw.AlignLeft},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColumnAligns = []tw.Align{tw.AlignRight, tw.Empty, tw.AlignLeft}
				return cfg
			},
		},
		{
			name:       "Row_OverrideAutoWrap_OnRowBase",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{AutoWrap: tw.WrapTruncate},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.AutoWrap = tw.WrapTruncate
				return cfg
			},
		},
		{
			name:       "Row_OverrideAutoFormat_InputOff_BaseOff",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") }, // Base AutoFormat = tw.Off (-1)
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{AutoFormat: tw.Off}, // Src AutoFormat = tw.Off (-1)
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.AutoFormat = tw.Off // Expected -1
				return cfg
			},
		},
		{
			name:       "Row_OverrideAutoFormat_InputOn_BaseOff",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") }, // Base AutoFormat = tw.Off (-1)
			inputConfig: tw.CellConfig{
				Formatting: tw.CellFormatting{AutoFormat: tw.On}, // Src AutoFormat = tw.On (1)
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Formatting.AutoFormat = tw.On // Expected 1
				return cfg
			},
		},
		{
			name:       "Header_ConfigBuilderOutput_MergingIntoHeaderDefault",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("header") }, // Base AutoFormat = tw.On (1)
			inputConfig: NewConfigBuilder().
				WithHeaderAlignment(tw.AlignCenter).
				WithHeaderMergeMode(tw.MergeHorizontal).
				Build().Header, // Src AutoFormat = tw.On (1)
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("header")
				cfg.Formatting.MergeMode = tw.MergeHorizontal
				cfg.Formatting.AutoFormat = tw.On
				return cfg
			},
		},
		{
			name:       "OverrideColMaxWidthGlobal_OnRowDefault",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				ColMaxWidths: tw.CellWidth{Global: 50},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColMaxWidths.Global = 50
				return cfg
			},
		},
		{
			name:       "MergeColMaxWidthPerColumn_NewEntries_OnRowDefault",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				ColMaxWidths: tw.CellWidth{PerColumn: map[int]int{0: 10, 2: 20}},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColMaxWidths.PerColumn = map[int]int{0: 10, 2: 20}
				return cfg
			},
		},
		{
			name: "MergeColMaxWidthPerColumn_OverwriteAndAdd_OnExisting",
			baseConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColMaxWidths.PerColumn = map[int]int{0: 5, 1: 15}
				return cfg
			},
			inputConfig: tw.CellConfig{
				ColMaxWidths: tw.CellWidth{PerColumn: map[int]int{0: 10, 2: 20, 1: 0}},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColMaxWidths.PerColumn = map[int]int{0: 10, 1: 15, 2: 20}
				return cfg
			},
		},
		{
			name:       "MergePaddingPerColumn_NewEntries_OnRowDefault",
			baseConfig: func() tw.CellConfig { return getTestSectionDefaultConfig("row") },
			inputConfig: tw.CellConfig{
				Padding: tw.CellPadding{PerColumn: []tw.Padding{
					{Left: "L0", Right: "R0"},
					{},
					{Left: "L2", Right: "R2"},
				}},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Padding.PerColumn = []tw.Padding{
					{Left: "L0", Right: "R0"},
					{},
					{Left: "L2", Right: "R2"},
				}
				return cfg
			},
		},
		{
			name: "MergePaddingPerColumn_OverwriteExtendAndPreserve_OnExisting",
			baseConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Padding.PerColumn = []tw.Padding{
					{Left: "BASE_L0"}, {Left: "BASE_L1"}, {Left: "BASE_L2"},
				}
				return cfg
			},
			inputConfig: tw.CellConfig{
				Padding: tw.CellPadding{PerColumn: []tw.Padding{
					{Left: "SRC_L0"},
					{},
				}},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.Padding.PerColumn = []tw.Padding{
					{Left: "SRC_L0"}, {Left: "BASE_L1"}, {Left: "BASE_L2"},
				}
				return cfg
			},
		},
		{
			name: "MergeColumnAligns_SrcShorterThanDst_WithSkipAndEmpty",
			baseConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColumnAligns = []tw.Align{tw.AlignCenter, tw.AlignRight, tw.AlignCenter}
				return cfg
			},
			inputConfig: tw.CellConfig{
				ColumnAligns: []tw.Align{tw.AlignLeft, tw.Skip},
			},
			expectedConfig: func() tw.CellConfig {
				cfg := getTestSectionDefaultConfig("row")
				cfg.ColumnAligns = []tw.Align{tw.AlignLeft, tw.AlignRight, tw.AlignCenter}
				return cfg
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseForTest := tt.baseConfig()
			expected := tt.expectedConfig()

			got := mergeCellConfig(baseForTest, tt.inputConfig)

			// Use a more verbose comparison for Formatting if DeepEqual fails to pinpoint AutoFormat
			if !reflect.DeepEqual(got.Formatting, expected.Formatting) {
				if got.Formatting.Alignment != expected.Formatting.Alignment ||
					got.Formatting.AutoWrap != expected.Formatting.AutoWrap ||
					got.Formatting.MergeMode != expected.Formatting.MergeMode ||
					got.Formatting.AutoFormat != expected.Formatting.AutoFormat { // Key comparison
					t.Errorf("Formatting mismatch:\nexpected: Alignment:%v, AutoWrap:%d, MergeMode:%d, AutoFormat:%d (%s)\ngot:      Alignment:%v, AutoWrap:%d, MergeMode:%d, AutoFormat:%d (%s)",
						expected.Formatting.Alignment, expected.Formatting.AutoWrap, expected.Formatting.MergeMode, expected.Formatting.AutoFormat, expected.Formatting.AutoFormat.String(),
						got.Formatting.Alignment, got.Formatting.AutoWrap, got.Formatting.MergeMode, got.Formatting.AutoFormat, got.Formatting.AutoFormat.String())
				} else {
					// Fallback if the above doesn't catch it (shouldn't happen for simple fields)
					t.Errorf("Formatting mismatch (DeepEqual failed):\nexpected: %+v\ngot:      %+v", expected.Formatting, got.Formatting)
				}
			}

			if !reflect.DeepEqual(got.Padding.Global, expected.Padding.Global) {
				t.Errorf("Padding.Global mismatch\nexpected: %+v\ngot:      %+v", expected.Padding.Global, got.Padding.Global)
			}
			if !reflect.DeepEqual(got.Padding.PerColumn, expected.Padding.PerColumn) {
				t.Errorf("Padding.PerColumn mismatch\nexpected: %#v\ngot:      %#v", expected.Padding.PerColumn, got.Padding.PerColumn)
			}
			if !reflect.DeepEqual(got.ColMaxWidths.Global, expected.ColMaxWidths.Global) {
				t.Errorf("ColMaxWidths.Global mismatch\nexpected: %d\ngot:      %d", expected.ColMaxWidths.Global, got.ColMaxWidths.Global)
			}
			if !reflect.DeepEqual(got.ColMaxWidths.PerColumn, expected.ColMaxWidths.PerColumn) {
				t.Errorf("ColMaxWidths.PerColumn mismatch\nexpected: %#v\ngot:      %#v", expected.ColMaxWidths.PerColumn, got.ColMaxWidths.PerColumn)
			}
			if !reflect.DeepEqual(got.ColumnAligns, expected.ColumnAligns) {
				t.Errorf("ColumnAligns mismatch\nexpected: %#v\ngot:      %#v", expected.ColumnAligns, got.ColumnAligns)
			}

			if (got.Callbacks.Global == nil) != (expected.Callbacks.Global == nil) {
				t.Errorf("Callbacks.Global nilness mismatch\nexpected nil: %t, got nil: %t",
					expected.Callbacks.Global == nil, got.Callbacks.Global == nil)
			}
			if len(got.Callbacks.PerColumn) != len(expected.Callbacks.PerColumn) {
				t.Errorf("Callbacks.PerColumn length mismatch\nexpected: %d, got: %d",
					len(expected.Callbacks.PerColumn), len(got.Callbacks.PerColumn))
			} else {
				for i := range got.Callbacks.PerColumn {
					if (got.Callbacks.PerColumn[i] == nil) != (expected.Callbacks.PerColumn[i] == nil) {
						t.Errorf("Callbacks.PerColumn[%d] nilness mismatch\nexpected nil: %t, got nil: %t",
							i, expected.Callbacks.PerColumn[i] == nil, got.Callbacks.PerColumn[i] == nil)
						break
					}
				}
			}
			if (got.Filter.Global == nil) != (expected.Filter.Global == nil) {
				t.Errorf("Filter.Global nilness mismatch\nexpected nil: %t, got nil: %t",
					expected.Filter.Global == nil, got.Filter.Global == nil)
			}
			if len(got.Filter.PerColumn) != len(expected.Filter.PerColumn) {
				t.Errorf("Filter.PerColumn length mismatch\nexpected: %d, got: %d",
					len(expected.Filter.PerColumn), len(got.Filter.PerColumn))
			} else {
				for i := range got.Filter.PerColumn {
					if (got.Filter.PerColumn[i] == nil) != (expected.Filter.PerColumn[i] == nil) {
						t.Errorf("Filter.PerColumn[%d] nilness mismatch\nexpected nil: %t, got nil: %t",
							i, expected.Filter.PerColumn[i] == nil, got.Filter.PerColumn[i] == nil)
						break
					}
				}
			}
		})
	}
}

func TestNewCSVReader_NilReader(t *testing.T) {
	var buf bytes.Buffer
	tbl, err := NewCSVReader(&buf, nil, true)
	if err == nil {
		t.Fatal("expected error when nil csv.Reader is passed")
	}
	if tbl != nil {
		t.Fatal("expected nil Table on error")
	}
}

func TestNilOptions(t *testing.T) {
	var buf bytes.Buffer
	tbl := NewTable(&buf, nil)
	if tbl == nil {
		t.Fatal("expected non-nil Table when nil Option is passed")
	}
	tbl.Options(nil)
}

func TestNilRecursiveEmbeddedPointer(t *testing.T) {
	type Node struct {
		*Node
		Value int
	}
	tbl := NewTable(nil)
	headers, values := tbl.extractFieldsAndValuesFromStruct(struct {
		*Node
		Status string
	}{Status: "ok"})
	if want := []string{"VALUE", "STATUS"}; !reflect.DeepEqual(headers, want) {
		t.Fatalf("headers = %q, want %q", headers, want)
	}
	if want := []string{"", "ok"}; !reflect.DeepEqual(values, want) {
		t.Fatalf("values = %q, want %q", values, want)
	}
}

func TestParseTwAlign(t *testing.T) {
	tbl := NewTable(nil)
	cases := map[string]tw.Align{
		"center": tw.AlignCenter,
		"CENTER": tw.AlignCenter,
		"left":   tw.AlignLeft,
		"right":  tw.AlignRight,
		"":       tw.AlignDefault,
		"bogus":  tw.AlignDefault,
	}
	for in, want := range cases {
		if got := tbl.parseTwAlign(in); got != want {
			t.Errorf("parseTwAlign(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseTwState(t *testing.T) {
	tbl := NewTable(nil)
	cases := map[string]tw.State{
		"true":  tw.On,
		"TRUE":  tw.On,
		"false": tw.Off,
		"":      tw.Off,
		"bogus": tw.Off,
	}
	for in, want := range cases {
		if got := tbl.parseTwState(in); got != want {
			t.Errorf("parseTwState(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestReaderCellTruncationKeepsValidUTF8(t *testing.T) {
	table := NewTable(io.Discard)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"cut inside a two-byte character", "a" + strings.Repeat("é", 300), "a" + strings.Repeat("é", 255) + tw.CharEllipsis},
		{"cut inside a three-byte character", "a" + strings.Repeat("日", 300), "a" + strings.Repeat("日", 170) + tw.CharEllipsis},
		{"cut inside a four-byte character", "a" + strings.Repeat("😀", 200), "a" + strings.Repeat("😀", 127) + tw.CharEllipsis},
		{"cut between characters", strings.Repeat("é", 300), strings.Repeat("é", 256) + tw.CharEllipsis},
		{"ascii", strings.Repeat("x", 600), strings.Repeat("x", 512) + tw.CharEllipsis},
		{"exact limit ascii", strings.Repeat("x", 512), strings.Repeat("x", 512)},
		{"exact limit multibyte", strings.Repeat("\u00e9", 256), strings.Repeat("\u00e9", 256)},
		{"one byte over limit", strings.Repeat("x", 513), strings.Repeat("x", 512) + tw.CharEllipsis},
		{"short", "héllo", "héllo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := table.convertToString(strings.NewReader(tt.input))
			if !utf8.ValidString(got) {
				t.Errorf("cell is not valid UTF-8: %q", got)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			// A truncated cell ends in exactly one ellipsis.
			if n := strings.Count(got, tw.CharEllipsis); n > 1 {
				t.Errorf("cell has %d ellipses, want at most one: %q", n, got)
			}
		})
	}

	t.Run("bytes that are not UTF-8 are kept", func(t *testing.T) {
		input := strings.Repeat("\xff", 600)
		want := strings.Repeat("\xff", 512) + tw.CharEllipsis
		if got := table.convertToString(strings.NewReader(input)); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

// boundaryReader reports terminalErr with the last bytes, if any. A later
// Read is allowed for the short-input cases, but must not happen at the limit.
type boundaryReader struct {
	data        string
	terminalErr error
	reads       int
}

func (r *boundaryReader) Read(p []byte) (int, error) {
	r.reads++
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.terminalErr
	}
	return n, nil
}

func TestReaderCellStreamingBoundary(t *testing.T) {
	data := strings.Repeat("a", 512)
	boom := errors.New("stream failed")
	tests := []struct {
		name        string
		data        string
		terminalErr error
		want        string
		wantReads   int
		remaining   string
	}{
		{"511 bytes then EOF", data[:511], nil, data[:511], 2, ""},
		{"511 bytes with EOF", data[:511], io.EOF, data[:511], 1, ""},
		{"511 bytes with error", data[:511], boom, "[reader error: stream failed]", 1, ""},
		{"512 bytes without EOF", data, nil, data + tw.CharEllipsis, 1, ""},
		{"512 bytes with EOF", data, io.EOF, data + tw.CharEllipsis, 1, ""},
		{"512 bytes with error", data, boom, data + tw.CharEllipsis, 1, ""},
		{"513 bytes without EOF", data + "b", nil, data + tw.CharEllipsis, 1, "b"},
		{"UTF-8 crossing limit", data[:511] + "é", nil, data[:511] + tw.CharEllipsis, 1, "\xa9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &boundaryReader{data: tt.data, terminalErr: tt.terminalErr}
			table := NewTable(io.Discard)
			if err := table.Append([]any{r}); err != nil {
				t.Fatal(err)
			}
			if got := table.rows[0][0]; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if r.reads != tt.wantReads || r.data != tt.remaining {
				t.Errorf("Read called %d times, remaining %q; want %d, %q", r.reads, r.data, tt.wantReads, tt.remaining)
			}
		})
	}
}

func TestReaderCellKnownFiniteBoundary(t *testing.T) {
	type finiteReader interface {
		io.Reader
		Len() int
	}
	constructors := map[string]func(string) finiteReader{
		"strings.Reader": func(s string) finiteReader { return strings.NewReader(s) },
		"bytes.Reader":   func(s string) finiteReader { return bytes.NewReader([]byte(s)) },
		"bytes.Buffer":   func(s string) finiteReader { return bytes.NewBufferString(s) },
	}
	data := strings.Repeat("é", 256)
	for name, newReader := range constructors {
		t.Run(name, func(t *testing.T) {
			for _, suffix := range []string{"", "b"} {
				t.Run("suffix="+suffix, func(t *testing.T) {
					// Exercise the remaining length, not the original size.
					r := newReader("x" + data + suffix)
					if n, err := r.Read(make([]byte, 1)); n != 1 || err != nil {
						t.Fatalf("unexpected prefix read: %d, %v", n, err)
					}
					table := NewTable(io.Discard)
					want := data
					if suffix != "" {
						want += tw.CharEllipsis
					}
					if err := table.Append([]any{r}); err != nil {
						t.Fatal(err)
					}
					if got := table.rows[0][0]; got != want {
						t.Errorf("got %q, want %q", got, want)
					}
					if got := r.Len(); got != len(suffix) {
						t.Errorf("remaining %d, want %d", got, len(suffix))
					}
				})
			}
		})
	}
}

func TestReaderCellUnknownLengthWrapper(t *testing.T) {
	// Even a wrapper exposing Len is not a recognized concrete reader type.
	type wrapper struct{ *strings.Reader }
	data := strings.Repeat("x", 512)
	r := wrapper{strings.NewReader(data)}
	table := NewTable(io.Discard)
	if err := table.Append([]any{r}); err != nil {
		t.Fatal(err)
	}
	if got := table.rows[0][0]; got != data+tw.CharEllipsis {
		t.Errorf("got %q, want %q", got, data+tw.CharEllipsis)
	}
}

func TestSetTwColumnAlignmentUnknownPositionIsNoop(t *testing.T) {
	tbl := NewTable(nil)
	tbl.setTwColumnAlignment(tw.Position("bogus"), 0, tw.AlignCenter)

	if len(tbl.config.Header.Alignment.PerColumn) != 0 {
		t.Errorf("Header.Alignment.PerColumn should be untouched, got %#v", tbl.config.Header.Alignment.PerColumn)
	}
	if len(tbl.config.Row.Alignment.PerColumn) != 0 {
		t.Errorf("Row.Alignment.PerColumn should be untouched, got %#v", tbl.config.Row.Alignment.PerColumn)
	}
	if len(tbl.config.Footer.Alignment.PerColumn) != 0 {
		t.Errorf("Footer.Alignment.PerColumn should be untouched, got %#v", tbl.config.Footer.Alignment.PerColumn)
	}
}

func TestStringerCacheOnlyWithStringer(t *testing.T) {
	table := NewTable(&bytes.Buffer{})
	if table.stringerCache != nil {
		t.Error("expected no stringer cache for a table without a stringer")
	}
	table.Reset()
	if table.stringerCache != nil {
		t.Error("expected no stringer cache after Reset for a table without a stringer")
	}

	table = NewTable(&bytes.Buffer{}, WithStringer(func(v int) []string { return []string{fmt.Sprint(v)} }))
	if table.stringerCache == nil {
		t.Error("expected a stringer cache for a table with a stringer")
	}
	table.stringerCache = nil
	table.Reset()
	if table.stringerCache == nil {
		t.Error("expected Reset to create a stringer cache for a table with a stringer")
	}
}

func TestStringerCacheOptionsAcrossReset(t *testing.T) {
	type rec struct{ N string }
	stringer := WithStringer(func(v rec) []string { return []string{"S:" + v.N} })
	render := func(t *testing.T, table *Table, buf *bytes.Buffer) {
		t.Helper()
		buf.Reset()
		if err := table.Append(rec{"a"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(buf.Bytes(), []byte("S:a")) {
			t.Errorf("expected the stringer output, got %q", buf.String())
		}
	}

	t.Run("WithStringerCache without stringer", func(t *testing.T) {
		table := NewTable(&bytes.Buffer{}, WithStringerCache())
		cache := table.stringerCache
		if cache == nil {
			t.Fatal("expected WithStringerCache to create a cache")
		}
		cache.Add(reflect.TypeOf(0), reflect.Value{})
		table.Reset()
		if table.stringerCache != cache {
			t.Error("expected Reset to keep the cache")
		}
		if _, ok := table.stringerCache.Get(reflect.TypeOf(0)); ok {
			t.Error("expected Reset to purge the cache")
		}
	})

	t.Run("WithStringerCache with stringer", func(t *testing.T) {
		var buf bytes.Buffer
		table := NewTable(&buf, stringer, WithStringerCache())
		render(t, table, &buf)
		table.Reset()
		if table.stringerCache == nil {
			t.Error("expected a cache after Reset")
		}
		render(t, table, &buf)
	})

	t.Run("WithStringerCacheCustom", func(t *testing.T) {
		var buf bytes.Buffer
		custom := &recordingStringerCache{Cache: twcache.NewLRU[reflect.Type, reflect.Value](8)}
		table := NewTable(&buf, stringer, WithStringerCacheCustom(custom))
		render(t, table, &buf)
		table.Reset()
		if table.stringerCache != custom {
			t.Error("expected Reset to keep the custom cache")
		}
		if custom.purges != 1 {
			t.Errorf("expected Reset to purge the custom cache once, got %d", custom.purges)
		}
		render(t, table, &buf)
		if custom.adds != 2 {
			t.Errorf("expected the stringer to use the custom cache, got %d adds", custom.adds)
		}
	})

	t.Run("WithStringerCacheCustom nil with stringer", func(t *testing.T) {
		var buf bytes.Buffer
		table := NewTable(&buf, stringer, WithStringerCacheCustom(nil))
		if table.stringerCache != nil {
			t.Fatal("expected WithStringerCacheCustom(nil) to disable the cache")
		}
		render(t, table, &buf)
		table.Reset()
		if table.stringerCache == nil {
			t.Error("expected Reset to create the default cache for a table with a stringer")
		}
		render(t, table, &buf)
	})

	t.Run("WithStringerCacheCustom nil without stringer", func(t *testing.T) {
		table := NewTable(&bytes.Buffer{}, WithStringerCacheCustom(nil))
		table.Reset()
		if table.stringerCache != nil {
			t.Error("expected no cache after Reset for a table without a stringer")
		}
	})
}

func TestTwTagBareKeyPartIsIgnored(t *testing.T) {
	type Row struct {
		Col string `tw:"bareword,name=Visible"`
	}

	tbl := NewTable(nil)
	tbl.Configure(func(cfg *Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})

	headers := tbl.extractHeadersFromStruct(Row{Col: "x"})
	if len(headers) != 1 || headers[0] != "Visible" {
		t.Errorf("expected a single header %q, got %#v", "Visible", headers)
	}
}

func TestTwTagWrapAllModes(t *testing.T) {
	type RowNone struct {
		Col string `tw:"wrap=none"`
	}
	type RowNormal struct {
		Col string `tw:"wrap=normal"`
	}
	type RowTruncate struct {
		Col string `tw:"wrap=truncate"`
	}
	type RowBreak struct {
		Col string `tw:"wrap=break"`
	}

	cases := []struct {
		token string
		row   interface{}
		want  int
	}{
		{"none", RowNone{Col: "x"}, tw.WrapNone},
		{"normal", RowNormal{Col: "x"}, tw.WrapNormal},
		{"truncate", RowTruncate{Col: "x"}, tw.WrapTruncate},
		{"break", RowBreak{Col: "x"}, tw.WrapBreak},
	}

	for _, c := range cases {
		tbl := NewTable(nil)
		tbl.Configure(func(cfg *Config) {
			cfg.Behavior.Structs.AutoHeader = tw.On
		})
		tbl.extractFieldsAndValuesFromStruct(c.row)
		if got := tbl.config.Row.Formatting.AutoWrap; got != c.want {
			t.Errorf("wrap=%s: AutoWrap = %v, want %v", c.token, got, c.want)
		}
	}
}

func TestTypedNilStringer(t *testing.T) {
	var format func(int) []string
	table := NewTable(nil, WithStringer(format))
	if err := table.Append(42); err != nil {
		t.Fatal(err)
	}
	if row := table.rows[0]; len(row) != 1 || row[0] != "42" {
		t.Fatalf("unexpected row %v", row)
	}
}
