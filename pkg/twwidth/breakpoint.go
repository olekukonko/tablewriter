package twwidth

import (
	"strings"
	"unicode/utf8"

	"github.com/clipperhouse/uax29/v2/graphemes"
)

// BreakPoint finds a rune index at a grapheme boundary within the display-width limit.
// It returns all runes if the string fits, or 0 for an empty string or non-positive limit.
// The first grapheme is included even if it is wider than a positive limit, so callers can advance.
func BreakPoint(s string, limit int) int {
	if limit <= 0 {
		return 0
	}
	if s == "" {
		return 0
	}

	// Escape sequences take no width, but their runes are counted in the
	// returned index.
	sequences := escapeSequences(s)
	text := s
	if len(sequences) > 0 {
		text = ansi.ReplaceAllLiteralString(s, "")
	}

	currentWidth := 0
	runeCount := 0
	i, sequence := 0, 0
	skipSequences := func() {
		for sequence < len(sequences) && i == sequences[sequence][0] {
			runeCount += utf8.RuneCountInString(s[i:sequences[sequence][1]])
			i = sequences[sequence][1]
			sequence++
		}
	}
	g := graphemes.FromString(text)
	for g.Next() {
		skipSequences()
		cluster := g.Value()
		width := Width(cluster)
		if currentWidth+width > limit && currentWidth > 0 {
			return runeCount
		}
		for remaining := len(cluster); remaining > 0; {
			skipSequences()
			_, size := utf8.DecodeRuneInString(s[i:])
			i += size
			runeCount++
			remaining -= size
		}
		currentWidth += width
		if currentWidth > limit {
			return runeCount
		}
	}
	skipSequences()
	return runeCount
}

// escapeSequences returns the byte ranges of the ANSI escape sequences in s.
func escapeSequences(s string) [][]int {
	if !strings.ContainsRune(s, '\x1b') {
		return nil
	}
	return ansi.FindAllStringIndex(s, -1)
}
