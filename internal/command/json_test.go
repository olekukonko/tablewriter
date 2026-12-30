package command

import (
	"io"
	"reflect"
	"strings"
	"testing"
)

// JSON saved with a UTF-8 signature used to be detected as CSV, and failed
// with "invalid character 'ï'" when the format was given as json.
func TestJSONInputWithBOM(t *testing.T) {
	const input = "\ufeff[{\"id\": 1, \"name\": \"alice\"}]"

	if got := ResolveInputFormat("auto", input); got != "json" {
		t.Errorf("ResolveInputFormat(auto) = %q, want json", got)
	}
	if got := ResolveInputFormat("auto", "\ufeff \n{\"a\": 1}"); got != "json" {
		t.Errorf("ResolveInputFormat(auto) with space after the signature = %q, want json", got)
	}
	if got := ResolveInputFormat("auto", "\ufeffa,b\n1,2\n"); got != "csv" {
		t.Errorf("ResolveInputFormat(auto) for CSV = %q, want csv", got)
	}

	for _, format := range []string{"auto", "json"} {
		result, err := ParseInput(input, InputConfig{Format: format, HasHeader: true})
		if err != nil {
			t.Fatalf("ParseInput(%s): %v", format, err)
		}
		if result.Format != "json" {
			t.Errorf("ParseInput(%s) format = %q, want json", format, result.Format)
		}
		if want := []string{"id", "name"}; !reflect.DeepEqual(result.Data.Header, want) {
			t.Errorf("ParseInput(%s) header = %q, want %q", format, result.Data.Header, want)
		}
		if want := [][]string{{"1", "alice"}}; !reflect.DeepEqual(result.Data.Rows, want) {
			t.Errorf("ParseInput(%s) rows = %q, want %q", format, result.Data.Rows, want)
		}
	}

	// Only a leading signature is dropped.
	if _, _, _, err := ParseJSONTable("[1]\ufeff", false); err == nil {
		t.Error("a trailing U+FEFF was accepted")
	}
}

func TestNormalizeJSONError(t *testing.T) {
	if got := normalizeJSONError(io.ErrUnexpectedEOF).Error(); got != "unexpected end of JSON input" {
		t.Fatalf("normalizeJSONError(ErrUnexpectedEOF) = %q", got)
	}
	if got := normalizeJSONError(io.EOF).Error(); got != "EOF" {
		t.Fatalf("normalizeJSONError(EOF) = %q, want EOF preserved", got)
	}
}

func TestParseJSONTableAcceptsNestingUpToTheLimit(t *testing.T) {
	// The outer array and its row are two levels; the cell holds the rest.
	nested := strings.Repeat("[", maxJSONDepth-2) + strings.Repeat("]", maxJSONDepth-2)
	_, rows, _, err := ParseJSONTable("[["+nested+"]]", false)
	if err != nil {
		t.Fatalf("nesting of %d levels was rejected: %v", maxJSONDepth, err)
	}
	if len(rows) != 1 || len(rows[0]) != 1 || rows[0][0] != nested {
		t.Errorf("cell was not kept as written")
	}
	if _, _, _, err := ParseJSONTable("[[["+nested+"]]]", false); err == nil {
		t.Errorf("nesting of %d levels was accepted", maxJSONDepth+1)
	} else if !strings.Contains(err.Error(), "nested more than 10000 levels") {
		t.Errorf("error = %q, want it to name the nesting limit", err)
	}
}

func TestParseJSONTableErrors(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr string
	}{
		{name: "invalid json", in: `{`, wantErr: "unexpected end of JSON input"},
		{name: "incomplete array", in: `[`, wantErr: "unexpected end of JSON input"},
		{name: "incomplete object value", in: `{"a":`, wantErr: "unexpected end of JSON input"},
		{name: "incomplete array value", in: `[1,`, wantErr: "unexpected end of JSON input"},
		{name: "empty input", in: ``, wantErr: "EOF"},
		{name: "trailing data", in: `[1] [2]`, wantErr: "unexpected trailing JSON data"},
		{name: "rows not array", in: `{"rows":"nope"}`, wantErr: `"rows" must be a JSON array`},
		{name: "headers not array", in: `{"headers":"nope","rows":[]}`, wantErr: "headers: expected a JSON array"},
		{name: "bad row type", in: `{"headers":["a"],"rows":[123]}`, wantErr: "row 1 must be an array or object"},
		{name: "mixed array objects and arrays", in: `[{"a":1},[2]]`, wantErr: "JSON array must contain only objects or only arrays"},
		{name: "mixed array rows", in: `[[1],2]`, wantErr: "row 2: expected a JSON array"},
		{name: "scalar input", in: `123`, wantErr: "JSON input must be an object or array"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := ParseJSONTable(tc.in, true)
			if err == nil {
				t.Fatalf("ParseJSONTable() error=nil, want %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ParseJSONTable() error=%q, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestParseJSONTableNestedStringEscapes(t *testing.T) {
	_, rows, _, err := ParseJSONTable(`[[["a\"b\\c\nd", "é"]]]`, false)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{`["a\"b\\c\nd","é"]`}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
}

// Nested values are shown as JSON text. They used to be re-encoded through a
// map, which sorted the keys and turned <, > and & into \u003c style escapes.
func TestParseJSONTableNestedValues(t *testing.T) {
	input := `[{
		"name": "alice",
		"link": {"url": "https://example.com/?a=1&b=2", "label": "<home>"},
		"tags": ["x<y", {"z": 1, "a": null}, true, 1.50],
		"empty": {}
	}]`

	header, rows, _, err := ParseJSONTable(input, true)
	if err != nil {
		t.Fatal(err)
	}
	wantHeader := []string{"name", "link", "tags", "empty"}
	if !reflect.DeepEqual(header, wantHeader) {
		t.Fatalf("header = %q, want %q", header, wantHeader)
	}
	want := [][]string{{
		"alice",
		`{"url":"https://example.com/?a=1&b=2","label":"<home>"}`,
		`["x<y",{"z":1,"a":null},true,1.50]`,
		`{}`,
	}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows =\n%q\nwant\n%q", rows, want)
	}
}

// Each level of nesting is a call on the stack. Input nested millions of
// levels deep used to exhaust it, which ends the process and cannot be
// recovered from.
func TestParseJSONTableRejectsExcessiveNesting(t *testing.T) {
	for _, tc := range []struct{ name, open, close string }{
		{"arrays", "[", "]"},
		{"objects", `{"a":`, "}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const depth = 5_000_000
			input := strings.Repeat(tc.open, depth) + "1" + strings.Repeat(tc.close, depth)
			_, _, _, err := ParseJSONTable(input, true)
			if err == nil {
				t.Fatal("expected an error for deeply nested input")
			}
			if !strings.Contains(err.Error(), "nested more than 10000 levels") {
				t.Errorf("error = %q, want it to name the nesting limit", err)
			}
		})
	}
}

func TestParseJSONTableRepeatedKey(t *testing.T) {
	for _, input := range []string{
		`{"id":1,"name":"Jane","id":2}`,
		`[{"id":1,"name":"Jane","id":2}]`,
		`{"rows":[],"rows":[{"id":2,"name":"Jane"}]}`,
	} {
		headers, rows, _, err := ParseJSONTable(input, false)
		if err != nil || !reflect.DeepEqual(headers, []string{"id", "name"}) || !reflect.DeepEqual(rows, [][]string{{"2", "Jane"}}) {
			t.Errorf("%s gave %v, %v, %v", input, headers, rows, err)
		}
	}
}

func TestParseJSONTableShapes(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		useHeader   bool
		wantHeader  []string
		wantRows    [][]string
		wantUseHead bool
	}{
		{
			name: "array of objects",
			in: `[
				{"name":"Alice","age":30,"active":true,"tags":["a","b"],"meta":{"x":1}},
				{"age":31,"name":"Bob","active":false,"tags":[],"meta":null,"extra":"ignored"}
			]`,
			wantHeader: []string{"name", "age", "active", "tags", "meta", "extra"},
			wantRows: [][]string{
				{"Alice", "30", "true", `["a","b"]`, `{"x":1}`, ""},
				{"Bob", "31", "false", "[]", "", "ignored"},
			},
			wantUseHead: true,
		},
		{
			name:        "array of arrays with header",
			in:          `[["Name","Age"],["Alice","30"],["Bob","24"]]`,
			useHeader:   true,
			wantHeader:  []string{"Name", "Age"},
			wantRows:    [][]string{{"Alice", "30"}, {"Bob", "24"}},
			wantUseHead: true,
		},
		{
			name:        "array of arrays without header",
			in:          `[["Alice","30"],["Bob","24"]]`,
			useHeader:   false,
			wantHeader:  nil,
			wantRows:    [][]string{{"Alice", "30"}, {"Bob", "24"}},
			wantUseHead: false,
		},
		{
			name:        "headers and array rows",
			in:          `{"headers":["A","B"],"rows":[["1","2"],["3"]]}`,
			useHeader:   false,
			wantHeader:  []string{"A", "B"},
			wantRows:    [][]string{{"1", "2"}, {"3"}},
			wantUseHead: true,
		},
		{
			name:        "columns alias and object rows",
			in:          `{"columns":["id","name"],"rows":[{"name":"Alice","id":1}]}`,
			wantHeader:  []string{"id", "name"},
			wantRows:    [][]string{{"1", "Alice"}},
			wantUseHead: true,
		},
		{
			name:        "rows without headers",
			in:          `{"rows":[{"a":1},{"a":2}]}`,
			wantHeader:  []string{"a"},
			wantRows:    [][]string{{"1"}, {"2"}},
			wantUseHead: true,
		},
		{
			name:        "data array",
			in:          `{"data":[{"a":1},{"a":2}]}`,
			wantHeader:  []string{"a"},
			wantRows:    [][]string{{"1"}, {"2"}},
			wantUseHead: true,
		},
		{
			name:        "plain object",
			in:          `{"a":1,"b":"x","c":null}`,
			wantHeader:  []string{"a", "b", "c"},
			wantRows:    [][]string{{"1", "x", ""}},
			wantUseHead: true,
		},
		{
			name:        "empty array with header requested",
			in:          `[]`,
			useHeader:   true,
			wantHeader:  nil,
			wantRows:    nil,
			wantUseHead: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			header, rows, useHeader, err := ParseJSONTable(tc.in, tc.useHeader)
			if err != nil {
				t.Fatalf("ParseJSONTable() error: %v", err)
			}
			if !reflect.DeepEqual(header, tc.wantHeader) {
				t.Fatalf("header=%#v, want %#v", header, tc.wantHeader)
			}
			if !reflect.DeepEqual(rows, tc.wantRows) {
				t.Fatalf("rows=%#v, want %#v", rows, tc.wantRows)
			}
			if useHeader != tc.wantUseHead {
				t.Fatalf("useHeader=%v, want %v", useHeader, tc.wantUseHead)
			}
		})
	}
}
