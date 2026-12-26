package twwidth

import (
	"os"
	"path/filepath"
	"testing"
)

// A section was matched when its pattern merely contained a known extension,
// so "[*.json]" counted as a ".js" section and "[*.rst]" as a ".rs" one.
func TestParseEditorConfigMatchesWholeExtension(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    int
	}{
		{"json is not js", "[*.json]\nindent_size = 2\n", 0},
		{"jsx is not js", "[*.jsx]\ntab_width = 2\n", 0},
		{"rst is not rs", "[*.rst]\ntab_width = 3\n", 0},
		{"toml and tsv are not ts", "[*.{toml,tsv}]\ntab_width = 3\n", 0},
		{"later section is still read", "[*.json]\ntab_width = 2\n\n[*.go]\ntab_width = 4\n", 4},
		{"js", "[*.js]\ntab_width = 2\n", 2},
		{"go", "[*.go]\ntab_width = 4\n", 4},
		{"brace list", "[*.{js,py}]\ntab_width = 2\n", 2},
		{"brace list with a longer name first", "[*.{json,js}]\ntab_width = 2\n", 2},
		{"path glob", "[lib/**.rs]\ntab_width = 6\n", 6},
		{"js.map is not js", "[*.js.map]\ntab_width = 2\n", 0},
		{"js-backup is not js", "[*.js-backup]\ntab_width = 2\n", 0},
		{"go~ is not go", "[*.go~]\ntab_width = 2\n", 0},
		{"extension in a directory name", "[src.js/*.txt]\ntab_width = 2\n", 0},
		{"brace list that is not last", "[*.{js,ts}.map]\ntab_width = 2\n", 0},
		{"brace list entry with a suffix", "[*.{js.map,css}]\ntab_width = 2\n", 0},
		{"brace list without a dot", "[{js,py}]\ntab_width = 2\n", 0},
		{"brace list with spaces", "[*.{ts, py}]\ntab_width = 3\n", 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".editorconfig")
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := parseEditorConfig(path); got != tc.want {
				t.Errorf("parseEditorConfig() = %d, want %d", got, tc.want)
			}
		})
	}
}
