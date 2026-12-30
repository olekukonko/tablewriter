package tw

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
)

// ansiPlaceholderStart and ansiPlaceholderEnd bracket placeholders that stand
// in for ANSI escape sequences during header auto-formatting. Private-use
// runes have no case mapping and are not split by SplitCamelCase or Title.
const (
	ansiPlaceholderEnd   = '\uE001'
	ansiPlaceholderStart = '\uE000'
)

// ansiSequenceFilter matches ANSI escape sequences. Compiled once because
// twwidth.Filter compiles a new regexp per call.
var ansiSequenceFilter = twwidth.Filter()

// FormatHeaderCell camel-cases and title-cases the visible text of a header
// cell, leaving ANSI escape sequences byte-for-byte unchanged.
func FormatHeaderCell(cellContent string) string {
	if !strings.Contains(cellContent, "\x1b") {
		return Title(joinCaseWords(SplitCamelCase(cellContent)))
	}
	sequences := ansiSequenceFilter.FindAllString(cellContent, -1)
	if len(sequences) == 0 {
		return Title(joinCaseWords(SplitCamelCase(cellContent)))
	}
	// Fall back to per-run formatting when the text already contains the
	// placeholder runes.
	if strings.ContainsAny(cellContent, string([]rune{ansiPlaceholderStart, ansiPlaceholderEnd})) {
		return formatHeaderCellPerRun(cellContent, sequences)
	}
	placeholder := func(i int) string {
		return string(ansiPlaceholderStart) + strconv.Itoa(i) + string(ansiPlaceholderEnd)
	}
	index := 0
	masked := ansiSequenceFilter.ReplaceAllStringFunc(cellContent, func(string) string {
		ph := placeholder(index)
		index++
		return ph
	})
	formatted := Title(joinCaseWords(SplitCamelCase(masked)))
	for i, seq := range sequences {
		formatted = strings.Replace(formatted, placeholder(i), seq, 1)
	}
	return formatted
}

// formatHeaderCellPerRun formats each visible run between ANSI escape
// sequences separately, leaving the sequences untouched.
func formatHeaderCellPerRun(cellContent string, sequences []string) string {
	var sb strings.Builder
	prev := 0
	locs := ansiSequenceFilter.FindAllStringIndex(cellContent, -1)
	for _, loc := range locs {
		if loc[0] > prev {
			sb.WriteString(formatHeaderRun(cellContent[prev:loc[0]]))
		}
		sb.WriteString(cellContent[loc[0]:loc[1]])
		prev = loc[1]
	}
	if prev < len(cellContent) {
		sb.WriteString(formatHeaderRun(cellContent[prev:]))
	}
	return sb.String()
}

// formatHeaderRun formats one visible run and keeps the whitespace that
// separates it from the escape sequence beside it. Formatting a run on its own
// trims its edges, which silently joined a styled cell to the word after it:
// "\x1b[0m tailText" came back as "\x1b[0mTAIL TEXT", so a header read
// "TAIL" with no space in front of it (review on #406).
func formatHeaderRun(run string) string {
	core := strings.TrimSpace(run)
	if core == "" {
		return run
	}
	at := strings.Index(run, core)
	return run[:at] + Title(joinCaseWords(SplitCamelCase(core))) + run[at+len(core):]
}

// isWordRune reports whether r is a letter or a digit.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// joinCaseWords joins the words produced by SplitCamelCase with a space,
// except next to punctuation or symbols, which stay attached to the text around
// them so a header such as "Size (MB)" or "e-mail" keeps its shape.
func joinCaseWords(words []string) string {
	var sb strings.Builder
	var prev rune
	for i, word := range words {
		first, _ := utf8.DecodeRuneInString(word)
		if i > 0 && isWordRune(prev) && isWordRune(first) {
			sb.WriteString(Space)
		}
		sb.WriteString(word)
		prev, _ = utf8.DecodeLastRuneInString(strings.TrimRightFunc(word, unicode.IsMark))
	}
	return sb.String()
}
