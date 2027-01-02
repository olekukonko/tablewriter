package twwarp

import (
	"strings"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

const ansiReset = "\x1b[0m"

var ansiSequenceFilter = twwidth.Filter()

// BalanceWrappedLinks closes an open OSC 8 link at the end of a wrapped line
// and reopens it on the next line.
func BalanceWrappedLinks(lines []string) {
	var open, end string
	for i, line := range lines {
		if open != "" {
			lines[i] = open + line
		}
		if i == len(lines)-1 {
			break
		}
		for _, seq := range ansiSequenceFilter.FindAllString(line, -1) {
			payload, ok := strings.CutPrefix(seq, "\x1b]8;")
			if !ok {
				continue
			}
			_, uri, ok := strings.Cut(payload, ";")
			if !ok {
				continue
			}
			term := "\x1b\\"
			if strings.HasSuffix(uri, "\x07") {
				term = "\x07"
			}
			if uri == term { // An empty URI ends the link.
				open = ""
			} else {
				open, end = seq, "\x1b]8;;"+term
			}
		}
		if open != "" {
			lines[i] += end
		}
	}
}

// BalanceWrappedSGR closes SGR sequences still active at the end of a wrapped
// line and reopens them on the next line. The last line is left as written.
func BalanceWrappedSGR(lines []string) {
	var active []string
	for i, line := range lines {
		if len(active) > 0 {
			lines[i] = strings.Join(active, "") + line
		}
		// Fold only the line as written so prepended sequences are not counted twice.
		active = trackSGR(active, line)
		if len(active) > 0 && i < len(lines)-1 {
			lines[i] += ansiReset
		}
	}
}

// SplitLongWords breaks words wider than limit into space-separated pieces.
// SGR sequences are closed at each break and reopened on the next piece so
// colour does not bleed into padding or borders.
func SplitLongWords(s string, limit int) string {
	var b strings.Builder
	word := 0
	flush := func(end int) {
		w := s[word:end]
		var active []string // SGR sequences in effect at the current break
		for twwidth.Width(w) > limit {
			runes := []rune(w)
			n := max(twwidth.BreakPoint(w, limit), 1)
			if n >= len(runes) {
				break
			}
			chunk := string(runes[:n])
			active = trackSGR(active, chunk)
			b.WriteString(chunk)
			if len(active) > 0 {
				b.WriteString(ansiReset)
			}
			b.WriteString(tw.Space)
			for _, seq := range active {
				b.WriteString(seq)
			}
			w = string(runes[n:])
		}
		b.WriteString(w)
	}
	for i, r := range s {
		if isBreakSpace(r) {
			flush(i)
			b.WriteRune(r)
			word = i + utf8.RuneLen(r)
		}
	}
	flush(len(s))
	return b.String()
}

// SplitLongWordsWithSpaces is SplitLongWords for text that is wrapped with
// WrapStringWithSpaces: the leading spaces are repeated on every line, so the
// words only get what is left of limit. Leading spaces that take half of the
// limit or more are shortened to leave room for the text.
func SplitLongWordsWithSpaces(s string, limit int) string {
	text := strings.TrimLeftFunc(s, isBreakSpace)
	leading := s[:len(s)-len(text)]
	wordLimit := max(limit-twwidth.Width(leading), limit/2+1)
	return twwidth.Truncate(leading, limit-wordLimit) + SplitLongWords(text, wordLimit)
}

// trackSGR updates the active SGR sequence list for chunk. A reset clears it;
// other SGR sequences are appended. Non-SGR sequences are ignored.
func trackSGR(active []string, chunk string) []string {
	for _, loc := range ansiSequenceFilter.FindAllStringIndex(chunk, -1) {
		seq := chunk[loc[0]:loc[1]]
		if !strings.HasPrefix(seq, "\x1b[") || !strings.HasSuffix(seq, "m") {
			continue
		}
		if seq == ansiReset || seq == "\x1b[m" {
			active = nil
		} else {
			active = append(active, seq)
		}
	}
	return active
}
