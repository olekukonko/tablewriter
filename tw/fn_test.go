package tw

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
)

// Add used to return only its arguments and drop the alignments already held.
func TestAlignmentAddKeepsExisting(t *testing.T) {
	base := Alignment{AlignLeft, AlignCenter}
	got := base.Add(AlignRight, AlignNone)

	want := Alignment{AlignLeft, AlignCenter, AlignRight, AlignNone}
	if !slices.Equal(got, want) {
		t.Errorf("Add() = %v, want %v", got, want)
	}
	if !slices.Equal(base, Alignment{AlignLeft, AlignCenter}) {
		t.Errorf("Add() changed the receiver: %v", base)
	}

	// The result must not share memory with the receiver.
	got[0] = AlignRight
	if base[0] != AlignLeft {
		t.Errorf("Add() result aliases the receiver: %v", base)
	}

	if got := (Alignment(nil)).Add(AlignLeft); !slices.Equal(got, Alignment{AlignLeft}) {
		t.Errorf("nil.Add() = %v, want [left]", got)
	}
	if got := base.Add(); !slices.Equal(got, base) {
		t.Errorf("Add() with no arguments = %v, want %v", got, base)
	}
}

// Every defined style has a name of its own, and the last one is still the
// last entry of the list.
func TestBorderStyleStringDefined(t *testing.T) {
	for style, want := range map[BorderStyle]string{
		StyleNone:    "None",
		StyleLight:   "Light",
		StyleDefault: "Default",
		StyleCircuit: "Circuit",
		StyleHypno:   "Hypno",
	} {
		if got := style.String(); got != want {
			t.Errorf("BorderStyle(%d).String() = %q, want %q", int(style), got, want)
		}
	}
	seen := map[string]BorderStyle{}
	for style := range Styles {
		name := style.String()
		if other, dup := seen[name]; dup {
			t.Errorf("styles %d and %d share the name %q", int(style), int(other), name)
		}
		seen[name] = style
	}
}

// String indexed a fixed list of names with the value itself, so a value
// outside the defined styles panicked instead of being named.
func TestBorderStyleStringOutOfRange(t *testing.T) {
	for style, want := range map[BorderStyle]string{
		-1:             "BorderStyle(-1)",
		StyleHypno + 1: "BorderStyle(45)",
		1000:           "BorderStyle(1000)",
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("BorderStyle(%d).String() panicked: %v", int(style), r)
				}
			}()
			if got := style.String(); got != want {
				t.Errorf("BorderStyle(%d).String() = %q, want %q", int(style), got, want)
			}
		}()
	}
	if got, want := fmt.Sprint(BorderStyle(99)), "BorderStyle(99)"; got != want {
		t.Errorf("fmt.Sprint = %q, want %q", got, want)
	}
}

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

// IsNumeric used to accept everything strconv.ParseFloat does, which includes
// the words "NaN", "Inf" and "Infinity" and hexadecimal floats.
func TestIsNumericRejectsNonNumbers(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"NaN", false},
		{"nan", false},
		{"Inf", false},
		{"+inf", false},
		{"-Infinity", false},
		{"infinity", false},
		{"0x1p-2", false},
		{"0x1F", false},
		{"1_000", false},
		{"", false},
		{"   ", false},
		{"abc", false},
		{"1.2.3", false},
		{"-", false},
		{".", false},
		{"e5", false},

		{"0", true},
		{"42", true},
		{"-7", true},
		{"+7", true},
		{" 12 ", true},
		{"3.14", true},
		{"-0.5", true},
		{".5", true},
		{"5.", true},
		{"1e10", true},
		{"1.5E-3", true},
		{"007", true},
		{"123456789012345678901234567890", true},
		{"1e999", true},
	}
	for _, tc := range tests {
		if got := IsNumeric(tc.in); got != tc.want {
			t.Errorf("IsNumeric(%q) = %v, want %v", tc.in, got, tc.want)
		}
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

func TestSlicerPrependPreservesPrefix(t *testing.T) {
	values := []string{"prefix", "keep", "also keep"}
	got := Slicer[string]{"a", "b"}.Prepend(values[:1]...)

	if want := []string{"prefix", "a", "b"}; !slices.Equal(got, want) {
		t.Fatalf("Prepend() = %v, want %v", got, want)
	}
	if want := []string{"prefix", "keep", "also keep"}; !slices.Equal(values, want) {
		t.Errorf("Prepend changed the input to %v, want %v", values, want)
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
