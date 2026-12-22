package tw

import (
	"reflect"
	"testing"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
)

func TestBreakPoint(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		limit    int
		expected int
	}{
		{name: "joined emoji", input: "👨‍👩‍👧‍👦x", limit: 2, expected: 7},
		{name: "skin tone", input: "👍🏽x", limit: 2, expected: 2},
		{name: "flag", input: "🇮🇳x", limit: 2, expected: 2},
		{name: "combining character", input: "e\u0301x", limit: 1, expected: 2},
		{name: "ANSI inside grapheme", input: "👨\x1b[31m‍👩‍👧‍👦x", limit: 2, expected: 12},
		{name: "first grapheme exceeds limit", input: "👨‍👩‍👧‍👦x", limit: 1, expected: 7},
		{
			name:     "empty string",
			input:    "",
			limit:    5,
			expected: 0,
		},
		{
			name:     "the whole string fits",
			input:    "hello",
			limit:    5,
			expected: 5,
		},
		{
			name:     "the string is longer than the limit",
			input:    "hello world",
			limit:    5,
			expected: 5,
		},
		{
			name:     "a limit of zero fits nothing",
			input:    "hello",
			limit:    0,
			expected: 0,
		},
		{
			name:     "an escape sequence takes no width",
			input:    "\x1b[31mabc",
			limit:    2,
			expected: 7,
		},
		{
			name:     "an escape sequence between two words",
			input:    "ab\x1b[0mcd",
			limit:    3,
			expected: 7,
		},
		{
			name:     "an OSC sequence takes no width",
			input:    "\x1b]8;;http://example.com\x1b\\link",
			limit:    2,
			expected: 27,
		},
		{
			name:     "a wide rune after an escape sequence",
			input:    "\x1b[31m漢",
			limit:    1,
			expected: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if output := twwidth.BreakPoint(tt.input, tt.limit); output != tt.expected {
				t.Errorf("twwidth.BreakPoint(%q, %d) = %d, want %d", tt.input, tt.limit, output, tt.expected)
			}
		})
	}
}

func TestNormalizeNewLines(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "a\nb", expected: "a\nb"},
		{input: "a\r\nb\r\n", expected: "a\nb\n"},
		{input: "a\r\n\r\nb", expected: "a\n\nb"},
		{input: "a\rb", expected: "a\rb"},
		{input: "a\r\r\nb", expected: "a\r\nb"},
	}
	for _, tt := range tests {
		if output := NormalizeNewLines(tt.input); output != tt.expected {
			t.Errorf("NormalizeNewLines(%q) = %q, want %q", tt.input, output, tt.expected)
		}
	}
}

func TestParseSymbolStyleNames(t *testing.T) {
	tests := []struct {
		name       string
		wantColumn string
		wantOK     bool
	}{
		{"ascii", "|", true},
		{"light", "│", true},
		{"tech", "||", true},
		{"8-bit", "█", true},
		{"hypno", "꩜", true},
		{"none", "", true},
		{"unknown-style", "", false},
	}
	for _, tt := range tests {
		symbols, ok := ParseSymbols(tt.name)
		if ok != tt.wantOK {
			t.Errorf("ParseSymbols(%q) ok = %v, want %v", tt.name, ok, tt.wantOK)
			continue
		}
		if ok && symbols.Column() != tt.wantColumn {
			t.Errorf("ParseSymbols(%q).Column() = %q, want %q", tt.name, symbols.Column(), tt.wantColumn)
		}
	}
}

func TestParseVocabulary(t *testing.T) {
	if align, ok := ParseAlign("center"); !ok || align != AlignCenter {
		t.Errorf("ParseAlign(center) = %q, %v", align, ok)
	}
	if _, ok := ParseAlign("bogus"); ok {
		t.Error("ParseAlign(bogus) should not be ok")
	}
	if wrap, ok := ParseAutoWrap("none"); !ok || wrap != WrapNone {
		t.Errorf("ParseAutoWrap(none) = %d, %v", wrap, ok)
	}
	if mode := ParseMergeMode("hierarchical"); mode != MergeHierarchical {
		t.Errorf("ParseMergeMode(hierarchical) = %d", mode)
	}
	if mode := ParseMergeMode("unknown"); mode != MergeNone {
		t.Errorf("ParseMergeMode(unknown) = %d, want MergeNone", mode)
	}
}

func TestSplitCase(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "snake_Case",
			expected: []string{"snake", "Case"},
		},
		{
			input:    "PascalCase",
			expected: []string{"Pascal", "Case"},
		},
		{
			input:    "camelCase",
			expected: []string{"camel", "Case"},
		},
		{
			input:    "_snake_CasePascalCase_camelCase123",
			expected: []string{"snake", "Case", "Pascal", "Case", "camel", "Case", "123"},
		},
		{
			input:    "snake__case",
			expected: []string{"snake", "case"},
		},
		{
			input:    "__snake_case__",
			expected: []string{"snake", "case"},
		},
		{
			input:    "ㅤ",
			expected: []string{"ㅤ"},
		},
		{
			input:    " \r\n\t",
			expected: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if output := SplitCamelCase(tt.input); !reflect.DeepEqual(output, tt.expected) {
				t.Errorf("SplitCamelCase(%q) = %v, want %v", tt.input, output, tt.expected)
			}
		})
	}
}
