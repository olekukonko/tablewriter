package tablewriter

import "testing"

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
