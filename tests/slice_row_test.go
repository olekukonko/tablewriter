package tests

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

type sliceRowRecord []string

type sliceRowLevel int

func (l sliceRowLevel) String() string {
	return [...]string{"low", "high"}[l]
}

// sliceRowTags is a slice that knows how to print itself, so it stays one cell.
type sliceRowTags []string

func (s sliceRowTags) String() string { return strings.Join(s, "+") }

// cellsOf returns the trimmed cells of each content line of a rendered table.
func cellsOf(out string) [][]string {
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if !strings.HasPrefix(line, "│") {
			continue
		}
		parts := strings.Split(strings.Trim(line, "│"), "│")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		rows = append(rows, parts)
	}
	return rows
}

func sameCells(a, b [][]string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.Join(a[i], "\x00") != strings.Join(b[i], "\x00") || len(a[i]) != len(b[i]) {
			return false
		}
	}
	return true
}

// A row is one cell per element for every slice or array, not only for the
// element types that are listed by name.
func TestAppendExpandsAnySliceRow(t *testing.T) {
	one := 1
	cases := []struct {
		name string
		row  any
		want []string
	}{
		{"named string slice", sliceRowRecord{"a", "b"}, []string{"a", "b"}},
		{"array", [2]string{"a", "b"}, []string{"a", "b"}},
		{"array of ints", [3]int{1, 2, 3}, []string{"1", "2", "3"}},
		{"durations", []time.Duration{time.Second, 2 * time.Minute}, []string{"1s", "2m0s"}},
		{"stringer elements", []sliceRowLevel{0, 1}, []string{"low", "high"}},
		{"errors", []error{errors.New("x"), nil}, []string{"x", ""}},
		{"pointers", []*int{&one, nil}, []string{"1", ""}},
		{"nested slices stay cells", [][]string{{"a", "b"}, {"c"}}, []string{"[a b]", "[c]"}},
		{"a slice that is a Stringer stays one cell", sliceRowTags{"a", "b"}, []string{"a+b"}},
		{"net.IP stays one cell", net.IPv4(10, 0, 0, 1), []string{"10.0.0.1"}},
		{"plain strings", []string{"a", "b"}, []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, stream := range []bool{false, true} {
				var buf bytes.Buffer
				opts := []tablewriter.Option{}
				if stream {
					opts = append(opts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
				}
				table := tablewriter.NewTable(&buf, opts...)
				if stream {
					if err := table.Start(); err != nil {
						t.Fatalf("Start: %v", err)
					}
				}
				if err := table.Append(tc.row); err != nil {
					t.Fatalf("Append: %v", err)
				}
				var err error
				if stream {
					err = table.Close()
				} else {
					err = table.Render()
				}
				if err != nil {
					t.Fatalf("render: %v", err)
				}
				if got := cellsOf(buf.String()); !sameCells(got, [][]string{tc.want}) {
					t.Errorf("stream=%v: cells = %q, want %q\n%s", stream, got, tc.want, buf.String())
				}
			}
		})
	}
}

func TestBulkExpandsNamedSliceRows(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf)
	if err := table.Bulk([]sliceRowRecord{{"a", "b"}, {"c", "d"}}); err != nil {
		t.Fatalf("Bulk: %v", err)
	}
	if err := table.Bulk([][2]int{{1, 2}}); err != nil {
		t.Fatalf("Bulk: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := [][]string{{"a", "b"}, {"c", "d"}, {"1", "2"}}
	if got := cellsOf(buf.String()); !sameCells(got, want) {
		t.Errorf("cells = %q, want %q\n%s", got, want, buf.String())
	}
}

// A table-wide stringer for a slice type still decides what its cells are.
func TestSliceRowStringerTakesPrecedence(t *testing.T) {
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithStringer(func(r sliceRowRecord) []string {
		return []string{strings.Join(r, "-")}
	}))
	if err := table.Append(sliceRowRecord{"a", "b"}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := table.Render(); err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := [][]string{{"a-b"}}
	if got := cellsOf(buf.String()); !sameCells(got, want) {
		t.Errorf("cells = %q, want %q\n%s", got, want, buf.String())
	}
}
