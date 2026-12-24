package tablewriter

import (
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter/tw"
)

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
