package tests

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestSVGVerticalMergeMultilineRows(t *testing.T) {
	cfg := renderer.SVGConfig{
		FontSize:         14,
		LineHeightFactor: 1.4,
		Padding:          10,
		StrokeWidth:      1,
	}
	singleRowH := cfg.FontSize*cfg.LineHeightFactor + 2*cfg.Padding

	t.Run("2-line first row in 2-row vertical merge", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewSVG(cfg)),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			}),
		)
		table.Header([]string{"Cat", "Item"})
		if err := table.Append([]string{"Fruit", "Red\nApple"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Append([]string{"Fruit", "Banana"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		svg := buf.String()
		// 3 visual body lines spanned: height = 3*singleRowH + 2*StrokeWidth
		wantHeight := fmt.Sprintf(`height="%.2f"`, 3*singleRowH+2*cfg.StrokeWidth)
		if !strings.Contains(svg, wantHeight) {
			t.Fatalf("expected merged cell rect with %s, got:\n%s", wantHeight, svg)
		}
		if got := strings.Count(svg, ">Fruit</text>"); got != 1 {
			t.Fatalf("expected Fruit rendered once, got %d:\n%s", got, svg)
		}
		// Header (2 rects) + Fruit merged rect (1) + 3 Item rects (Red, Apple, Banana) = 6 rects total.
		if got := strings.Count(svg, "<rect "); got != 6 {
			t.Fatalf("expected 6 <rect> elements (no stray unmerged cell for col 0 on Banana), got %d:\n%s", got, svg)
		}
	})

	t.Run("3-line first row in 2-row vertical merge", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewSVG(cfg)),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			}),
		)
		table.Header([]string{"Cat", "Item"})
		if err := table.Append([]string{"Fruit", "Red\nCrisp\nApple"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Append([]string{"Fruit", "Banana"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		svg := buf.String()
		// 4 visual body lines spanned: height = 4*singleRowH + 3*StrokeWidth
		wantHeight := fmt.Sprintf(`height="%.2f"`, 4*singleRowH+3*cfg.StrokeWidth)
		if !strings.Contains(svg, wantHeight) {
			t.Fatalf("expected merged cell rect with %s, got:\n%s", wantHeight, svg)
		}
		if got := strings.Count(svg, ">Fruit</text>"); got != 1 {
			t.Fatalf("expected Fruit rendered once, got %d:\n%s", got, svg)
		}
		// Header (2) + Fruit merged (1) + 4 Item rects = 7 rects total.
		if got := strings.Count(svg, "<rect "); got != 7 {
			t.Fatalf("expected 7 <rect> elements, got %d:\n%s", got, svg)
		}
	})

	t.Run("hierarchical merge with multiline rows", func(t *testing.T) {
		var buf bytes.Buffer
		table := tablewriter.NewTable(&buf,
			tablewriter.WithRenderer(renderer.NewSVG(cfg)),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeHierarchical}},
			}),
		)
		table.Header([]string{"Region", "City"})
		if err := table.Append([]string{"West", "San\nFrancisco"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Append([]string{"West", "Los\nAngeles"}); err != nil {
			t.Fatal(err)
		}
		if err := table.Render(); err != nil {
			t.Fatal(err)
		}

		svg := buf.String()
		// 4 visual body lines spanned: height = 4*singleRowH + 3*StrokeWidth
		wantHeight := fmt.Sprintf(`height="%.2f"`, 4*singleRowH+3*cfg.StrokeWidth)
		if !strings.Contains(svg, wantHeight) {
			t.Fatalf("expected merged cell rect with %s, got:\n%s", wantHeight, svg)
		}
		if got := strings.Count(svg, ">West</text>"); got != 1 {
			t.Fatalf("expected West rendered once, got %d:\n%s", got, svg)
		}
		// Header (2) + West merged (1) + 4 City rects = 7 rects total.
		if got := strings.Count(svg, "<rect "); got != 7 {
			t.Fatalf("expected 7 <rect> elements, got %d:\n%s", got, svg)
		}
	})
}
