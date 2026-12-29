package tests

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type taggedNote struct {
	Note string `tw:"max_width=8,pad_left=*,align=right"`
	N    int
}

func sharedRowConfig() tw.CellConfig {
	return tw.CellConfig{
		Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
		ColMaxWidths: tw.CellWidth{PerColumn: tw.NewMapper[int, int]().Set(1, 30)},
		Padding:      tw.CellPadding{Global: tw.PaddingDefault, PerColumn: []tw.Padding{{}, {}}},
		Alignment:    tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignLeft}},
	}
}

// WithRowConfig stored the caller's config as it was, maps and slices
// included. Struct tags on a row write per-column settings into them, so the
// caller's config changed, and with it every other table made from it.
func TestSectionConfigOptionDoesNotChangeCallersConfig(t *testing.T) {
	rowCfg := sharedRowConfig()

	var first bytes.Buffer
	table := tablewriter.NewTable(&first, tablewriter.WithRowConfig(rowCfg))
	if err := table.Append(taggedNote{"a long note here", 1}); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "table with struct tags", first.String(), `
┌────────┬───┐
│*a long │ 1 │
│***note │   │
│***here │   │
└────────┴───┘
`)

	if rowCfg.ColMaxWidths.PerColumn.Has(0) {
		t.Errorf("caller's max widths changed: %v", rowCfg.ColMaxWidths.PerColumn)
	}
	if rowCfg.Padding.PerColumn[0].Paddable() {
		t.Errorf("caller's padding changed: %+v", rowCfg.Padding.PerColumn)
	}
	if rowCfg.Alignment.PerColumn[0] != tw.AlignLeft {
		t.Errorf("caller's alignment changed: %v", rowCfg.Alignment.PerColumn)
	}

	var second bytes.Buffer
	other := tablewriter.NewTable(&second, tablewriter.WithRowConfig(rowCfg))
	if err := other.Append("another long note", "2"); err != nil {
		t.Fatal(err)
	}
	if err := other.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "second table from the same config", second.String(), `
┌───────────────────┬───┐
│ another long note │ 2 │
└───────────────────┴───┘
`)
}

// The options that take per-column padding or an alignment config copy too.
func TestPerColumnOptionsDoNotChangeCallersSlices(t *testing.T) {
	padding := []tw.Padding{{}, {}}
	alignment := tw.CellAlignment{PerColumn: []tw.Align{tw.AlignLeft, tw.AlignLeft}}

	table := tablewriter.NewTable(&bytes.Buffer{},
		tablewriter.WithRowPaddingPerColumn(padding),
		tablewriter.WithRowAlignmentConfig(alignment),
	)
	if err := table.Append(taggedNote{"a long note here", 1}); err != nil {
		t.Fatal(err)
	}
	if padding[0].Paddable() {
		t.Errorf("caller's padding changed: %+v", padding)
	}
	if alignment.PerColumn[0] != tw.AlignLeft {
		t.Errorf("caller's alignment changed: %v", alignment.PerColumn)
	}
}

// What the caller configured still applies to the table it was given to.
func TestSectionConfigOptionKeepsSettings(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithRowConfig(tw.CellConfig{
		Formatting:   tw.CellFormatting{AutoWrap: tw.WrapNormal},
		ColMaxWidths: tw.CellWidth{PerColumn: tw.NewMapper[int, int]().Set(0, 8)},
		Padding:      tw.CellPadding{Global: tw.PaddingDefault, PerColumn: []tw.Padding{{Left: ">", Right: " ", Overwrite: true}}},
		Alignment:    tw.CellAlignment{PerColumn: []tw.Align{tw.AlignRight}},
	}))
	if err := table.Append("one two three", "x"); err != nil {
		t.Fatal(err)
	}
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	visualCheck(t, "configured column", buf.String(), `
┌───────┬───┐
│>>>one │ x │
│>>>two │   │
│>three │   │
└───────┴───┘
`)
}

// Every slice and map of a section config is copied, so a field added to
// tw.CellConfig later cannot be left out of the copy unnoticed.
func TestSectionConfigOptionsCopyEveryField(t *testing.T) {
	var given tw.CellConfig
	paths := fillReferences(reflect.ValueOf(&given).Elem(), "CellConfig")
	if len(paths) == 0 {
		t.Fatal("no slice or map found in tw.CellConfig")
	}

	cfg := tablewriter.NewTable(&bytes.Buffer{},
		tablewriter.WithHeaderConfig(given),
		tablewriter.WithRowConfig(given),
		tablewriter.WithFooterConfig(given),
	).Config()

	want := references(reflect.ValueOf(given), "CellConfig")
	for section, stored := range map[string]tw.CellConfig{"header": cfg.Header, "row": cfg.Row, "footer": cfg.Footer} {
		got := references(reflect.ValueOf(stored), "CellConfig")
		for _, path := range paths {
			if got[path] == 0 {
				t.Errorf("%s: %s was dropped", section, path)
			} else if got[path] == want[path] {
				t.Errorf("%s: %s is shared with the caller", section, path)
			}
		}
	}
}

// fillReferences gives every slice and map field in v one element and returns
// their paths.
func fillReferences(v reflect.Value, path string) []string {
	switch v.Kind() {
	case reflect.Struct:
		var paths []string
		for i := 0; i < v.NumField(); i++ {
			paths = append(paths, fillReferences(v.Field(i), path+"."+v.Type().Field(i).Name)...)
		}
		return paths
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		return []string{path}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(reflect.Zero(v.Type().Key()), reflect.Zero(v.Type().Elem()))
		return []string{path}
	default:
		return nil
	}
}

// references maps the path of every slice and map field in v to its address.
func references(v reflect.Value, path string) map[string]uintptr {
	found := map[string]uintptr{}
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			for p, address := range references(v.Field(i), path+"."+v.Type().Field(i).Name) {
				found[p] = address
			}
		}
	case reflect.Slice, reflect.Map:
		found[path] = v.Pointer()
	}
	return found
}
