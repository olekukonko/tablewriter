package twwidth_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
)

func TestTabInstanceSetWidthPurgesWidthCache(t *testing.T) {
	orig := twwidth.TabWidth()
	t.Cleanup(func() { twwidth.SetTabWidth(orig) })

	const s = "x\ty"
	twwidth.SetTabWidth(2)
	if got := twwidth.Width(s); got != 4 {
		t.Fatalf("initial width = %d, want 4", got)
	}
	twwidth.TabInstance().SetWidth(6)
	if got := twwidth.Width(s); got != 8 {
		t.Errorf("width after SetWidth = %d, want 8", got)
	}
}

func TestSetTabWidthPurgesWidthCache(t *testing.T) {
	orig := twwidth.TabWidth()
	t.Cleanup(func() { twwidth.SetTabWidth(orig) })

	const s = "a\tb"
	for _, width := range []int{2, 4, 6} {
		twwidth.SetTabWidth(width)
		if got, want := twwidth.Width(s), twwidth.WidthNoCache(s); got != want {
			t.Errorf("Width(%q) after SetTabWidth(%d) = %d, want %d", s, width, got, want)
		}
	}
}

func TestTabinalSetWidth(t *testing.T) {
	t.Setenv("TABWIDTH", "3")

	for _, initialized := range []bool{false, true} {
		for _, width := range []int{1, 2, 32, 0, -1, 33} {
			t.Run(fmt.Sprintf("initialized=%v/width=%d", initialized, width), func(t *testing.T) {
				var tab twwidth.Tabinal
				if initialized {
					if got := tab.Size(); got != 3 {
						t.Fatalf("initial Size() = %d, want 3", got)
					}
				}

				tab.SetWidth(width)
				want := width
				if width <= 0 || width > 32 {
					want = 3
				}
				if got := tab.Size(); got != want {
					t.Fatalf("Size() after SetWidth(%d) = %d, want %d", width, got, want)
				}

				tab.SetWidth(5)
				tab.SetWidth(0)
				if got := tab.Size(); got != 5 {
					t.Fatalf("Size() after changing width = %d, want 5", got)
				}
			})
		}
	}
}

func TestEditorConfigStopsAtRoot(t *testing.T) {
	for _, name := range []string{"TABWIDTH", "TS", "VIM_TABSTOP", "TERM"} {
		t.Setenv(name, "")
	}
	parent := t.TempDir()
	project := filepath.Join(parent, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	for dir, content := range map[string]string{
		parent:  "[*]\nindent_size = 3\n",
		project: "root = true\n\n[*]\ncharset = utf-8\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, ".editorconfig"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	var tab twwidth.Tabinal
	if got := tab.Size(); got != twwidth.TabWidthDefault {
		t.Errorf("Size() = %d, want %d: the search went past root = true", got, twwidth.TabWidthDefault)
	}
}
