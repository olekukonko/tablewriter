package command

import (
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeJSONError(t *testing.T) {
	if got := normalizeJSONError(io.ErrUnexpectedEOF).Error(); got != "unexpected end of JSON input" {
		t.Fatalf("normalizeJSONError(ErrUnexpectedEOF) = %q", got)
	}
	if got := normalizeJSONError(io.EOF).Error(); got != "EOF" {
		t.Fatalf("normalizeJSONError(EOF) = %q, want EOF preserved", got)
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
