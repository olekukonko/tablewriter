package twwidth

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const (
	TabString       Tab = '\t'
	TabWidthDefault     = 8
)

var (
	globalTab     *Tabinal
	globalTabOnce sync.Once
)

type Tab rune

func (t Tab) Byte() byte {
	return byte(t)
}

// IsTab returns true if t equals the default tab.
func (t Tab) IsTab() bool {
	return t == TabString
}

func (t Tab) Rune() rune {
	return rune(t)
}

func (t Tab) String() string {
	return string(t)
}

type Tabinal struct {
	once  sync.Once
	width int
	mu    sync.RWMutex
}

// SetWidth sets the tab width if valid (1–32).
func (t *Tabinal) SetWidth(w int) {
	if w <= 0 || w > 32 {
		return
	}
	t.once.Do(t.init)
	t.mu.Lock()
	t.width = w
	t.mu.Unlock()

	// The singleton can also be updated directly through TabInstance.
	if t == TabInstance() {
		mu.Lock()
		widthCache.Purge()
		mu.Unlock()
	}
}

// Size returns the current tab width, default if unset.
func (t *Tabinal) Size() int {
	t.once.Do(t.init)

	t.mu.RLock()
	w := t.width
	t.mu.RUnlock()

	if w <= 0 {
		return TabWidthDefault
	}
	return w
}

func (t *Tabinal) String() string {
	return TabString.String()
}

// detect determines tab width using env, editorconfig, project, or term.
func (t *Tabinal) detect() int {
	if w := envInt("TABWIDTH"); w > 0 {
		return clamp(w)
	}
	if w := envInt("TS"); w > 0 {
		return clamp(w)
	}
	if w := envInt("VIM_TABSTOP"); w > 0 {
		return clamp(w)
	}
	if w := editorConfigTabWidth(); w > 0 {
		return w
	}
	if w := projectHeuristic(); w > 0 {
		return w
	}
	if w := termHeuristic(); w > 0 {
		return w
	}
	return 0
}

func (t *Tabinal) init() {
	w := t.detect()
	t.mu.Lock()
	t.width = w
	t.mu.Unlock()
}

// IsTab returns true if r is a tab rune.
func IsTab(r rune) bool {
	return r == TabString.Rune()
}

// SetTabWidth sets the global tab width.
func SetTabWidth(w int) {
	TabInstance().SetWidth(w)
}

// TabInstance returns the singleton Tabinal.
func TabInstance() *Tabinal {
	globalTabOnce.Do(func() {
		globalTab = &Tabinal{}
	})
	return globalTab
}

// TabWidth returns the detected global tab width.
func TabWidth() int {
	return TabInstance().Size()
}

func clamp(w int) int {
	if w <= 0 {
		return 0
	}
	if w > 32 {
		return 32
	}
	return w
}

func editorConfigTabWidth() int {
	dir, err := os.Getwd()
	if err != nil {
		return 0
	}

	for dir != "" && dir != "/" && dir != "." {
		path := filepath.Join(dir, ".editorconfig")
		if w := parseEditorConfig(path); w > 0 {
			return clamp(w)
		}
		if isEditorConfigRoot(path) {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return 0
}

func envInt(k string) int {
	v := os.Getenv(k)
	w, _ := strconv.Atoi(v)
	return w
}

func isEditorConfigRoot(path string) bool {
	content, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			break
		}
		key, val, ok := strings.Cut(line, "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "root") {
			return strings.EqualFold(strings.TrimSpace(val), "true")
		}
	}
	return false
}

// parseEditorConfig reads tab_width or indent_size from a file.
func parseEditorConfig(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	inMatch := false
	indentWidth := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			pattern := line[1 : len(line)-1]
			inMatch = pattern == "*"

			knownExts := []string{".go", ".py", ".js", ".ts", ".java", ".rs"}
			for _, ext := range knownExts {
				if patternHasExt(pattern, ext) {
					inMatch = true
					break
				}
			}
			continue
		}

		if !inMatch {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch key {
		case "tab_width":
			if w, err := strconv.Atoi(val); err == nil && w > 0 {
				return clamp(w)
			}
		case "indent_size":
			if val == "tab" {
				continue
			}
			if w, err := strconv.Atoi(val); err == nil && w > 0 {
				if indentWidth == 0 {
					indentWidth = clamp(w)
				}
			}
		}
	}

	return indentWidth
}

// patternHasExt reports whether an editorconfig section pattern ends in ext, so
// that it names files with that extension: "*.js" and "*.{js,py}" do, while
// "*.json", "*.jsx", "*.js.map" and "*.js-backup" do not. A brace list counts
// only when it is the last part of the pattern and ext is one of its entries.
func patternHasExt(pattern, ext string) bool {
	pattern = strings.TrimSpace(pattern)
	if strings.HasSuffix(pattern, ext) {
		return true
	}
	if !strings.HasSuffix(pattern, "}") {
		return false
	}
	open := strings.LastIndex(pattern, "{")
	if open < 1 || pattern[open-1] != '.' {
		return false
	}
	name := strings.TrimPrefix(ext, ".")
	for _, item := range strings.Split(pattern[open+1:len(pattern)-1], ",") {
		if strings.TrimSpace(item) == name {
			return true
		}
	}
	return false
}

// projectHeuristic returns 4 for known project types.
func projectHeuristic() int {
	dir, err := os.Getwd()
	if err != nil {
		return 0
	}

	indicators := []string{
		"go.mod", "go.sum",
		"package.json", "package-lock.json", "yarn.lock", "pnpm-lock.yaml",
		"setup.py", "pyproject.toml", "requirements.txt", "Pipfile",
		"pom.xml", "build.gradle", "build.gradle.kts",
		"Cargo.toml",
		"composer.json",
	}

	for _, indicator := range indicators {
		if _, err := os.Stat(filepath.Join(dir, indicator)); err == nil {
			return 4
		}
	}

	patterns := []string{"*.go", "*.py", "*.js", "*.ts", "*.java", "*.rs"}
	for _, pattern := range patterns {
		if matches, _ := filepath.Glob(filepath.Join(dir, pattern)); len(matches) > 0 {
			return 4
		}
	}

	return 0
}

// termHeuristic returns a default width based on the TERM variable.
func termHeuristic() int {
	termEnv := strings.ToLower(os.Getenv("TERM"))
	if termEnv == "" {
		return 0
	}

	if strings.Contains(termEnv, "vt52") {
		return 2
	}

	if strings.Contains(termEnv, "xterm") ||
		strings.Contains(termEnv, "screen") ||
		strings.Contains(termEnv, "tmux") ||
		strings.Contains(termEnv, "linux") ||
		strings.Contains(termEnv, "ansi") ||
		strings.Contains(termEnv, "rxvt") {
		return TabWidthDefault
	}

	return 0
}
