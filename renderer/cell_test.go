package renderer

import (
	"testing"

	"github.com/olekukonko/tablewriter/tw"
)

func TestColumnCountHelpers(t *testing.T) {
	cells := map[int]tw.CellContext{0: {}, 2: {}, 4: {}}
	if got := columnCountFromCells(cells, 9); got != 5 {
		t.Fatalf("columnCountFromCells = %d, want 5", got)
	}
	if got := columnCountFromCells(nil, 7); got != 7 {
		t.Fatalf("columnCountFromCells fallback = %d, want 7", got)
	}
	if got := maxColumnCount[int](nil); got != 0 {
		t.Fatalf("maxColumnCount(nil) = %d, want 0", got)
	}
}

func TestFormatCellPartsAlignment(t *testing.T) {
	padding := tw.Padding{Left: " ", Right: " "}
	tests := []struct {
		name  string
		align tw.Align
		want  string
	}{
		{"left", tw.AlignLeft, " x   "},
		{"right", tw.AlignRight, "   x "},
		{"center", tw.AlignCenter, "  x  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatCellParts("x", 5, padding, tt.align, cellFormatOptions{}).String()
			if got != tt.want {
				t.Fatalf("formatCellParts = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHorizontalMergeWidth(t *testing.T) {
	widths := tw.NewMapper[int, int]().Set(0, 3).Set(1, 2).Set(2, 0).Set(3, 5)
	got := horizontalMergeWidth(widths, 0, 3, horizontalMergeWidthOptions{
		columnLimit:    3,
		separatorWidth: 1,
		clampNegative:  true,
	})
	if got != 6 {
		t.Fatalf("horizontalMergeWidth = %d, want 6", got)
	}
}

func TestResolveCellAlign(t *testing.T) {
	tests := []struct {
		name  string
		align tw.Align
		pos   tw.Position
		want  tw.Align
	}{
		{"explicit left", tw.AlignLeft, tw.Footer, tw.AlignLeft},
		{"explicit right", tw.AlignRight, tw.Header, tw.AlignRight},
		{"none header", tw.AlignNone, tw.Header, tw.AlignCenter},
		{"skip row", tw.Skip, tw.Row, tw.AlignLeft},
		{"malformed footer", tw.Align("bad"), tw.Footer, tw.AlignRight},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveCellAlign(tt.align, tt.pos); got != tt.want {
				t.Fatalf("resolveCellAlign(%v, %v) = %v, want %v", tt.align, tt.pos, got, tt.want)
			}
		})
	}
}
