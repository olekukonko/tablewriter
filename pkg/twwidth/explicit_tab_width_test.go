package twwidth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExplicitEditorConfigTabWidth(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".editorconfig")
	for _, tc := range []struct {
		settings string
		want     int
	}{
		{"indent_size = 2\ntab_width = 8", 8},
		{"tab_width = 8\nindent_size = 2", 8},
		{"indent_size = 2", 2},
	} {
		if err := os.WriteFile(path, []byte("[*]\n"+tc.settings), 0600); err != nil {
			t.Fatal(err)
		}
		if got := parseEditorConfig(path); got != tc.want {
			t.Errorf("%q gave width %d, want %d", tc.settings, got, tc.want)
		}
	}
}
