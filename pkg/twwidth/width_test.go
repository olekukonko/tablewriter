package twwidth

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/clipperhouse/displaywidth"
	"github.com/mattn/go-runewidth"

	"github.com/olekukonko/tablewriter/pkg/twcache"
)

func helperProcess() {
	if IsEastAsian() {
		fmt.Fprint(os.Stdout, "true")
	} else {
		fmt.Fprint(os.Stdout, "false")
	}
}

func resetGlobalCache() {
	mu.Lock()
	widthCache = twcache.NewLRU[cacheKey, int](cacheCapacity)
	mu.Unlock()
}

func TestBug_ForceNarrow_MultiChar(t *testing.T) {
	// Setup the specific condition causing the bug:
	// EastAsianWidth is ON (simulating RUNEWIDTH_EASTASIAN=1)
	// ForceNarrowBorders is ON (simulating Modern Terminal detection)
	buggyOptions := Options{
		EastAsianWidth:     true,
		ForceNarrowBorders: true,
	}
	SetOptions(buggyOptions)

	// Define a border string commonly used by the renderer (length > 1)
	// The current bug fails because it only checks len(r) == 1
	input := "─────" // 5 chars
	want := 5        // Should be 5 width (1 per char)

	// 3. Measure
	got := Width(input)

	// 4. Assert
	if got != want {
		t.Fatalf("Regression found: ForceNarrowBorders failed on multi-char string.\nInput: %q\nGot Width: %d (Likely Double Width)\nWant Width: %d", input, got, want)
	}
}

// The printable ASCII shortcut in calculateWidth must agree with the grapheme
// walk in every mode, and must not catch tabs or control characters.
func TestCalculateWidthASCIIFastPath(t *testing.T) {
	var all strings.Builder
	for b := byte(0x20); b <= 0x7e; b++ {
		all.WriteByte(b)
	}
	inputs := []string{"", "a", "hello world", all.String(), "a\tb", "a\x00b", "a\x7fb", "line\r\nnext", "café"}
	for _, ea := range []bool{false, true} {
		for _, narrow := range []bool{false, true} {
			opts := Options{EastAsianWidth: ea, ForceNarrowBorders: narrow}
			for _, input := range inputs {
				want := 0
				graphemes := displaywidth.Options{EastAsianWidth: ea}.StringGraphemes(input)
				for graphemes.Next() {
					if graphemes.Value() == "\t" {
						want += TabWidth()
					} else {
						want += graphemes.Width()
					}
				}
				if got := calculateWidth(input, opts); got != want {
					t.Errorf("calculateWidth(%q, %+v) = %d, want %d", input, opts, got, want)
				}
			}
		}
	}
}

func TestConcurrentSetEastAsian(t *testing.T) {
	var wg sync.WaitGroup
	numGoroutines := 10
	iterations := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(enable bool) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				SetEastAsian(enable)
			}
		}(i%2 == 0)
	}

	wg.Wait()
}

func TestCoverageWidth(t *testing.T) {
	t.Run("Direct Width Functions", func(t *testing.T) {
		w := WidthNoCache("abc")
		if w != 3 {
			t.Errorf("WidthNoCache('abc') = %d, want 3", w)
		}

		opts := Options{EastAsianWidth: true}
		w2 := WidthWithOptions("abc", opts)
		if w2 != 3 {
			t.Errorf("WidthWithOptions result wrong")
		}
	})

	t.Run("SetCondition", func(t *testing.T) {
		original := IsEastAsian()
		defer SetEastAsian(original)

		cond := &runewidth.Condition{EastAsianWidth: !original}
		SetCondition(cond)

		if IsEastAsian() == original {
			t.Error("SetCondition failed to update global state")
		}

		// Nil condition should not panic
		SetCondition(nil)
		if got := Display(nil, "hello"); got != 5 {
			t.Errorf("Display(nil, \"hello\") = %d, want 5", got)
		}
	})

	t.Run("Truncate ANSI Reset", func(t *testing.T) {
		input := "\x1b[31mHello World"
		got := Truncate(input, 5)

		if !strings.HasPrefix(got, "\x1b[31m") {
			t.Error("Lost initial color code")
		}
		if !strings.HasSuffix(got, "\x1b[0m") {
			t.Errorf("Expected ANSI reset at end, got: %q", got)
		}

		got = Truncate("\x1b[31mHi", 2)
		if !strings.HasSuffix(got, "\x1b[0m") {
			t.Error("Should append reset even on exact fit if color was active")
		}
	})

	t.Run("Truncate Suffix Logic", func(t *testing.T) {
		got := Truncate("Hello", 2, "...")
		if got != "" {
			t.Errorf("Expected empty string when suffix doesn't fit, got %q", got)
		}

		got = Truncate("Hello", 3, "...")
		if got != "..." {
			t.Errorf("Expected only suffix, got %q", got)
		}
	})

	t.Run("Global Cache Management", func(t *testing.T) {
		mu.Lock()
		origCache := widthCache
		mu.Unlock()
		defer func() {
			mu.Lock()
			widthCache = origCache
			mu.Unlock()
		}()

		SetCacheCapacity(0)
		size, cap, _ := GetCacheStats()
		if size != 0 || cap != 0 {
			t.Error("Cache should be disabled (stats 0,0)")
		}

		if w := Width("abc"); w != 3 {
			t.Errorf("Width('abc') = %d, want 3", w)
		}

		SetCacheCapacity(10)
		Width("日本")
		size, cap, _ = GetCacheStats()
		if size != 1 || cap != 10 {
			t.Errorf("Stats mismatch: size=%d, cap=%d", size, cap)
		}
	})

}

func TestDisplay(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		eastAsian     bool
		expectedWidth int
	}{
		{
			name:          "ASCII",
			input:         "hello",
			eastAsian:     false,
			expectedWidth: 5,
		},
		{
			name:          "Unicode with ANSI",
			input:         "\033[31m☆あ\033[0m",
			eastAsian:     false,
			expectedWidth: 3,
		},
		{
			name:          "Unicode with EastAsian",
			input:         "\033[31m☆あ\033[0m",
			eastAsian:     true,
			expectedWidth: 4,
		},
		{
			name:          "Empty string",
			input:         "",
			eastAsian:     false,
			expectedWidth: 0,
		},
		{
			name:          "Only ANSI",
			input:         "\033[31m\033[0m",
			eastAsian:     false,
			expectedWidth: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cond := &runewidth.Condition{
				EastAsianWidth: tt.eastAsian,
			}
			got := Display(cond, tt.input)
			if got != tt.expectedWidth {
				t.Errorf("Display(%q, options) = %d, want %d (EastAsian=%v)", tt.input, got, tt.expectedWidth, tt.eastAsian)
			}
		})
	}
}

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

func TestFilter(t *testing.T) {
	ansi := Filter()
	tests := []struct {
		input    string
		expected bool
	}{
		{"\033[31m", true},
		{"\033]8;;http://example.com\007", true},
		{"hello", false},
		{"\033[m", true},
		{"\033[1;34;40m", true},
		// ESC followed by a final byte is a two-byte escape sequence, so the
		// "ESC i" in this string is one and Filter matches it.
		{"\033invalid", true},
		// A bare ESC is not a sequence.
		{"\033", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := ansi.MatchString(tt.input); got != tt.expected {
				t.Errorf("Filter().MatchString(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestInitRespectsEnvironment(t *testing.T) {
	testCases := []struct {
		name       string
		envVar     string
		wantOutput string
	}{
		{"RUNEWIDTH_EASTASIAN=1", "1", "true"},
		{"RUNEWIDTH_EASTASIAN=0", "0", "false"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")

			cmd.Env = append(os.Environ(), "GO_TEST_SUBPROCESS=1", "RUNEWIDTH_EASTASIAN="+tc.envVar)

			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("command failed: %v\nOutput: %s", err, output)
			}

			got := strings.TrimSpace(string(output))
			if got != tc.wantOutput {
				t.Errorf("with RUNEWIDTH_EASTASIAN=%s, IsEastAsian() was %s, want %s", tc.envVar, got, tc.wantOutput)
			}
		})
	}
}

func TestMain(m *testing.M) {
	if os.Getenv("GO_TEST_SUBPROCESS") == "1" {
		helperProcess()
		return
	}
	os.Exit(m.Run())
}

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

func TestSetEastAsian(t *testing.T) {
	original := IsEastAsian()
	t.Cleanup(func() {
		SetEastAsian(original)
	})

	SetEastAsian(true)
	if !IsEastAsian() {
		t.Errorf("SetEastAsian(true): IsEastAsian() = false, want true")
	}
	SetEastAsian(false)
	if IsEastAsian() {
		t.Errorf("SetEastAsian(false): IsEastAsian() = true, want false")
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		maxWidth  int
		suffix    []string
		eastAsian bool
		expected  string
	}{
		{
			name:      "ASCII within width",
			input:     "hello",
			maxWidth:  5,
			suffix:    nil,
			eastAsian: false,
			expected:  "hello",
		},
		{
			name:      "ASCII with suffix",
			input:     "hello",
			maxWidth:  8,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "hello...",
		},
		{
			name:      "ASCII truncate",
			input:     "hello",
			maxWidth:  3,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "...",
		},
		{
			name:      "Unicode with ANSI, no truncate",
			input:     "\033[31m☆あ\033[0m",
			maxWidth:  3,
			suffix:    nil,
			eastAsian: false,
			expected:  "\033[31m☆あ\033[0m",
		},
		{
			name:      "Unicode with ANSI, truncate",
			input:     "\033[31m☆あ\033[0m",
			maxWidth:  2,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "",
		},
		{
			name:      "Unicode with EastAsian",
			input:     "\033[31m☆あ\033[0m",
			maxWidth:  3,
			suffix:    []string{"..."},
			eastAsian: true,
			expected:  "...",
		},
		{
			name:      "Zero maxWidth",
			input:     "hello",
			maxWidth:  0,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "",
		},
		{
			name:      "Negative maxWidth",
			input:     "hello",
			maxWidth:  -1,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "",
		},
		{
			name:      "Empty string with suffix",
			input:     "",
			maxWidth:  3,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "...",
		},
		{
			name:      "Only ANSI",
			input:     "\033[31m\033[0m",
			maxWidth:  3,
			suffix:    []string{"..."},
			eastAsian: false,
			expected:  "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetEastAsian(tt.eastAsian)
			got := Truncate(tt.input, tt.maxWidth, tt.suffix...)
			if got != tt.expected {
				t.Errorf("Truncate(%q, %d, %v) (EA=%v) = %q, want %q", tt.input, tt.maxWidth, tt.suffix, tt.eastAsian, got, tt.expected)
			}
		})
	}
}

func TestWidth(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		eastAsian     bool
		expectedWidth int
	}{
		{
			name:          "ASCII",
			input:         "hello",
			eastAsian:     false,
			expectedWidth: 5,
		},
		{
			name:          "Unicode with ANSI",
			input:         "\033[31m☆あ\033[0m",
			eastAsian:     false,
			expectedWidth: 3,
		},
		{
			name:          "Unicode with EastAsian",
			input:         "\033[31m☆あ\033[0m",
			eastAsian:     true,
			expectedWidth: 4,
		},
		{
			name:          "Empty string",
			input:         "",
			eastAsian:     false,
			expectedWidth: 0,
		},
		{
			name:          "Only ANSI",
			input:         "\033[31m\033[0m",
			eastAsian:     false,
			expectedWidth: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetEastAsian(tt.eastAsian)
			got := Width(tt.input)
			if got != tt.expectedWidth {
				t.Errorf("Width(%q) = %d, want %d (EastAsian=%v)", tt.input, got, tt.expectedWidth, tt.eastAsian)
			}
		})
	}
}

func TestWidthControlCharMatchesNoCache(t *testing.T) {
	for _, s := range []string{"\x00", "\x07", "\x1f", "\x7f"} {
		if got, want := Width(s), WidthNoCache(s); got != want {
			t.Errorf("Width(%q) = %d, WidthNoCache(%q) = %d; fast path must match", s, got, s, want)
		}
	}
}

func TestWidthDuringCacheResize(t *testing.T) {
	originalCache := widthCache
	t.Cleanup(func() {
		mu.Lock()
		widthCache = originalCache
		mu.Unlock()
	})

	const input = "a界"
	const iterations = 256
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < iterations; i++ {
			SetCacheCapacity(i % 4)
		}
	}()
	defer wg.Wait()

	close(start)
	for i := 0; i < iterations; i++ {
		if got := Width(input); got != 3 {
			t.Fatalf("Width(%q) during cache resize = %d, want 3", input, got)
		}
	}
}

// TestWidthMeasuresGraphemeClusters pins Width to the measurement its own
// displaywidth dependency makes for the whole string. Adding up the widths of
// the individual runes gives a different answer for anything a terminal draws
// as one glyph: a ZWJ sequence is charged once per person in it, and a text
// symbol followed by VS16 is charged as if it were still narrow. Columns sized
// from those numbers do not line up with the borders drawn around them.
func TestWidthMeasuresGraphemeClusters(t *testing.T) {
	SetEastAsian(false)
	for _, input := range []string{
		"hello",
		"日本語",
		"프로젝트",
		"💡",
		"👨‍👩‍👧‍👦", // ZWJ sequence: four people, one glyph
		"🇯🇵",      // regional indicator pair: two runes, one flag
		"👍🏽",      // emoji with a skin tone modifier
		"🏳️‍🌈",    // ZWJ sequence with a variation selector
		"❤️",      // text symbol promoted to emoji presentation by VS16
		"⚠️",
		"🏙️",
		"👨‍👩‍👧‍👦 family",
		"\033[31m❤️\033[0m",
	} {
		t.Run(input, func(t *testing.T) {
			want := displaywidth.Options{}.String(strip(input))
			if got := Width(input); got != want {
				t.Errorf("Width(%q) = %d, want %d", input, got, want)
			}
			if got := WidthNoCache(input); got != want {
				t.Errorf("WidthNoCache(%q) = %d, want %d", input, got, want)
			}
		})
	}
}

func TestWidthWithEnvironment(t *testing.T) {
	original := os.Getenv("RUNEWIDTH_EASTASIAN")
	defer func() {
		if original == "" {
			os.Unsetenv("RUNEWIDTH_EASTASIAN")
		} else {
			os.Setenv("RUNEWIDTH_EASTASIAN", original)
		}
	}()

	os.Setenv("RUNEWIDTH_EASTASIAN", "0")
	SetEastAsian(false)
	if got := Width("☆あ"); got != 3 {
		t.Errorf("Width(☆あ) with RUNEWIDTH_EASTASIAN=0 = %d, want 3", got)
	}

	os.Setenv("RUNEWIDTH_EASTASIAN", "1")
	SetEastAsian(true)
	if got := Width("☆あ"); got != 4 {
		t.Errorf("Width(☆あ) with RUNEWIDTH_EASTASIAN=1 = %d, want 4", got)
	}
}
