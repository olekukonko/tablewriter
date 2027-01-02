package twwidth

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/clipperhouse/displaywidth"
	"github.com/mattn/go-runewidth"

	"github.com/olekukonko/tablewriter/pkg/twcache"
)

const (
	cacheCapacity = 8192
)

// globalOptions holds the global displaywidth configuration, including East Asian width settings.
var globalOptions Options

// mu protects access to globalOptions and widthCache.
var mu sync.Mutex

// ansi is a compiled regular expression for stripping ANSI escape codes from strings.
var ansi = Filter()

// Only SGR changes text styling. Other CSI commands can move the cursor or erase text.
var sgr = regexp.MustCompile("\x1b\\[[0-9;:]*m")

// Options allows for configuring width calculation on a per-call basis.
type Options struct {
	EastAsianWidth bool

	// Explicitly force box drawing chars to be narrow
	// regardless of EastAsianWidth setting.
	ForceNarrowBorders bool
}

func init() {
	isEastAsian := EastAsianDetect()

	cond := runewidth.NewCondition()
	cond.EastAsianWidth = isEastAsian

	globalOptions = Options{
		EastAsianWidth: isEastAsian,

		// Auto-enable ForceNarrowBorders for edge cases.
		// If EastAsianWidth is ON (e.g. forced via Env Var), but we detect
		// a modern environment, we might technically want to narrow borders
		// while keeping text wide.
		ForceNarrowBorders: isEastAsian && isModernEnvironment(),
	}

	widthCache = twcache.NewLRU[cacheKey, int](cacheCapacity)
}

// Filter compiles and returns a regular expression for matching ANSI escape sequences,
// including CSI (Control Sequence Introducer) and OSC (Operating System Command) sequences.
// The returned regex can be used to strip ANSI codes from strings.
func Filter() *regexp.Regexp {
	regESC := "\x1b" // ASCII escape character
	regBEL := "\x07" // ASCII bell character

	// ANSI string terminator: either ESC+\ or BEL
	regST := "(" + regexp.QuoteMeta(regESC+"\\") + "|" + regexp.QuoteMeta(regBEL) + ")"
	// Control Sequence Introducer (CSI): ESC[ followed by parameters and a final byte
	regCSI := regexp.QuoteMeta(regESC+"[") + "[\x30-\x3f]*[\x20-\x2f]*[\x40-\x7e]"
	// Operating System Command (OSC): ESC] followed by arbitrary content until a terminator
	regOSC := regexp.QuoteMeta(regESC+"]") + "(?s:.*?)" + regST

	// String-terminated families: DCS (ESC P), SOS (ESC X), PM (ESC ^) and
	// APC (ESC _). Only ST closes them, so the body is every byte except the
	// ESC that starts the terminator: BEL is an ordinary byte in these strings,
	// and an embedded ESC is body unless a backslash follows it. Excluding
	// every ESC - and excluding BEL with it - made the regex give up on a
	// string the scanner read as one sequence, and the two paths disagreed
	// about the same cell.
	regStringTerminated := regexp.QuoteMeta(regESC) + "[PX^_]" +
		"(?:[^\x1b]|" + regexp.QuoteMeta(regESC) + "[^\\x5c])*" + regexp.QuoteMeta(regESC+"\\")

	// Short escape sequences: ESC, optional intermediates (0x20-0x2f) and one
	// final byte (0x30-0x7e) - ESC ( B, ESC # 8, ESC 7 and the like. The two
	// shapes are different rules, so they are two alternatives:
	//
	//   - With at least one intermediate, every byte from 0x30 to 0x7e is a
	//     final. "ESC SP P" is a complete three-byte sequence, not a DCS: the
	//     introducers only introduce their family when the byte after ESC is
	//     the introducer itself, with no intermediate in between. Excluding
	//     P, X, ^ and _ here unconditionally made Filter read "ESC SP P" as
	//     text while the scanner read it as one sequence.
	//   - With no intermediate, the introducers of the longer families are
	//     excluded so that an opener is never eaten as if it were a complete
	//     two-byte sequence. The backslash is part of the finals (ESC \ is ST
	//     on its own) and has to go through QuoteMeta: written as \x5c in a
	//     string it escapes the next byte of the class instead, which is how
	//     ESC \ came to be counted as text here while the scanner read it as
	//     a sequence.
	regShort := regexp.QuoteMeta(regESC) + "(?:[\x20-\x2f]+[\x30-\x7e]|[\x30-\x4f\x51-\x57\x59-\x5a" +
		regexp.QuoteMeta("\\") + "\x60-\x7e])"

	// Combine the patterns into a single regex
	return regexp.MustCompile("(" + regCSI + "|" + regOSC + "|" + regStringTerminated + "|" + regShort + ")")
}

// GetCacheStats returns current cache statistics
func GetCacheStats() (size, capacity int, hitRate float64) {
	mu.Lock()
	defer mu.Unlock()

	if widthCache == nil {
		return 0, 0, 0
	}
	return widthCache.Len(), widthCache.Cap(), widthCache.HitRate()
}

// IsEastAsian returns the current East Asian width setting.
// This function is thread-safe.
//
// Example:
//
//	if twdw.IsEastAsian() {
//		// Handle East Asian width characters
//	}
func IsEastAsian() bool {
	mu.Lock()
	defer mu.Unlock()
	return globalOptions.EastAsianWidth
}

// SetEastAsian enables or disables East Asian width handling globally.
// This function is thread-safe.
//
// Example:
//
//	twdw.SetEastAsian(true) // Enable East Asian width handling
func SetEastAsian(enable bool) {
	mu.Lock()
	defer mu.Unlock()
	if globalOptions.EastAsianWidth != enable {
		globalOptions.EastAsianWidth = enable
		widthCache.Purge()
	}
}

// SetForceNarrow to preserve the new flag, or create a new setter
func SetForceNarrow(enable bool) {
	mu.Lock()
	defer mu.Unlock()
	globalOptions.ForceNarrowBorders = enable
	widthCache.Purge() // Clear cache because widths might change
}

// SetOptions sets the global options for width calculation.
// This function is thread-safe.
func SetOptions(opts Options) {
	mu.Lock()
	defer mu.Unlock()
	if globalOptions.EastAsianWidth != opts.EastAsianWidth || globalOptions.ForceNarrowBorders != opts.ForceNarrowBorders {
		globalOptions = opts
		widthCache.Purge()
	}
}

// Truncate shortens a string to fit within a specified visual width, optionally
// appending a suffix (e.g., "..."). It preserves ANSI escape sequences and adds
// a reset sequence (\x1b[0m) if needed to prevent formatting bleed. The function
// respects the global East Asian width setting and is thread-safe.
//
// If maxWidth is negative, an empty string is returned. If maxWidth is zero and
// a suffix is provided, the suffix is returned. If the string's visual width is
// less than or equal to maxWidth, the string (and suffix, if provided and fits)
// is returned unchanged.
//
// Example:
//
//	s := twdw.Truncate("Hello\x1b[31mWorld", 5, "...") // Returns "Hello..."
//	s = twdw.Truncate("Hello", 10) // Returns "Hello"
func Truncate(s string, maxWidth int, suffix ...string) string {
	if maxWidth < 0 {
		return ""
	}

	// An introducer with no terminator is not a sequence and must never be
	// emitted, so it is dropped before the cell is measured or copied.
	s = stripDanglingOpeners(s)

	suffixStr := stripDanglingOpeners(strings.Join(suffix, ""))
	if sgr.MatchString(suffixStr) && !strings.HasSuffix(suffixStr, "\x1b[0m") && !strings.HasSuffix(suffixStr, "\x1b[m") {
		suffixStr += "\x1b[0m"
	}
	sDisplayWidth := Width(s)              // Uses global cached Width
	suffixDisplayWidth := Width(suffixStr) // Uses global cached Width

	// Case 1: Original string is visually empty.
	if sDisplayWidth == 0 {
		// If suffix is provided and fits within maxWidth (or if maxWidth is generous)
		if len(suffixStr) > 0 && suffixDisplayWidth <= maxWidth {
			return suffixStr
		}
		// If s has ANSI codes (len(s)>0) but maxWidth is 0, can't display them.
		if maxWidth == 0 && len(s) > 0 {
			return ""
		}
		return s // Returns "" or original ANSI codes
	}

	// Case 2: maxWidth is 0, but string has content. Cannot display anything.
	if maxWidth == 0 {
		return ""
	}

	// Case 3: String fits completely or fits with suffix.
	// Here, maxWidth is the total budget for the line.
	if sDisplayWidth <= maxWidth {
		// If the string contains ANSI, we must ensure it ends with a reset
		// to prevent bleeding, even if we don't truncate.
		safeS := s
		if strings.Contains(s, "\x1b") && !strings.HasSuffix(s, "\x1b[0m") {
			safeS += "\x1b[0m"
		}

		if len(suffixStr) == 0 { // No suffix.
			return safeS
		}
		// Suffix is provided. Check if s + suffix fits.
		if sDisplayWidth+suffixDisplayWidth <= maxWidth {
			return safeS + suffixStr
		}
		// s fits, but s + suffix is too long. Return s (with reset if needed).
		return safeS
	}

	// Case 4: String needs truncation (sDisplayWidth > maxWidth).
	// maxWidth is the total budget for the final string (content + suffix).
	mu.Lock()
	currentOpts := globalOptions
	mu.Unlock()

	// Special case for EastAsianDetect true: if only suffix fits, return suffix.
	// This was derived from previous test behavior.
	if len(suffixStr) > 0 && currentOpts.EastAsianWidth {
		provisionalContentWidth := maxWidth - suffixDisplayWidth
		if provisionalContentWidth == 0 { // Exactly enough space for suffix only
			return suffixStr
		}
	}

	// Calculate the budget for the content part, reserving space for the suffix.
	targetContentForIteration := maxWidth
	if len(suffixStr) > 0 {
		targetContentForIteration -= suffixDisplayWidth
	}

	// If content budget is negative, means not even suffix fits (or no suffix and no space).
	// However, if only suffix fits, it should be handled.
	if targetContentForIteration < 0 {
		// Can we still fit just the suffix?
		if len(suffixStr) > 0 && suffixDisplayWidth <= maxWidth {
			if strings.Contains(s, "\x1b[") {
				return "\x1b[0m" + suffixStr
			}
			return suffixStr
		}
		return "" // Cannot fit anything.
	}

	var contentBuf bytes.Buffer
	var currentContentDisplayWidth int
	var ansiSeqBuf bytes.Buffer
	inAnsiSequence := false
	ansiWrittenToContent := false
	// hyperlinkClose holds the sequence that ends an OSC 8 hyperlink opened
	// in the kept content, so it can be closed if the cut drops its end.
	hyperlinkClose := ""

	dwOpts := displaywidth.Options{EastAsianWidth: currentOpts.EastAsianWidth}
	graphemes := dwOpts.StringGraphemes(s)
	// emitText appends text under the content budget and reports whether all of
	// it fitted. Bytes that looked like an opener but turned out to be text go
	// through here, so nothing is dropped and nothing overruns the budget.
	emitText := func(text string) bool {
		dw := displaywidth.Options{EastAsianWidth: currentOpts.EastAsianWidth}
		rest := dw.StringGraphemes(text)
		for rest.Next() {
			cluster := rest.Value()
			w := calculateWidth(cluster, currentOpts)
			if currentContentDisplayWidth+w > targetContentForIteration {
				return false
			}
			contentBuf.WriteString(cluster)
			currentContentDisplayWidth += w
		}
		return true
	}

	for graphemes.Next() {
		cluster := graphemes.Value()
		r, _ := utf8.DecodeRuneInString(cluster)
		if r == '\x1b' && !inAnsiSequence {
			inAnsiSequence = true
			ansiSeqBuf.Reset()
			ansiSeqBuf.WriteString(cluster)
		} else if inAnsiSequence {
			ansiSeqBuf.WriteString(cluster)
			seqBytes := ansiSeqBuf.Bytes()
			seqLen := len(seqBytes)
			terminated := false
			if seqLen >= 2 {
				introducer := seqBytes[1]
				switch introducer {
				case '[':
					if seqLen >= 3 && r >= 0x40 && r <= 0x7E {
						terminated = true
					}
				case ']':
					if r == '\x07' {
						terminated = true
					} else if seqLen > 1 && seqBytes[seqLen-2] == '\x1b' && r == '\\' { // Check for ST: \x1b\
						terminated = true
					}
				case 'P', 'X', '^', '_':
					// DCS, SOS, PM and APC are closed by ST only.
					if seqLen > 2 && seqBytes[seqLen-2] == '\x1b' && r == '\\' {
						terminated = true
					}
				default:
					// A short escape sequence: ESC, optional intermediates and one
					// final byte. Until a final byte arrives the sequence is open.
					if r >= 0x30 && r <= 0x7E {
						terminated = true
					}
				}
			}
			if terminated {
				inAnsiSequence = false
				if seq := ansiSeqBuf.String(); strings.HasPrefix(seq, "\x1b]8;") {
					hyperlinkClose = ""
					// OSC 8 is "8;params;URI"; an empty URI closes the link.
					body, term := oscBody(seq)
					if parts := strings.SplitN(body, ";", 3); len(parts) == 3 && parts[2] != "" {
						hyperlinkClose = "\x1b]8;;" + term
					}
				}
				contentBuf.Write(ansiSeqBuf.Bytes())
				ansiWrittenToContent = true
				ansiSeqBuf.Reset()
			}
		} else { // Normal character
			runeDisplayWidth := calculateWidth(cluster, currentOpts)
			if targetContentForIteration == 0 { // No budget for content at all
				break
			}
			if currentContentDisplayWidth+runeDisplayWidth > targetContentForIteration {
				break
			}
			contentBuf.WriteString(cluster)
			currentContentDisplayWidth += runeDisplayWidth
		}
	}

	if inAnsiSequence && ansiSeqBuf.Len() > 0 {
		// The input ended inside an opener that never received its terminator.
		// The introducer is not a control sequence, but a terminal that sees it
		// still consumes what follows, so the introducer is dropped and only the
		// bytes after it are kept as text. A dangling CSI or OSC prefix keeps the
		// behaviour it always had.
		seq := ansiSeqBuf.Bytes()
		if len(seq) >= 2 && (seq[1] == 'P' || seq[1] == 'X' || seq[1] == '^' || seq[1] == '_') {
			emitText(string(seq[2:]))
			ansiSeqBuf.Reset()
			inAnsiSequence = false
		} else if len(seq) >= 1 && (len(seq) == 1 || (seq[1] >= 0x20 && seq[1] <= 0x2F)) {
			// A bare escape byte, or one followed only by intermediates: there is no
			// text to keep, and emitting it would leave a live introducer behind.
			ansiSeqBuf.Reset()
			inAnsiSequence = false
		}
	}

	result := contentBuf.String()
	if hyperlinkClose != "" {
		result += hyperlinkClose
	}

	// Determine if we need to append a reset sequence to prevent color bleeding.
	// This is needed if we wrote any ANSI codes or if the input had active codes
	// that we might have cut off or left open.
	needsReset := false
	if (ansiWrittenToContent || (inAnsiSequence && strings.Contains(s, "\x1b["))) && (currentContentDisplayWidth > 0 || ansiWrittenToContent) {
		if !strings.HasSuffix(result, "\x1b[0m") {
			needsReset = true
		}
	} else if currentContentDisplayWidth > 0 && strings.Contains(result, "\x1b[") && !strings.HasSuffix(result, "\x1b[0m") && strings.Contains(s, "\x1b[") {
		needsReset = true
	}

	if needsReset {
		result += "\x1b[0m"
	}

	// Suffix is added if provided.
	if len(suffixStr) > 0 {
		result += suffixStr
	}
	return result
}

// Width calculates the visual width of a string using the global cache for performance.
// It excludes ANSI escape sequences and accounts for the global East Asian width setting.
// This function is thread-safe.
//
// Example:
//
//	width := twdw.Width("Hello\x1b[31mWorld") // Returns 10
func Width(str string) int {
	// Fast path ASCII (Optimization)
	if len(str) == 1 && str[0] < 0x80 {
		// Treat tab as special case even in fast path
		if IsTab(rune(str[0])) {
			return TabWidth()
		}
		// Only printable ASCII has a guaranteed width of 1; control
		// characters (width 0) fall through to the accurate path below.
		if str[0] >= 0x20 && str[0] != 0x7f {
			return 1
		}
	}

	// Printable ASCII is one column per byte in every mode (see
	// calculateWidth), so a short string needs neither the lock nor the
	// cache. Past about 64 bytes the byte scan costs more than a cache hit.
	if len(str) <= 64 && isPrintableASCII(str) {
		return len(str)
	}

	mu.Lock()
	currentOpts := globalOptions
	cache := widthCache
	mu.Unlock()

	key := cacheKey{
		eastAsian: currentOpts.EastAsianWidth,
		str:       str,
	}

	// Check Cache (Optimization)
	if w, found := cache.Get(key); found {
		return w
	}

	//stripped := ansi.ReplaceAllLiteralString(str, "")
	calculatedWidth := calculateWidth(strip(str), currentOpts)

	// Store in Cache
	cache.Add(key, calculatedWidth)
	return calculatedWidth
}

// WidthNoCache calculates the visual width of a string without using the global cache.
//
// Example:
//
//	width := twdw.WidthNoCache("Hello\x1b[31mWorld") // Returns 10
func WidthNoCache(str string) int {
	// This function's behavior is equivalent to a one-shot calculation
	// using the current global options. The WidthWithOptions function
	// does not interact with the cache, thus fulfilling the requirement.
	mu.Lock()
	opts := globalOptions
	mu.Unlock()
	return WidthWithOptions(str, opts)
}

// WidthWithOptions calculates the visual width of a string with specific options,
// bypassing the global settings and cache. This is useful for one-shot calculations
// where global state is not desired.
func WidthWithOptions(str string, opts Options) int {
	// stripped := ansi.ReplaceAllLiteralString(str, "")
	return calculateWidth(strip(str), opts)
}

// calculateWidth measures str one grapheme cluster at a time, which is the
// unit a terminal draws. Adding up rune widths instead counts every rune of an
// emoji sequence on its own: a four-person ZWJ sequence comes out four times
// too wide, and a text symbol followed by VS16 one column too narrow. Either
// way the column gets sized for a width the terminal never renders, and the
// row stops lining up with the borders around it.
func calculateWidth(str string, opts Options) int {
	// Printable ASCII is one column per byte in every mode, and each byte is
	// its own cluster, so skip the grapheme walk for the common case.
	if isPrintableASCII(str) {
		return len(str)
	}

	dwOpts := displaywidth.Options{EastAsianWidth: opts.EastAsianWidth}
	calculatedWidth := 0
	graphemes := dwOpts.StringGraphemes(str)
	for graphemes.Next() {
		cluster := graphemes.Value()
		// Tabs and the narrow-border override are per-rune rules, and a rune
		// they can apply to is always a cluster of its own.
		if r, size := utf8.DecodeRuneInString(cluster); size == len(cluster) {
			if opts.ForceNarrowBorders && isBoxDrawingChar(r) {
				calculatedWidth++
				continue
			}
			if IsTab(r) {
				calculatedWidth += TabWidth()
				continue
			}
		}
		calculatedWidth += graphemes.Width()
	}
	return calculatedWidth
}

// isBoxDrawingChar checks if a rune is within the Unicode Box Drawing range.
func isBoxDrawingChar(r rune) bool {
	return r >= 0x2500 && r <= 0x257F
}

// isPrintableASCII reports whether every byte of s is in 0x20..0x7E.
func isPrintableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

// oscBody splits a terminated OSC sequence into its content (without the
// leading ESC ]) and its string terminator (BEL or ESC \\).
func oscBody(seq string) (body, term string) {
	body = strings.TrimPrefix(seq, "\x1b]")
	if strings.HasSuffix(body, "\x07") {
		return strings.TrimSuffix(body, "\x07"), "\x07"
	}
	return strings.TrimSuffix(body, "\x1b\\"), "\x1b\\"
}

// nextStringTerminator returns, for every offset, the offset of the next string
// terminator (ESC \) at or after it, or len(s) when there is none. The scan
// below then answers "does this introducer ever close?" with one lookup instead
// of a forward scan per introducer, which is what keeps a long run of
// unterminated introducers linear.
func nextStringTerminator(s string) []int {
	next := make([]int, len(s)+1)
	next[len(s)] = len(s)
	for i := len(s) - 1; i >= 0; i-- {
		if i+1 < len(s) && s[i] == '\x1b' && s[i+1] == '\\' {
			next[i] = i
			continue
		}
		next[i] = next[i+1]
	}
	return next
}

// controlStringEndAt reports whether the control string opened at the introducer
// byte at i is closed by ST, and the offset just past the terminator. The ESC of
// the introducer is the byte before i, which is why the terminator is looked for
// from i+1.
func controlStringEndAt(s string, i int, next []int) (int, bool) {
	if i+1 > len(s) {
		return 0, false
	}
	j := next[i+1]
	if j >= len(s) {
		return 0, false
	}
	return j + 2, true
}

// stringTerminators builds the terminator table only when a control string
// actually needs it, so inputs with ordinary escape sequences avoid the
// allocation.
type stringTerminators struct {
	s    string
	next []int
}

func (t *stringTerminators) endAt(i int) (int, bool) {
	if t.next == nil {
		t.next = nextStringTerminator(t.s)
	}
	return controlStringEndAt(t.s, i, t.next)
}

// stripDanglingOpeners removes an escape introducer that never receives its
// terminator, keeping the bytes after it. An introducer that reaches the output
// would make a terminal consume whatever is printed next, so it is dropped in
// both the width and the truncation path.
//
// It is one pass over the input. An introducer whose string never closes is
// dropped where it stands and the scan carries on through its body, so a chain
// of them unwinds as it is read instead of exposing the next one to a fresh
// scan. Each byte is appended at most once and removed at most once, and the
// terminator lookup is precomputed, so a run of ESC bytes costs one step per
// byte rather than one rescan of an almost identical string per byte.
func stripDanglingOpeners(s string) string {
	if strings.IndexByte(s, '\x1b') == -1 {
		return s
	}
	terms := stringTerminators{s: s}
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		if s[i] != '\x1b' {
			out = append(out, s[i])
			i++
			continue
		}
		// A control string closed by ST is a sequence and is kept whole, an
		// embedded ESC included.
		if i+1 < len(s) && strings.IndexByte("PX^_", s[i+1]) >= 0 {
			if end, ok := terms.endAt(i + 1); ok {
				out = append(out, s[i:end]...)
				i = end
				continue
			}
			// Unterminated: the introducer goes, and its body is read as text -
			// which is where the next introducer of a chain is met and dropped
			// in the same pass.
			i += 2
			i = unwindExposedIntroducer(s, i, &terms, &out)
			continue
		}
		// An introducer followed by intermediates is dangling only when no
		// final byte follows them. When one does, ESC and the intermediates
		// are kept and the final byte is copied on the next turn.
		j := i + 1
		for j < len(s) && s[j] >= 0x20 && s[j] <= 0x2f {
			j++
		}
		if j == len(s) {
			break
		}
		out = append(out, s[i:j]...)
		i = j
	}
	return trimTrailingOpeners(out)
}

// unwindExposedIntroducer handles the seam a removal leaves behind: when the
// kept bytes end with the ESC of a new introducer and the next unread byte is
// its introducer byte, the pair is a fresh introducer. It is a sequence when ST
// closes it, and otherwise it goes too - which is how a chain such as
// "ESC ESC P P" reduces to nothing. Each turn pops one kept byte and consumes
// one input byte, so the whole unwind stays linear.
func unwindExposedIntroducer(s string, i int, terms *stringTerminators, out *[]byte) int {
	for i < len(s) && len(*out) > 0 && (*out)[len(*out)-1] == '\x1b' && strings.IndexByte("PX^_", s[i]) >= 0 {
		if end, ok := terms.endAt(i); ok {
			*out = append(*out, s[i:end]...)
			return end
		}
		*out = (*out)[:len(*out)-1]
		i++
	}
	return i
}

// trimTrailingOpeners drops the introducers that a removal left at the end of
// the input: an ESC with only intermediates after it never receives a final
// byte, and removing it can expose the one before it. Walking back from the end
// keeps that linear, where re-running the removal over the whole string was not.
func trimTrailingOpeners(out []byte) string {
	end := len(out)
	for end > 0 {
		k := end
		for k > 0 && out[k-1] >= 0x20 && out[k-1] <= 0x2f {
			k--
		}
		if k > 0 && out[k-1] == '\x1b' {
			end = k - 1
			continue
		}
		break
	}
	return string(out[:end])
}

func strip(s string) string {
	if strings.IndexByte(s, '\x1b') == -1 {
		return s
	}
	s = stripDanglingOpeners(s)
	return ansi.ReplaceAllLiteralString(s, "")
}

// Display calculates the visual width of a string using a specific runewidth.Condition.
// Deprecated: use WidthWithOptions with the new twwidth.Options struct instead.
// This function is kept for backward compatibility.
func Display(cond *runewidth.Condition, str string) int {
	if cond == nil {
		return Width(str)
	}
	opts := Options{EastAsianWidth: cond.EastAsianWidth}
	return WidthWithOptions(str, opts)
}

// SetCondition sets the global East Asian width setting based on a runewidth.Condition.
// Deprecated: use SetOptions with the new twwidth.Options struct instead.
// This function is kept for backward compatibility.
func SetCondition(cond *runewidth.Condition) {
	if cond == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	newEastAsianWidth := cond.EastAsianWidth
	if globalOptions.EastAsianWidth != newEastAsianWidth {
		globalOptions.EastAsianWidth = newEastAsianWidth
		widthCache.Purge()
	}
}
