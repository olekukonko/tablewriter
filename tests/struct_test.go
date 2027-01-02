package tests

import (
	"bytes"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// Employee represents a struct for employee data, simulating a database record.
type Employee struct {
	ID         int
	Name       string
	Age        int
	Department string
	Salary     float64
}

// dummyDatabase simulates a database with employee records.
type dummyDatabase struct {
	records []Employee
}

// fetchEmployees simulates fetching data from a database.
func (db *dummyDatabase) fetchEmployees() []Employee {
	return db.records
}

type autoHeaderPerson struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func autoHeaderTable(t *testing.T, rows any) string {
	t.Helper()
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithBehavior(tw.Behavior{Structs: tw.Struct{AutoHeader: tw.On}}))
	if err := table.Bulk(rows); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// employeeStringer converts an Employee struct to a slice of strings for table rendering.
func employeeStringer(e interface{}) []string {
	emp, ok := e.(Employee)
	if !ok {
		return []string{"Error: Invalid type"}
	}
	return []string{
		strconv.Itoa(emp.ID),
		emp.Name,
		strconv.Itoa(emp.Age),
		emp.Department,
		strconv.FormatFloat(emp.Salary, 'f', 2, 64),
	}
}

// Rows that are not structs still get no header.
func TestAutoHeaderIgnoresNonStructRows(t *testing.T) {
	got := autoHeaderTable(t, [][]string{{"a", "b"}})
	visualCheck(t, "string rows", got, `
┌───┬───┐
│ a │ b │
└───┴───┘
`)
	got = autoHeaderTable(t, []any{[]string{"a", "b"}, autoHeaderPerson{Name: "Bob", Age: 24}})
	visualCheck(t, "string row first", got, `
┌─────┬────┐
│ a   │ b  │
│ Bob │ 24 │
└─────┴────┘
`)
}

func TestAutoHeaderScenarios(t *testing.T) {
	// Legacy/Standard Structs
	type Basic struct {
		Foo int
		Bar string
		baz bool // unexported
	}

	type WithTags struct {
		ID   int    `json:"id"`
		Name string `json:"name,omitempty"`
		Age  int    `json:"-"`
		City string `json:"location"`
	}

	type Omitted struct {
		SkipMe string `json:"-"`
		KeepMe string
	}

	type NoTags struct {
		Field1 string
		field2 int // unexported
	}

	type Embedded struct {
		WithTags
		Extra string
	}

	type PointerTest struct {
		Value string
	}

	// Alignment & Header Alignment Tests
	type TWAlign struct {
		LeftCol   string `tw:"name=Left Col, align=left, header_align=center"`
		CenterCol string `tw:"name=Center Col, align=center, header_align=right"`
		RightCol  string `tw:"name=Right Col, align=right, header_align=left"`
	}

	// Advanced Padding Tests
	type TWPadding struct {
		PadA string `tw:"name=Pad A, pad_left=>, pad_right=<"`
		PadB string `tw:"name=Pad B, pad_left=-, pad_right=-"`
		PadC string `tw:"name=Pad C, pad_left=, pad_right=*"`
	}

	// Per-Column Width Tests
	type TWPerColumnMaxWidth struct {
		Narrow string `tw:"name=Narrow, max_width=8, wrap=truncate"`
		Medium string `tw:"name=Medium, max_width=12, wrap=truncate"`
		Wide   string `tw:"name=Wide, max_width=16, wrap=truncate"`
	}

	// Table-Wide Formatting Overrides
	type TWTableWideOverrides struct {
		Raw   string `tw:"name=my_raw_header, auto_format=false"`
		Space string `tw:"name=Spaced, trim_space=false"`
		Tab   string `tw:"name=Tabbed, trim_tab=false"`
	}

	// Tag Fallbacks & Composites
	type TWComposite struct {
		A string `json:"json_name" tw:"align=right"`
		B string `db:"db_name" tw:"-"`
		C string `json:"ignore_me" tw:"name=tw_name"`
	}

	tests := []struct {
		name       string
		data       interface{}
		enable     bool
		preHeaders []string
		expected   string
	}{
		// Legacy Tests
		{
			name:   "BasicStruct",
			data:   []Basic{{1, "test", true}, {2, "test2", false}},
			enable: true,
			expected: `
			┌─────┬───────┐
			│ FOO │  BAR  │
			├─────┼───────┤
			│ 1   │ test  │
			│ 2   │ test2 │
			└─────┴───────┘
`,
		},
		{
			name:   "WithTags",
			data:   []WithTags{{1, "John", 30, "NY"}, {2, "", 0, "LA"}},
			enable: true,
			expected: `
			┌────┬──────┬──────────┐
			│ ID │ NAME │ LOCATION │
			├────┼──────┼──────────┤
			│ 1  │ John │ NY       │
			│ 2  │      │ LA       │
			└────┴──────┴──────────┘
`,
		},
		{
			name:   "OmittedFields",
			data:   []Omitted{{"skip", "keep"}, {"skip2", "keep2"}},
			enable: true,
			expected: `
			┌────────┐
			│ KEEPME │
			├────────┤
			│ keep   │
			│ keep2  │
			└────────┘
`,
		},
		{
			name:   "NoTags",
			data:   []NoTags{{"val1", 42}, {"val2", 43}},
			enable: true,
			expected: `
			┌─────────┐
			│ FIELD 1 │
			├─────────┤
			│ val1    │
			│ val2    │
			└─────────┘
`,
		},
		{
			name:   "Embedded",
			data:   []Embedded{{WithTags{1, "John", 30, "NY"}, "Extra"}, {WithTags{2, "Doe", 25, "LA"}, "Value"}},
			enable: true,
			expected: `
		┌────┬──────┬──────────┬───────┐
		│ ID │ NAME │ LOCATION │ EXTRA │
		├────┼──────┼──────────┼───────┤
		│ 1  │ John │ NY       │ Extra │
		│ 2  │ Doe  │ LA       │ Value │
		└────┴──────┴──────────┴───────┘
`,
		},
		{
			name:   "PointerToStruct",
			data:   []*PointerTest{{"Value1"}, {"Value2"}},
			enable: true,
			expected: `
			┌────────┐
			│ VALUE  │
			├────────┤
			│ Value1 │
			│ Value2 │
			└────────┘
`,
		},
		{
			name:   "SliceOfPointers",
			data:   []*WithTags{{1, "John", 30, "NY"}, {2, "Doe", 25, "LA"}},
			enable: true,
			expected: `
			┌────┬──────┬──────────┐
			│ ID │ NAME │ LOCATION │
			├────┼──────┼──────────┤
			│ 1  │ John │ NY       │
			│ 2  │ Doe  │ LA       │
			└────┴──────┴──────────┘
`,
		},
		{
			name:   "NonStruct",
			data:   [][]string{{"A", "B"}, {"C", "D"}},
			enable: false,
			expected: `
┌───┬───┐
│ A │ B │
│ C │ D │
└───┴───┘
`,
		},
		{
			name:     "EmptySlice",
			data:     []WithTags{},
			expected: ``,
		},
		{
			name:   "enabled",
			data:   []WithTags{{1, "John", 30, "NY"}},
			enable: true,
			expected: `
			┌────┬──────┬──────────┐
			│ ID │ NAME │ LOCATION │
			├────┼──────┼──────────┤
			│ 1  │ John │ NY       │
			└────┴──────┴──────────┘
`,
		},
		{
			name:   "Disabled",
			data:   []WithTags{{1, "John", 30, "NY"}},
			enable: false,
			expected: `
			┌───┬──────┬────┐
			│ 1 │ John │ NY │
			└───┴──────┴────┘
`,
		},
		{
			name:       "PreExistingHeaders",
			data:       []WithTags{{1, "John", 30, "NY"}},
			preHeaders: []string{"CustomID", "CustomName", "CustomCity"},
			enable:     true,
			expected: `
            ┌───────────┬─────────────┬─────────────┐
            │ CUSTOM ID │ CUSTOM NAME │ CUSTOM CITY │
            ├───────────┼─────────────┼─────────────┤
            │ 1         │ John        │ NY          │
            └───────────┴─────────────┴─────────────┘
`,
		},

		// New 'tw' Tag Features Tests

		{
			name:   "TW_Alignment_Independence",
			data:   []TWAlign{{"A", "B", "C"}},
			enable: true,
			expected: `
			┌──────────┬────────────┬───────────┐
			│ LEFT COL │ CENTER COL │ RIGHT COL │
			├──────────┼────────────┼───────────┤
			│ A        │     B      │         C │
			└──────────┴────────────┴───────────┘
`,
		},
		{
			name:   "TW_Advanced_Padding",
			data:   []TWPadding{{"1", "2", "3"}},
			enable: true,
			expected: `
			┌───────┬───────┬──────┐
			│>PAD A<│-PAD B-│PAD C*│
			├───────┼───────┼──────┤
			│>1<<<<<│-2-----│3*****│
			└───────┴───────┴──────┘
`,
		},
		{
			name:   "TW_Per_Column_Max_Width",
			data:   []TWPerColumnMaxWidth{{"LongTextHere", "LongTextHere", "LongTextHere"}},
			enable: true,
			expected: `
			┌────────┬────────────┬──────────────┐
			│ NARROW │   MEDIUM   │     WIDE     │
			├────────┼────────────┼──────────────┤
			│ LongT… │ LongTextH… │ LongTextHere │
			└────────┴────────────┴──────────────┘
`,
		},
		{
			name:   "TW_Table_Wide_Formatting_Overrides",
			data:   []TWTableWideOverrides{{"data", "  spaced  ", "\ttabbed\t"}},
			enable: true,
			expected: `
			┌───────────────┬────────────┬────────────────┐
			│ my_raw_header │   Spaced   │     Tabbed     │
			├───────────────┼────────────┼────────────────┤
			│ data          │   spaced   │     tabbed     │
			└───────────────┴────────────┴────────────────┘
`,
		},
		{
			name:   "TW_Tag_Fallback_And_Composites",
			data:   []TWComposite{{"A", "B", "C"}},
			enable: true,
			expected: `
			┌───────────┬─────────┐
			│ JSON NAME │ TW NAME │
			├───────────┼─────────┤
			│         A │ C       │
			└───────────┴─────────┘
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf)

			// Always enable auto header for these tests
			if tt.enable {
				table.Configure(func(cfg *tablewriter.Config) {
					cfg.Behavior.Structs.AutoHeader = tw.On
				})
			}

			if len(tt.preHeaders) > 0 {
				table.Header(tt.preHeaders)
			}

			err := table.Bulk(tt.data)
			if err != nil {
				t.Fatalf("Bulk failed: %v", err)
			}
			table.Render()

			if !visualCheck(t, tt.name, buf.String(), tt.expected) {
				t.Logf("Failed visual check. Output generated:\n%s", buf.String())
			}
		})
	}
}

// Bulk read the headers from the first row only. A nil pointer there has no
// fields to read, so the whole table lost its header although every other row
// was a struct.
func TestAutoHeaderWithNilFirstRow(t *testing.T) {
	got := autoHeaderTable(t, []*autoHeaderPerson{nil, {Name: "Alice", Age: 30}})
	visualCheck(t, "nil first pointer", got, `
┌───────┬─────┐
│ NAME  │ AGE │
├───────┼─────┤
│       │     │
│ Alice │ 30  │
└───────┴─────┘
`)

	got = autoHeaderTable(t, []any{nil, (*autoHeaderPerson)(nil), autoHeaderPerson{Name: "Bob", Age: 24}})
	visualCheck(t, "nil first in []any", got, `
┌──────┬─────┐
│ NAME │ AGE │
├──────┼─────┤
│      │     │
│      │     │
│ Bob  │ 24  │
└──────┴─────┘
`)
}

// Append looked for headers in the first row only, so a nil row before the
// first struct left the table without a header.
func TestAutoHeaderAppendAfterNilRows(t *testing.T) {
	appendRows := func(rows ...any) string {
		t.Helper()
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithBehavior(tw.Behavior{Structs: tw.Struct{AutoHeader: tw.On}}))
		for _, row := range rows {
			if err := table.Append(row); err != nil {
				t.Fatal(err)
			}
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	alice := autoHeaderPerson{Name: "Alice", Age: 30}

	visualCheck(t, "nil row first", appendRows(nil, alice), `
┌───────┬─────┐
│ NAME  │ AGE │
├───────┼─────┤
│       │     │
│ Alice │ 30  │
└───────┴─────┘
`)

	visualCheck(t, "several nil rows first", appendRows(nil, (*autoHeaderPerson)(nil), &alice), `
┌───────┬─────┐
│ NAME  │ AGE │
├───────┼─────┤
│       │     │
│       │     │
│ Alice │ 30  │
└───────┴─────┘
`)

	// A first row that is not a struct still gets no header.
	visualCheck(t, "string row after nil", appendRows(nil, []string{"a", "b"}, alice), `
┌───────┬────┐
│       │    │
│ a     │ b  │
│ Alice │ 30 │
└───────┴────┘
`)
}

// When every row is nil the headers come from the type the slice holds.
func TestAutoHeaderWithOnlyNilRows(t *testing.T) {
	got := autoHeaderTable(t, []*autoHeaderPerson{nil})
	visualCheck(t, "only nil rows", got, `
┌──────┬─────┐
│ NAME │ AGE │
├──────┼─────┤
│      │     │
└──────┴─────┘
`)
}

func TestStructAlignmentOverrides(t *testing.T) {
	var buf bytes.Buffer
	defaults := tw.Alignment{tw.AlignCenter}
	table := tablewriter.NewTable(&buf, tablewriter.WithAlignment(defaults))
	type item struct {
		Amount int `tw:"align=right,header_align=left"`
	}
	table.Header("Amount")
	// The first value makes the column wider than the header and the row checked below.
	for _, amount := range []int{1234567890, 42} {
		if err := table.Append(item{amount}); err != nil {
			t.Fatal(err)
		}
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, line string }{
		{"left-aligned header", "│ AMOUNT     │"},
		{"right-aligned row", "│         42 │"},
	} {
		if !strings.Contains(buf.String(), tt.line+"\n") {
			t.Errorf("expected %s %q, got\n%s", tt.name, tt.line, buf.String())
		}
	}
	if defaults[0] != tw.AlignCenter {
		t.Errorf("WithAlignment input changed to %v", defaults)
	}
}

func TestStructEmbeddedScalar(t *testing.T) {
	type AccountID string
	accountID := AccountID("acct123")
	for _, tc := range []struct {
		name string
		row  interface{}
	}{
		{"value", struct {
			AccountID
			Balance int
		}{AccountID: accountID, Balance: 420}},
		{"pointer", struct {
			*AccountID
			Balance int
		}{AccountID: &accountID, Balance: 420}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf)
			table.Configure(func(cfg *tablewriter.Config) {
				cfg.Behavior.Structs.AutoHeader = tw.On
			})
			if err := table.Append(tc.row); err != nil {
				t.Fatal(err)
			}
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			want := "┌───────────┬─────────┐\n│ ACCOUNTID │ BALANCE │\n├───────────┼─────────┤\n│ acct123   │ 420     │\n└───────────┴─────────┘\n"
			if got := buf.String(); got != want {
				t.Fatalf("embedded scalar must render as a column:\ngot:\n%swant:\n%s", got, want)
			}
		})
	}
}

func TestStructPointerFields(t *testing.T) {
	type Row struct {
		Name    string
		Age     *int
		Email   *string
		Created *time.Time
	}

	age := 30
	email := "alice@example.com"
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	if err := table.Bulk([]Row{{"Alice", &age, &email, &created}, {"Bob", nil, nil, nil}}); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}
	table.Render()

	expected := `
	┌───────┬─────┬───────────────────┬───────────────────────────────┐
	│ NAME  │ AGE │       EMAIL       │            CREATED            │
	├───────┼─────┼───────────────────┼───────────────────────────────┤
	│ Alice │ 30  │ alice@example.com │ 2026-01-02 03:04:05 +0000 UTC │
	│ Bob   │     │                   │                               │
	└───────┴─────┴───────────────────┴───────────────────────────────┘
`
	if !visualCheck(t, "StructPointerFields", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

func TestStructPointerSQLNullString(t *testing.T) {
	type Row struct {
		Name string
		Nick *sql.NullString
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	rows := []Row{
		{"Alice", &sql.NullString{String: "ally", Valid: true}},
		{"Bob", &sql.NullString{String: "ignored", Valid: false}},
		{"Carol", nil},
	}
	if err := table.Bulk(rows); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}
	table.Render()

	expected := `
	┌───────┬──────┐
	│ NAME  │ NICK │
	├───────┼──────┤
	│ Alice │ ally │
	│ Bob   │      │
	│ Carol │      │
	└───────┴──────┘
`
	if !visualCheck(t, "StructPointerSQLNullString", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

func TestStructSkipsTaggedEmbeddedFields(t *testing.T) {
	type Hidden struct {
		Secret string
	}
	for _, tc := range []struct {
		name string
		row  interface{}
	}{
		{"tw", struct {
			Hidden `tw:"-"`
			Kept   string
		}{Hidden{"secret"}, "visible"}},
		{"tw composite", struct {
			Hidden `tw:"align=right,-"`
			Kept   string
		}{Hidden{"secret"}, "visible"}},
		{"json", struct {
			Hidden `json:"-"`
			Kept   string
		}{Hidden{"secret"}, "visible"}},
		{"db pointer", struct {
			*Hidden `db:"-"`
			Kept    string
		}{&Hidden{"secret"}, "visible"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := tablewriter.NewTable(&buf)
			table.Configure(func(cfg *tablewriter.Config) {
				cfg.Behavior.Structs.AutoHeader = tw.On
			})
			if err := table.Append(tc.row); err != nil {
				t.Fatal(err)
			}
			table.Render()
			want := "┌─────────┐\n│  KEPT   │\n├─────────┤\n│ visible │\n└─────────┘\n"
			if got := buf.String(); got != want {
				t.Fatalf("skipped embedded field must not add a column:\ngot:\n%swant:\n%s", got, want)
			}
		})
	}
}

func TestStructSQLNullNumericTypes(t *testing.T) {
	type Row struct {
		Name  string
		Age   sql.NullInt32
		Score *sql.NullInt16
		Flag  sql.NullByte
	}

	score1 := sql.NullInt16{Int16: 95, Valid: true}
	score2 := sql.NullInt16{Int16: 0, Valid: false}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	rows := []Row{
		{"Alice", sql.NullInt32{Int32: 28, Valid: true}, &score1, sql.NullByte{Byte: 1, Valid: true}},
		{"Bob", sql.NullInt32{Int32: 0, Valid: false}, &score2, sql.NullByte{Byte: 0, Valid: false}},
		{"Carol", sql.NullInt32{Valid: false}, nil, sql.NullByte{Valid: false}},
	}
	if err := table.Bulk(rows); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}
	table.Render()

	expected := `
	┌───────┬─────┬───────┬──────┐
	│ NAME  │ AGE │ SCORE │ FLAG │
	├───────┼─────┼───────┼──────┤
	│ Alice │ 28  │ 95    │ 1    │
	│ Bob   │     │       │      │
	│ Carol │     │       │      │
	└───────┴─────┴───────┴──────┘
`
	if !visualCheck(t, "StructSQLNullNumericTypes", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// TestStructTableWithDB tests rendering a table from struct data fetched from a dummy database.
func TestStructTableWithDB(t *testing.T) {
	// Initialize dummy database with sample data
	db := &dummyDatabase{
		records: []Employee{
			{ID: 1, Name: "Alice Smith", Age: 28, Department: "Engineering", Salary: 75000.50},
			{ID: 2, Name: "Bob Johnson", Age: 34, Department: "Marketing", Salary: 62000.00},
			{ID: 3, Name: "Charlie Brown", Age: 45, Department: "HR", Salary: 80000.75},
		},
	}

	// Configure table with custom settings
	config := tablewriter.Config{
		Header: tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoFormat: tw.On,
			},
			Alignment: tw.CellAlignment{Global: tw.AlignCenter},
		},
		Row: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
		},
		Footer: tw.CellConfig{
			Alignment: tw.CellAlignment{Global: tw.AlignRight},
		},
	}

	// Create table with buffer and custom renderer
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithConfig(config),
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Symbols: tw.NewSymbols(tw.StyleRounded), // Use rounded Unicode style
			Settings: tw.Settings{
				Separators: tw.Separators{
					BetweenColumns: tw.On,
					BetweenRows:    tw.Off,
				},
				Lines: tw.Lines{
					ShowHeaderLine: tw.On,
				},
			},
		})),
		tablewriter.WithStringer(employeeStringer),
	)

	// Set header
	table.Header([]string{"ID", "Name", "Age", "Department", "Salary"})

	// Fetch data from "database" and append to table
	employees := db.fetchEmployees()
	for _, emp := range employees {
		if err := table.Append(emp); err != nil {
			t.Fatalf("Failed to append employee: %v", err)
		}
	}

	// Add a footer with a total salary
	totalSalary := 0.0
	for _, emp := range employees {
		totalSalary += emp.Salary
	}
	table.Footer([]string{"", "", "", "Total", fmt.Sprintf("%.2f", totalSalary)})

	// Render the table
	if err := table.Render(); err != nil {
		t.Fatalf("Failed to render table: %v", err)
	}

	// Expected output
	expected := `
        ╭────┬───────────────┬─────┬─────────────┬───────────╮
        │ ID │     NAME      │ AGE │ DEPARTMENT  │  SALARY   │
        ├────┼───────────────┼─────┼─────────────┼───────────┤
        │ 1  │ Alice Smith   │ 28  │ Engineering │ 75000.50  │
        │ 2  │ Bob Johnson   │ 34  │ Marketing   │ 62000.00  │
        │ 3  │ Charlie Brown │ 45  │ HR          │ 80000.75  │
        ├────┼───────────────┼─────┼─────────────┼───────────┤
        │    │               │     │       Total │ 217001.25 │
        ╰────┴───────────────┴─────┴─────────────┴───────────╯
`

	// Visual check
	if !visualCheck(t, "StructTableWithDB", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

func TestStructTagPaddingOneSideKeepsOtherSide(t *testing.T) {
	type Row struct {
		Left  string `tw:"pad_left=>"`
		Right string `tw:"pad_right=<"`
	}
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	if err := table.Append(Row{Left: "aaaa", Right: "bbbb"}); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"│>aaaa │", "│ bbbb<│"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("missing %q in output:\n%s", want, buf.String())
		}
	}
}

func TestStructTagWithoutNameUsesFieldName(t *testing.T) {
	type Row struct {
		Name  string `json:",omitempty"`
		Email string `json:"email,omitempty"`
		Age   int    `json:",omitempty"`
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	if err := table.Bulk([]Row{{"Alice", "alice@example.com", 30}, {"Bob", "", 0}}); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}
	table.Render()

	expected := `
	┌───────┬───────────────────┬─────┐
	│ NAME  │       EMAIL       │ AGE │
	├───────┼───────────────────┼─────┤
	│ Alice │ alice@example.com │ 30  │
	│ Bob   │                   │     │
	└───────┴───────────────────┴─────┘
`
	if !visualCheck(t, "StructTagWithoutName", buf.String(), expected) {
		t.Log(table.Debug())
	}
}

// The tw tags set the column options on the first row only. A nil pointer there
// has no fields to read them from, so every row after it lost its options.
func TestStructTagsWithNilFirstRow(t *testing.T) {
	type product struct {
		Name  string `tw:"name=Product"`
		Price int    `tw:"name=Price,align=right"`
	}
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	render := func(rows any) string {
		t.Helper()
		buf.Reset()
		table.Header("Product", "Price")
		if err := table.Bulk(rows); err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	got := render([]*product{nil, {"tea", 1}, {"coffee", 12345}})
	visualCheck(t, "nil first pointer", got, `
┌─────────┬───────┐
│ PRODUCT │ PRICE │
├─────────┼───────┤
│         │       │
│ tea     │     1 │
│ coffee  │ 12345 │
└─────────┴───────┘
`)

	// Nil rows from before a Reset do not count for the next table.
	// PRICE stays right-aligned: Reset keeps the column configuration.
	type stock struct {
		Name  string `tw:"align=right"`
		Count int
	}
	table.Reset()
	got = render([]stock{{"tea", 1}})
	visualCheck(t, "after Reset", got, `
┌─────────┬───────┐
│ PRODUCT │ PRICE │
├─────────┼───────┤
│     tea │     1 │
└─────────┴───────┘
`)
}

func TestStructUnexportedEmbedded(t *testing.T) {
	type base struct {
		ID     int
		secret string
	}
	row := struct {
		base
		Name string
	}{base: base{ID: 7, secret: "x"}, Name: "a"}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	if err := table.Append(row); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	want := "┌────┬──────┐\n│ ID │ NAME │\n├────┼──────┤\n│ 7  │ a    │\n└────┴──────┘\n"
	if got := buf.String(); got != want {
		t.Fatalf("exported fields promoted from an unexported embedded struct must render:\ngot:\n%swant:\n%s", got, want)
	}
}

func TestStructUnexportedEmbeddedPointer(t *testing.T) {
	type base struct {
		ID     int
		secret string
	}
	type row struct {
		*base
		Name string
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	if err := table.Bulk([]row{
		{Name: "a"},
		{base: &base{ID: 7, secret: "private"}, Name: "b"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	want := "┌────┬──────┐\n│ ID │ NAME │\n├────┼──────┤\n│    │ a    │\n│ 7  │ b    │\n└────┴──────┘\n"
	if got := buf.String(); got != want {
		t.Fatalf("promoted columns must be preserved for nil and non-nil pointers:\ngot:\n%swant:\n%s", got, want)
	}
}

func TestTwTagMaxWidthAppliesOnFreshTable(t *testing.T) {
	type Row struct {
		Col string `tw:"max_width=5"`
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})

	if err := table.Bulk([]Row{{"abcdefgh"}}); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}

	cfg := table.Config()
	width, ok := cfg.Row.ColMaxWidths.PerColumn.OK(0)
	if !ok || width != 5 {
		t.Fatalf("expected Row.ColMaxWidths.PerColumn[0] == 5, got ok=%v width=%v (max_width tag did not apply)", ok, width)
	}
}

func TestTwTagSkipDoesNotLeakConfigToNextColumn(t *testing.T) {
	type Row struct {
		Hidden string `tw:"align=right,-"`
		Kept   string
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})

	if err := table.Bulk([]Row{{"x", "y"}}); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}

	cfg := table.Config()
	for i, a := range cfg.Row.Alignment.PerColumn {
		if a == tw.AlignRight {
			t.Fatalf("column %d unexpectedly inherited the skipped field's right alignment: %#v", i, cfg.Row.Alignment.PerColumn)
		}
	}
}

func TestWithAlignmentKeepsSectionsIndependent(t *testing.T) {
	sections := []struct {
		name      string
		alignment func(cfg *tablewriter.Config) tw.Alignment
	}{
		{"header", func(cfg *tablewriter.Config) tw.Alignment { return cfg.Header.Alignment.PerColumn }},
		{"row", func(cfg *tablewriter.Config) tw.Alignment { return cfg.Row.Alignment.PerColumn }},
		{"footer", func(cfg *tablewriter.Config) tw.Alignment { return cfg.Footer.Alignment.PerColumn }},
	}
	for _, changed := range sections {
		t.Run(changed.name, func(t *testing.T) {
			table := tablewriter.NewTable(&bytes.Buffer{},
				tablewriter.WithAlignment(tw.Alignment{tw.AlignCenter, tw.AlignCenter}))
			table.Configure(func(cfg *tablewriter.Config) {
				changed.alignment(cfg)[0] = tw.AlignRight
			})

			cfg := table.Config()
			for _, section := range sections {
				want := tw.Alignment{tw.AlignCenter, tw.AlignCenter}
				if section.name == changed.name {
					want[0] = tw.AlignRight
				}
				if got := section.alignment(&cfg); !slices.Equal(got, want) {
					t.Errorf("after changing the %s: %s alignment = %v, want %v", changed.name, section.name, got, want)
				}
			}
		})
	}
}

// omitzero and omitempty on a legacy tag blank the cell as encoding/json
// would omit the field: omitzero uses the type's IsZero method, and
// omitempty also covers empty but non-nil slices and maps.
func TestStructTagOmitZeroAndEmpty(t *testing.T) {
	type Row struct {
		Name    string            `json:"name"`
		Created time.Time         `json:"created,omitzero"`
		Updated *time.Time        `json:"updated,omitzero"`
		Tags    []string          `json:"tags,omitempty"`
		Meta    map[string]string `json:"meta,omitempty"`
		Count   int               `json:"count,omitzero"`
	}

	when := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	zeroLocal := time.Time{}.In(time.FixedZone("X", 3600))

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	table.Configure(func(cfg *tablewriter.Config) {
		cfg.Behavior.Structs.AutoHeader = tw.On
	})
	rows := []Row{
		{"full", when, &when, []string{"a"}, map[string]string{"k": "v"}, 1},
		{"empty", zeroLocal, &time.Time{}, []string{}, map[string]string{}, 0},
		{"nil", time.Time{}, nil, nil, nil, 0},
	}
	if err := table.Bulk(rows); err != nil {
		t.Fatalf("Bulk failed: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}

	expected := `
	┌───────┬───────────────────────────────┬───────────────────────────────┬──────┬──────────┬───────┐
	│ NAME  │            CREATED            │            UPDATED            │ TAGS │   META   │ COUNT │
	├───────┼───────────────────────────────┼───────────────────────────────┼──────┼──────────┼───────┤
	│ full  │ 2025-01-02 03:04:05 +0000 UTC │ 2025-01-02 03:04:05 +0000 UTC │ [a]  │ map[k:v] │ 1     │
	│ empty │                               │                               │      │          │       │
	│ nil   │                               │                               │      │          │       │
	└───────┴───────────────────────────────┴───────────────────────────────┴──────┴──────────┴───────┘
`
	if !visualCheck(t, "StructTagOmitZeroAndEmpty", buf.String(), expected) {
		t.Log(table.Debug())
	}
}
