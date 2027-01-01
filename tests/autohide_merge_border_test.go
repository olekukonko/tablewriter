package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func TestAutoHideVerticalMergeOuterBorders(t *testing.T) {
	t.Run("LeftHiddenBlueprint", func(t *testing.T) {
		var buf bytes.Buffer
		tbl := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
				Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
			})),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			}),
		)
		tbl.Header("Hidden", "Group", "Item")
		if err := tbl.Append("", "Same", "A"); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Append("", "Same", "B"); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Render(); err != nil {
			t.Fatal(err)
		}

		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) < 5 {
			t.Fatalf("unexpected output:\n%s", buf.String())
		}
		sep := lines[4]
		if !strings.HasPrefix(sep, "│") {
			t.Fatalf("expected separator left border '│', got %q\nfull table:\n%s", sep, buf.String())
		}
	})

	t.Run("LeftHiddenOcean", func(t *testing.T) {
		var buf bytes.Buffer
		tbl := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithRenderer(renderer.NewOcean()),
			tablewriter.WithRendition(tw.Rendition{
				Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
			}),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			}),
		)
		tbl.Header("Hidden", "Group", "Item")
		if err := tbl.Append("", "Same", "A"); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Append("", "Same", "B"); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Render(); err != nil {
			t.Fatal(err)
		}

		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) < 5 {
			t.Fatalf("unexpected output:\n%s", buf.String())
		}
		sep := lines[4]
		if !strings.HasPrefix(sep, "│") {
			t.Fatalf("expected separator left border '│', got %q\nfull table:\n%s", sep, buf.String())
		}
	})

	t.Run("LeftHiddenColorized", func(t *testing.T) {
		var buf bytes.Buffer
		tbl := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithRenderer(renderer.NewColorized(renderer.ColorizedConfig{
				Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
			})),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			}),
		)
		tbl.Header("Hidden", "Group", "Item")
		if err := tbl.Append("", "Same", "A"); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Append("", "Same", "B"); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Render(); err != nil {
			t.Fatal(err)
		}

		lines := strings.Split(strings.TrimSpace(StripColors(buf.String())), "\n")
		if len(lines) < 5 {
			t.Fatalf("unexpected output:\n%s", buf.String())
		}
		sep := lines[4]
		if !strings.HasPrefix(sep, "│") {
			t.Fatalf("expected separator left border '│', got %q\nfull table:\n%s", sep, buf.String())
		}
	})

	t.Run("RightHiddenColorized", func(t *testing.T) {
		var buf bytes.Buffer
		tbl := tablewriter.NewTable(&buf,
			tablewriter.WithAutoHide(tw.On),
			tablewriter.WithRenderer(renderer.NewColorized(renderer.ColorizedConfig{
				Settings: tw.Settings{Separators: tw.Separators{BetweenRows: tw.On}},
			})),
			tablewriter.WithConfig(tablewriter.Config{
				Row: tw.CellConfig{Merging: tw.CellMerging{Mode: tw.MergeVertical}},
			}),
		)
		tbl.Header("Item", "Group", "Hidden")
		if err := tbl.Append("A", "Same", ""); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Append("B", "Same", ""); err != nil {
			t.Fatal(err)
		}
		if err := tbl.Render(); err != nil {
			t.Fatal(err)
		}

		lines := strings.Split(strings.TrimSpace(StripColors(buf.String())), "\n")
		if len(lines) < 5 {
			t.Fatalf("unexpected output:\n%s", buf.String())
		}
		sep := lines[4]
		if !strings.HasSuffix(sep, "│") {
			t.Fatalf("expected separator right border '│', got %q\nfull table:\n%s", sep, buf.String())
		}
	})
}
