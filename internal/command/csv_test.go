package command

import (
	"io"
	"slices"
	"strings"
	"testing"
)

func TestNewCSVReaderStreaming(t *testing.T) {
	cfg := CSVConfig{Delimiter: "|", HasHeader: true, InferColumns: true}
	reader := NewCSVReader(strings.NewReader("Name|Age\nAlice|30\nBob|24\n"), cfg)

	header, err := reader.Read()
	if err != nil {
		t.Fatalf("Read() header error: %v", err)
	}
	if strings.Join(header, ",") != "Name,Age" {
		t.Fatalf("header=%#v, want Name,Age", header)
	}
	for _, want := range []string{"Alice,30", "Bob,24"} {
		row, err := reader.Read()
		if err != nil {
			t.Fatalf("Read() row error: %v", err)
		}
		if strings.Join(row, ",") != want {
			t.Fatalf("row=%#v, want %s", row, want)
		}
	}
	if _, err := reader.Read(); err != io.EOF {
		t.Fatalf("final Read() error=%v, want EOF", err)
	}
}

func TestNewCSVReaderInvalidDelimiter(t *testing.T) {
	for _, delimiter := range []string{"\x00", "\"", "\r", "\n", "\xff", "\ufffd"} {
		warnings := 0
		cfg := CSVConfig{
			Delimiter: delimiter,
			Warnf:     func(string, ...any) { warnings++ },
		}
		row, err := NewCSVReader(strings.NewReader("a,b\n"), cfg).Read()
		if err != nil || !slices.Equal(row, []string{"a", "b"}) || warnings != 1 {
			t.Errorf("delimiter %q: row=%q err=%v warnings=%d, want [a b], nil, 1", delimiter, row, err, warnings)
		}
	}
}

func TestParseDelimiter(t *testing.T) {
	tests := []struct {
		in       string
		wantRune rune
		wantOK   bool
	}{
		{in: ",", wantRune: ',', wantOK: true},
		{in: "|", wantRune: '|', wantOK: true},
		{in: "\\t", wantRune: '\t', wantOK: true},
		{in: "\t", wantRune: '\t', wantOK: true},
		{in: "ab", wantRune: 'a', wantOK: true},
		{in: "§", wantRune: '§', wantOK: true},
		{in: "", wantRune: ',', wantOK: false},
		{in: "\"abc", wantRune: ',', wantOK: false},
		{in: "\x00", wantRune: ',', wantOK: false},
		{in: "\r", wantRune: ',', wantOK: false},
		{in: "\n", wantRune: ',', wantOK: false},
		{in: "\xff", wantRune: ',', wantOK: false},
		{in: "\ufffd", wantRune: ',', wantOK: false},
	}
	for _, tc := range tests {
		gotRune, gotOK := parseDelimiter(tc.in)
		if gotRune != tc.wantRune || gotOK != tc.wantOK {
			t.Fatalf("parseDelimiter(%q)=(%q,%v), want (%q,%v)", tc.in, gotRune, gotOK, tc.wantRune, tc.wantOK)
		}
	}
}

func TestReadCSV(t *testing.T) {
	tests := []struct {
		name string
		in   string
		cfg  CSVConfig
		want TableData
	}{
		{
			name: "header and rows",
			in:   "Name,Age\nAlice,30\nBob,24\n",
			cfg:  CSVConfig{HasHeader: true, InferColumns: true},
			want: TableData{
				Header:    []string{"Name", "Age"},
				Rows:      [][]string{{"Alice", "30"}, {"Bob", "24"}},
				HasHeader: true,
			},
		},
		{
			name: "no header",
			in:   "Alice,30\nBob,24\n",
			cfg:  CSVConfig{HasHeader: false, InferColumns: true},
			want: TableData{
				Rows:      [][]string{{"Alice", "30"}, {"Bob", "24"}},
				HasHeader: false,
			},
		},
		{
			name: "ragged rows are padded",
			in:   "Name,Age,City\nAlice,30\nBob,24,Paris\n",
			cfg:  CSVConfig{HasHeader: true, InferColumns: true},
			want: TableData{
				Header:    []string{"Name", "Age", "City"},
				Rows:      [][]string{{"Alice", "30", ""}, {"Bob", "24", "Paris"}},
				HasHeader: true,
			},
		},
		{
			name: "header only",
			in:   "Name,Age\n",
			cfg:  CSVConfig{HasHeader: true, InferColumns: true},
			want: TableData{
				Header:    []string{"Name", "Age"},
				HasHeader: true,
			},
		},
		{
			name: "empty input",
			in:   "",
			cfg:  CSVConfig{HasHeader: true, InferColumns: true},
			want: TableData{HasHeader: true},
		},
		{
			name: "pipe delimiter",
			in:   "Name|Age\nAlice|30\n",
			cfg:  CSVConfig{Delimiter: "|", HasHeader: true, InferColumns: true},
			want: TableData{
				Header:    []string{"Name", "Age"},
				Rows:      [][]string{{"Alice", "30"}},
				HasHeader: true,
			},
		},
		{
			name: "escaped tab delimiter",
			in:   "Name\tAge\nAlice\t30\n",
			cfg:  CSVConfig{Delimiter: "\\t", HasHeader: true, InferColumns: true},
			want: TableData{
				Header:    []string{"Name", "Age"},
				Rows:      [][]string{{"Alice", "30"}},
				HasHeader: true,
			},
		},
		{
			name: "literal tab delimiter",
			in:   "Name\tAge\nAlice\t30\n",
			cfg:  CSVConfig{Delimiter: "\t", HasHeader: true, InferColumns: true},
			want: TableData{
				Header:    []string{"Name", "Age"},
				Rows:      [][]string{{"Alice", "30"}},
				HasHeader: true,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReadCSV(strings.NewReader(tc.in), tc.cfg)
			if err != nil {
				t.Fatalf("ReadCSV() error: %v", err)
			}
			assertTableData(t, tc.name, got, tc.want)
		})
	}
}

func TestReadCSVRaggedWithoutInference(t *testing.T) {
	got, err := ReadCSV(strings.NewReader("Name,Age\nAlice\n"), CSVConfig{HasHeader: true})
	if err == nil {
		t.Fatalf("ReadCSV() error=nil, want wrong number of fields")
	}
	if !strings.Contains(err.Error(), "wrong number of fields") {
		t.Fatalf("ReadCSV() error=%q, want wrong number of fields", err)
	}
	if !got.HasHeader {
		t.Fatalf("HasHeader=false, want true")
	}
}

func TestTableDataNormalize(t *testing.T) {
	data := TableData{
		Header: []string{"A"},
		Rows:   [][]string{{"1"}, {"2", "3", "4"}},
	}
	if got := data.MaxColumns(); got != 3 {
		t.Fatalf("MaxColumns()=%d, want 3", got)
	}
	data.Normalize()
	want := TableData{
		Header: []string{"A", "", ""},
		Rows:   [][]string{{"1", "", ""}, {"2", "3", "4"}},
	}
	assertTableData(t, "normalize", data, want)
	if data.Empty() {
		t.Fatalf("Empty()=true, want false")
	}
}

func TestCSVUTF8BOM(t *testing.T) {
	const input = "\ufeff\"Product\";\"Colour\"\nTea;Green\n"
	cfg := CSVConfig{Delimiter: ";", HasHeader: true}
	want := []string{"Product", "Colour"}

	data, err := ReadCSV(strings.NewReader(input), cfg)
	if err != nil || !slices.Equal(data.Header, want) {
		t.Errorf("batch header = %#v %v, want %#v", data.Header, err, want)
	}

	header, err := NewCSVReader(strings.NewReader(input), cfg).Read()
	if err != nil || !slices.Equal(header, want) {
		t.Errorf("streaming header = %#v %v, want %#v", header, err, want)
	}
}
