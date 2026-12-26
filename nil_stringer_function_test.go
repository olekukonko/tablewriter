package tablewriter

import "testing"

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
