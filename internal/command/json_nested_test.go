package command

import (
	"reflect"
	"testing"
)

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
