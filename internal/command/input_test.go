package command

import (
	"strings"
	"testing"
)

func TestParseInputCSV(t *testing.T) {
	result, err := ParseInput("Name,Age,City\nAlice,30\nBob,24,Paris\n", InputConfig{
		Format:       "auto",
		HasHeader:    true,
		InferColumns: true,
	})
	if err != nil {
		t.Fatalf("ParseInput() error: %v", err)
	}
	if result.Format != "csv" {
		t.Fatalf("Format=%q, want csv", result.Format)
	}
	want := TableData{
		Header:    []string{"Name", "Age", "City"},
		Rows:      [][]string{{"Alice", "30", ""}, {"Bob", "24", "Paris"}},
		HasHeader: true,
	}
	assertTableData(t, "csv", result.Data, want)
}

func TestParseInputErrorsIncludeResolvedFormat(t *testing.T) {
	tests := []struct {
		name       string
		in         string
		cfg        InputConfig
		wantFormat string
		wantErr    string
	}{
		{
			name:       "bad json",
			in:         `{"bad"`,
			cfg:        InputConfig{Format: "auto"},
			wantFormat: "json",
			wantErr:    "unexpected end of JSON input",
		},
		{
			name:       "ragged csv without inference",
			in:         "Name,Age\nAlice\n",
			cfg:        InputConfig{Format: "auto", HasHeader: true, InferColumns: false},
			wantFormat: "csv",
			wantErr:    "wrong number of fields",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseInput(tc.in, tc.cfg)
			if err == nil {
				t.Fatalf("ParseInput() error=nil, want %q", tc.wantErr)
			}
			if result.Format != tc.wantFormat {
				t.Fatalf("Format=%q, want %q", result.Format, tc.wantFormat)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error=%q, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestParseInputExplicitCSVDoesNotAutoDetectJSON(t *testing.T) {
	result, err := ParseInput(`[1,2]`, InputConfig{Format: "csv", HasHeader: false, InferColumns: true})
	if err != nil {
		t.Fatalf("ParseInput() error: %v", err)
	}
	if result.Format != "csv" {
		t.Fatalf("Format=%q, want csv", result.Format)
	}
	if len(result.Data.Rows) != 1 || len(result.Data.Rows[0]) != 2 ||
		result.Data.Rows[0][0] != "[1" || result.Data.Rows[0][1] != "2]" {
		t.Fatalf("Rows=%#v, want CSV cells [1 and 2]", result.Data.Rows)
	}
}

func TestParseInputJSONArrayRowsWithoutHeader(t *testing.T) {
	result, err := ParseInput(`[[1],[2,3]]`, InputConfig{Format: "json", HasHeader: false})
	if err != nil {
		t.Fatalf("ParseInput() error: %v", err)
	}
	want := TableData{
		Rows:      [][]string{{"1", ""}, {"2", "3"}},
		HasHeader: false,
	}
	assertTableData(t, "json rows", result.Data, want)
}

func TestParseInputJSONNormalizesRaggedRows(t *testing.T) {
	result, err := ParseInput(`{"headers":["A","B","C"],"rows":[["1"],["2","3"]]}`, InputConfig{Format: "auto"})
	if err != nil {
		t.Fatalf("ParseInput() error: %v", err)
	}
	if result.Format != "json" {
		t.Fatalf("Format=%q, want json", result.Format)
	}
	want := TableData{
		Header:    []string{"A", "B", "C"},
		Rows:      [][]string{{"1", "", ""}, {"2", "3", ""}},
		HasHeader: true,
	}
	assertTableData(t, "json", result.Data, want)
}

func TestResolveInputFormat(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		input     string
		want      string
	}{
		{name: "auto object", requested: "auto", input: `  {"a":1}`, want: "json"},
		{name: "auto array", requested: "auto", input: "\n[1,2]", want: "json"},
		{name: "auto csv", requested: "auto", input: "a,b\n1,2\n", want: "csv"},
		{name: "auto empty", requested: "auto", input: "  ", want: "csv"},
		{name: "explicit json overrides csv text", requested: " JSON ", input: "a,b\n", want: "json"},
		{name: "explicit csv overrides json text", requested: "csv", input: `{"a":1}`, want: "csv"},
		{name: "invalid falls back to auto json", requested: "bogus", input: `[1]`, want: "json"},
		{name: "invalid falls back to auto csv", requested: "bogus", input: "a,b", want: "csv"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveInputFormat(tc.requested, tc.input); got != tc.want {
				t.Fatalf("ResolveInputFormat(%q,%q)=%q, want %q", tc.requested, tc.input, got, tc.want)
			}
		})
	}
}
