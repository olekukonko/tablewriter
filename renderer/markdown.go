package renderer

import (
	"io"
	"strings"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

var _ tw.Renditioning = (*Markdown)(nil)

// Markdown renders tables in Markdown format with customizable settings.
type Markdown struct {
	autoHidden      []bool
	config          tw.Rendition // Rendering configuration
	logger          *ll.Logger   // Debug trace messages
	headerAlignment tw.Alignment // Cached header alignments
	bodyAlignment   tw.Alignment // Cached body alignments
	bodyResolved    bool         // Whether body alignment has been resolved from actual row data
	w               io.Writer
	// Deferred header and separator rendering
	pendingHeader    []string
	pendingSeparator bool
	pendingSepCtx    tw.Formatting
	// Columns that have a cell of their own in the separator, and so in the table
	columns map[int]bool
	// Lines of the current body or footer row, written as one line once the row ends
	pendingRow    [][]string
	pendingRowCtx tw.Formatting
}

// NewMarkdown initializes a Markdown renderer with defaults tailored for Markdown.
func NewMarkdown(configs ...tw.Rendition) *Markdown {
	cfg := defaultBlueprint()
	cfg.Symbols = tw.NewSymbols(tw.StyleMarkdown)
	cfg.Borders = tw.Border{Left: tw.On, Right: tw.On, Top: tw.Off, Bottom: tw.Off}
	cfg.Settings.Separators.BetweenColumns = tw.On
	cfg.Settings.Separators.BetweenRows = tw.Off
	cfg.Settings.Lines.ShowHeaderLine = tw.On
	cfg.Settings.Lines.ShowTop = tw.Off
	cfg.Settings.Lines.ShowBottom = tw.Off
	cfg.Settings.Lines.ShowFooterLine = tw.Off

	if len(configs) > 0 {
		cfg = mergeMarkdownConfig(cfg, configs[0])
	}
	return &Markdown{config: cfg, logger: ll.New("markdown").Disable()}
}

func (m *Markdown) Close() error {
	m.flushRow()
	if !m.pendingSeparator {
		return nil
	}

	// If we have a deferred separator but body alignment was never resolved,
	// fall back to header alignment so the header and separator still render.
	if !m.bodyResolved && len(m.headerAlignment) > 0 {
		m.bodyResolved = true
		m.bodyAlignment = make(tw.Alignment, len(m.headerAlignment))
		copy(m.bodyAlignment, m.headerAlignment)
	}

	if m.bodyResolved {
		m.renderDeferredHeader()
	}

	return nil
}

// Config returns the renderer's current configuration.
func (m *Markdown) Config() tw.Rendition {
	return m.config
}

// EscapeContent satisfies tw.ContentEscaper: it returns content as Row,
// Header and Footer write it, with "|" escaped.
func (m *Markdown) EscapeContent(content string) string {
	return escapePipes(content)
}

// Footer collects the Markdown table footer, which is written as one more table row.
func (m *Markdown) Footer(footers [][]string, ctx tw.Formatting) {
	if len(footers) == 0 || len(footers[0]) == 0 {
		m.logger.Debug("Footer: No footers to render")
		return
	}
	m.collectRow(footers[0], ctx)
}

// Header collects the Markdown table header. A Markdown header is a single line, so the
// lines of a multi-line header are joined. Rendering is deferred until body alignment is known.
func (m *Markdown) Header(headers [][]string, ctx tw.Formatting) {
	m.resolveHeaderAlignment(ctx)
	if len(headers) == 0 || len(headers[0]) == 0 {
		m.logger.Debug("Header: No headers to render")
		return
	}
	m.logger.Debugf("Rendering header with %d lines, widths=%v, current=%v, next=%v",
		len(headers), ctx.Row.Widths, ctx.Row.Current, ctx.Row.Next)

	for _, line := range headers {
		m.pendingHeader = joinHeaderLine(m.pendingHeader, line)
	}
	m.pendingSeparator = true
	m.pendingSepCtx = ctx
	m.logger.Debug("Header: Deferred rendering until body alignment is known")
}

func (m *Markdown) Line(ctx tw.Formatting) {
	m.logger.Debugf("Line: Generic Line call received (pos: %s, loc: %s). Markdown ignores these.",
		ctx.Row.Position, ctx.Row.Location)
}

func (m *Markdown) Logger(logger *ll.Logger) {
	m.logger = logger.Namespace("markdown")
}

func (m *Markdown) Rendition(config tw.Rendition) {
	m.config = mergeMarkdownConfig(m.config, config)
	m.Reset()
}

// Reset clears the renderer's internal state, including debug traces.
func (m *Markdown) Reset() {
	m.autoHidden = nil
	m.headerAlignment = nil
	m.bodyAlignment = nil
	m.bodyResolved = false
	m.pendingHeader = nil
	m.pendingSeparator = false
	m.columns = nil
	m.pendingRow = nil
	m.logger.Info("Reset: Cleared alignment caches")
}

// Row collects a Markdown table data row.
func (m *Markdown) Row(row []string, ctx tw.Formatting) {
	m.collectRow(row, ctx)
}

// collectRow collects one line of a body or footer row. A Markdown row is a single line, so
// the lines of a multi-line row are joined and written when the next row starts or the table ends.
// First row triggers deferred separator if pending.
func (m *Markdown) collectRow(row []string, ctx tw.Formatting) {
	m.resolveBodyAlignment(ctx)
	if isFillerLine(ctx) {
		return
	}
	if ctx.IsSubRow && m.pendingRow != nil {
		m.pendingRow = appendRowLine(m.pendingRow, row, ctx, true)
		return
	}
	m.flushRow()

	// Render deferred separator if pending and body alignment is now known
	if m.pendingSeparator && m.bodyResolved {
		m.renderDeferredHeader()
	}

	m.pendingRow = appendRowLine([][]string{}, row, ctx, true)
	m.pendingRowCtx = ctx
}

// flushRow writes the collected row.
func (m *Markdown) flushRow() {
	if m.pendingRow == nil {
		return
	}
	ctx := m.pendingRowCtx
	row := make([]string, len(m.pendingRow))
	for i, lines := range m.pendingRow {
		row[i] = joinRowLines(lines)
	}
	m.pendingRow = nil
	m.logger.Debugf("Rendering row with data=%v, widths=%v, previous=%v, current=%v, next=%v",
		row, ctx.Row.Widths, ctx.Row.Previous, ctx.Row.Current, ctx.Row.Next)
	m.renderMarkdownLine(row, ctx, false)
}

func (m *Markdown) Start(w io.Writer) error {
	// A renderer can draw more than one table: the alignments and the deferred
	// header of the previous one say nothing about the table that starts here.
	m.autoHidden = nil
	m.headerAlignment = nil
	m.bodyAlignment = nil
	m.bodyResolved = false
	m.pendingHeader = nil
	m.pendingSeparator = false
	m.columns = nil
	m.pendingRow = nil
	m.w = w
	m.logger.Debug("Markdown.Start() called.")
	return nil
}

// SetAutoHiddenColumns receives the batch AutoHide mask after Start.
// Markdown reads the slice until Close. Wrappers must forward this method
// to support AutoHide. Explicit zero widths alone do not hide columns.
func (m *Markdown) SetAutoHiddenColumns(hidden []bool) {
	m.autoHidden = hidden
}

// formatCell formats a Markdown cell's content with padding and alignment, ensuring at least 3 characters wide.
func (m *Markdown) formatCell(content string, width int, align tw.Align, padding tw.Padding) string {
	parts := formatCellParts(content, width, padding, align, cellFormatOptions{
		emptyPaddingAsSpace:   true,
		minWidth:              3,
		minWidthFitsContent:   true,
		centerClampsToPadding: true,
	})
	targetWidth := parts.targetWidth
	leftPaddingWidth := parts.leftRegionWidth
	rightPaddingWidth := parts.rightRegionWidth

	result := markdownPadding(parts.leftPadChar, parts.leftPadWidth, leftPaddingWidth) +
		parts.content +
		markdownPadding(parts.rightPadChar, parts.rightPadWidth, rightPaddingWidth)

	finalWidth := twwidth.Width(result)
	if finalWidth != targetWidth {
		m.logger.Debugf("Markdown formatCell MISMATCH: content='%s', target_w=%d, paddingL='%s', paddingR='%s', align=%s -> result='%s', result_w=%d",
			content, targetWidth, padding.Left, padding.Right, align, result, finalWidth)
		adjNeeded := targetWidth - finalWidth
		if adjNeeded > 0 {
			adjStr := strings.Repeat(tw.Space, adjNeeded)
			switch align {
			case tw.AlignRight:
				result = adjStr + result
			case tw.AlignCenter:
				leftAdj := adjNeeded / 2
				rightAdj := adjNeeded - leftAdj
				result = strings.Repeat(tw.Space, leftAdj) + result + strings.Repeat(tw.Space, rightAdj)
			default:
				result += adjStr
			}
		} else {
			// Padding and the cell can interact at a grapheme boundary. Use spaces
			// if the combined string is too wide so the cell content stays intact.
			result = strings.Repeat(tw.Space, leftPaddingWidth) + parts.content + strings.Repeat(tw.Space, rightPaddingWidth)
		}
		m.logger.Debugf("Markdown formatCell Corrected: target_w=%d, result='%s', new_w=%d", targetWidth, result, twwidth.Width(result))
	}

	m.logger.Call(func(l *ll.Logger) {
		l.Debugf("Markdown formatCell: content='%s', width=%d, align=%s, paddingL='%s', paddingR='%s' -> '%s' (target %d)",
			content, width, align, padding.Left, padding.Right, result, targetWidth)
	})
	return result
}

func (m *Markdown) formatSeparator(width int, align tw.Align) string {
	targetWidth := tw.Max(3, width)
	var sb strings.Builder

	switch align {
	case tw.AlignLeft:
		sb.WriteRune(':')
		sb.WriteString(strings.Repeat("-", targetWidth-1))
	case tw.AlignRight:
		sb.WriteString(strings.Repeat("-", targetWidth-1))
		sb.WriteRune(':')
	case tw.AlignCenter:
		sb.WriteRune(':')
		sb.WriteString(strings.Repeat("-", targetWidth-2))
		sb.WriteRune(':')
	default:
		sb.WriteRune(':')
		sb.WriteString(strings.Repeat("-", targetWidth-2))
		sb.WriteRune(':')
	}

	result := sb.String()
	currentLen := twwidth.Width(result)
	if currentLen < targetWidth {
		result += strings.Repeat("-", targetWidth-currentLen)
	} else if currentLen > targetWidth {
		result = twwidth.Truncate(result, targetWidth)
	}

	m.logger.Debugf("Markdown formatSeparator: width=%d, align=%s -> '%s'", width, align, result)
	return result
}

// renderDeferredHeader renders the header and separator lines now that body alignment is known.
func (m *Markdown) renderDeferredHeader() {
	m.logger.Debug("Rendering deferred header with known body alignment: %s", m.bodyAlignment)

	m.renderMarkdownLine(m.pendingHeader, m.pendingSepCtx, false)
	m.pendingHeader = nil

	sepCtx := m.pendingSepCtx
	sepCtx.Row.Widths = m.pendingSepCtx.Row.Widths
	sepCtx.Row.Previous = m.pendingSepCtx.Row.Current
	sepCtx.IsSubRow = true
	sepCtx.Row.Current = m.pendingSepCtx.Row.Current // Use header context for separator rendering

	m.renderMarkdownLine(nil, sepCtx, true)
	m.pendingSeparator = false
}

// renderMarkdownLine renders a single Markdown line (header, row, footer, or separator) with pipes and alignment.
func (m *Markdown) renderMarkdownLine(line []string, ctx tw.Formatting, isHeaderSep bool) {
	numCols := 0
	if len(ctx.Row.Widths) > 0 {
		numCols = maxColumnCount(ctx.Row.Widths)
	} else if len(ctx.Row.Current) > 0 {
		numCols = maxColumnCount(ctx.Row.Current)
	} else if len(line) > 0 && !isHeaderSep {
		numCols = len(line)
	}

	if numCols == 0 && !isHeaderSep {
		m.logger.Debug("renderMarkdownLine: Skipping line with zero columns.")
		return
	}

	var output strings.Builder
	prefix := m.config.Symbols.Column()
	if m.config.Borders.Left == tw.Off {
		prefix = tw.Empty
	}
	suffix := m.config.Symbols.Column()
	if m.config.Borders.Right == tw.Off {
		suffix = tw.Empty
	}
	separator := m.config.Symbols.Column()
	output.WriteString(prefix)
	written := 0
	hidden := 0

	colIndex := 0
	separatorWidth := columnSeparatorWidth(m.config.Settings, m.config.Symbols)

	for colIndex < numCols {
		source := colIndex
		span := 1
		merge := ctx.Row.Current[colIndex].Merge.Horizontal
		if merge.Present {
			if !merge.Start {
				colIndex++
				continue
			}
			span = max(1, merge.Span)
		}

		// Keep the text of a merged cell, but use the first visible column's
		// alignment and padding.
		for span > 0 && colIndex < len(m.autoHidden) && m.autoHidden[colIndex] {
			colIndex++
			hidden++
			span--
		}
		if span == 0 {
			continue
		}

		cellCtx, ok := ctx.Row.Current[colIndex]
		defaultPadding := tw.Padding{Left: tw.Space, Right: tw.Space}
		if !ok {
			cellCtx = tw.CellContext{
				Data: tw.Empty, Align: tw.AlignNone, Padding: defaultPadding,
				Width: ctx.Row.Widths.Get(colIndex), Merge: tw.MergeState{},
			}
		} else if !cellCtx.Padding.Paddable() {
			cellCtx.Padding = defaultPadding
		}

		if written > 0 {
			output.WriteString(separator)
			m.logger.Call(func(l *ll.Logger) {
				l.Debugf("renderMarkdownLine: Added separator '%s' before col %d", separator, colIndex)
			})
		}
		written++

		visualWidth := 0
		if merge.Present {
			visualWidth = horizontalMergeWidth(ctx.NormalizedWidths, colIndex, span, horizontalMergeWidthOptions{
				columnLimit:    numCols,
				separatorWidth: separatorWidth,
				clampNegative:  true,
			})
			m.logger.Debugf("renderMarkdownLine: HMerge col %d, span %d, visualWidth %d", colIndex, span, visualWidth)
		} else {
			visualWidth = ctx.Row.Widths.Get(colIndex)
			m.logger.Debugf("renderMarkdownLine: Regular col %d, visualWidth %d", colIndex, visualWidth)
		}
		if visualWidth < 0 {
			visualWidth = 0
		}

		emptyCells := ""
		if merge.Present && !isHeaderSep {
			missing := m.missingCells(ctx.Row.Current, colIndex+span, numCols, written)
			emptyCells = strings.Repeat(separator, missing)
			written += missing
			visualWidth = max(visualWidth-twwidth.Width(emptyCells), 0)
		}

		var formattedSegment string
		if isHeaderSep {
			if m.columns == nil {
				m.columns = make(map[int]bool)
			}
			m.columns[colIndex] = true
			// Separator: use body alignment (if resolved) else header alignment
			headerAlign := tw.AlignNone
			if colIndex < len(m.headerAlignment) {
				headerAlign = m.headerAlignment[colIndex]
			}
			bodyAlign := tw.AlignNone
			if m.bodyResolved && colIndex < len(m.bodyAlignment) {
				bodyAlign = m.bodyAlignment[colIndex]
			}
			sepAlign := m.resolveAlignmentRule(headerAlign, bodyAlign)
			formattedSegment = m.formatSeparator(visualWidth, sepAlign)
			m.logger.Debugf("renderMarkdownLine: Separator col %d - headerAlign=%s, bodyAlign=%s, final=%s",
				colIndex, headerAlign, bodyAlign, sepAlign)
		} else {
			content := ""
			if source < len(line) {
				content = escapePipes(line[source])
			}
			if ctx.Row.Position == tw.Header {
				// Header content uses its own alignment
				headerAlign := tw.AlignNone
				if colIndex < len(m.headerAlignment) {
					headerAlign = m.headerAlignment[colIndex]
				}
				if !isExplicitAlign(headerAlign) {
					headerAlign = tw.AlignCenter
				}
				formattedSegment = m.formatCell(content, visualWidth, headerAlign, cellCtx.Padding)
				m.logger.Debugf("renderMarkdownLine: Header col %d - align=%s", colIndex, headerAlign)
			} else {
				// Body/footer: apply rules
				headerAlign := tw.AlignNone
				if colIndex < len(m.headerAlignment) {
					headerAlign = m.headerAlignment[colIndex]
				}
				bodyAlign := tw.AlignNone
				if m.bodyResolved && colIndex < len(m.bodyAlignment) {
					bodyAlign = m.bodyAlignment[colIndex]
				}
				rowAlign := m.resolveAlignmentRule(headerAlign, bodyAlign)
				formattedSegment = m.formatCell(content, visualWidth, rowAlign, cellCtx.Padding)
				m.logger.Call(func(l *ll.Logger) {
					l.Debugf("renderMarkdownLine: Row col %d - headerAlign=%s, bodyAlign=%s, final=%s",
						colIndex, headerAlign, bodyAlign, rowAlign)
				})
			}
		}
		output.WriteString(formattedSegment)
		output.WriteString(emptyCells)
		m.logger.Call(func(l *ll.Logger) {
			l.Debugf("renderMarkdownLine: Wrote col %d (span %d, width %d): '%s'",
				colIndex, span, visualWidth, formattedSegment)
		})
		colIndex += span
	}

	if written == 0 {
		return
	}
	// After hiding columns, keep a leading delimiter so the last column
	// still parses as a table. An empty cell needs both delimiters.
	single := hidden > 0 && numCols-hidden == 1 && len(m.headerAlignment) > 0 && prefix == "" && suffix == ""
	if single && strings.TrimSpace(output.String()) == "" {
		suffix = separator
	}
	output.WriteString(suffix)
	output.WriteString(tw.NewLine)
	text := output.String()
	if single {
		text = separator + text
	}
	m.w.Write([]byte(text))
	m.logger.Debugf("renderMarkdownLine: Final line: %s", strings.TrimSuffix(text, tw.NewLine))
}

// missingCells returns how many empty cells to write after a merged cell so that the cell starting
// at or after column next lands under its header, when written cells come before it. Markdown has no
// column spans, so without them the cells after a merge move to the left. It is zero when no cell
// follows, because a row may end early, and it never pushes a cell past the last header.
func (m *Markdown) missingCells(row map[int]tw.CellContext, next, numCols, written int) int {
	target, following := -1, 0
	for next < numCols {
		span := 1
		if merge := row[next].Merge.Horizontal; merge.Present && merge.Start {
			span = max(1, merge.Span)
		}
		for col := next; col < next+span; col++ {
			if col < len(m.autoHidden) && m.autoHidden[col] {
				continue
			}
			if following == 0 {
				target = col
			}
			following++
			break
		}
		next += span
	}
	if following == 0 {
		return 0
	}
	before := -1
	for col := range m.columns {
		if col <= target {
			before++
		}
	}
	return max(min(before, len(m.columns)-following)-written, 0)
}

// resolveAlignmentRule applies the Deliberate Rules:
// Rule 1: No explicit alignment → Center (backward compatible)
// Rule 2 & 3: Body has explicit alignment → Body wins
// Rule 4: Only header has explicit alignment → Header wins
func (m *Markdown) resolveAlignmentRule(headerAlign, bodyAlign tw.Align) tw.Align {
	headerExplicit := isExplicitAlign(headerAlign)
	bodyExplicit := isExplicitAlign(bodyAlign)

	if bodyExplicit {
		return bodyAlign
	} else if headerExplicit {
		return headerAlign
	}
	return tw.AlignCenter
}

func (m *Markdown) resolveBodyAlignment(ctx tw.Formatting) tw.Alignment {
	// Only resolve from actual row data once
	if m.bodyResolved {
		return m.bodyAlignment
	}

	total := len(ctx.Row.Current)
	if total == 0 {
		return m.bodyAlignment
	}

	// Initialize if needed
	if len(m.bodyAlignment) == 0 {
		for i := 0; i < total; i++ {
			m.bodyAlignment = append(m.bodyAlignment, tw.AlignNone)
		}
	}

	// Only update from row context if position is Row or Footer (not Header/separator)
	if ctx.Row.Position == tw.Row || ctx.Row.Position == tw.Footer {
		for i := 0; i < total && i < len(m.bodyAlignment); i++ {
			m.bodyAlignment[i] = ctx.Row.Current[i].Align
		}
		m.bodyResolved = true
		m.logger.Debugf(" → Body Align Resolved from %s: %s", ctx.Row.Position, m.bodyAlignment)
	}

	return m.bodyAlignment
}

func (m *Markdown) resolveHeaderAlignment(ctx tw.Formatting) tw.Alignment {
	if len(m.headerAlignment) != 0 {
		return m.headerAlignment
	}
	total := len(ctx.Row.Current)
	for i := 0; i < total; i++ {
		m.headerAlignment = append(m.headerAlignment, tw.AlignNone)
	}
	for i := 0; i < total; i++ {
		m.headerAlignment[i] = ctx.Row.Current[i].Align
	}
	m.logger.Debugf(" → Header Align Resolved %s", m.headerAlignment)
	return m.headerAlignment
}

// escapePipes escapes "|" in cell content so it is not read as a column
// separator. A pipe after an odd number of backslashes is already escaped
// and is left as it is.
func escapePipes(s string) string {
	var sb strings.Builder
	start := 0
	for offset := 0; offset < len(s); {
		i := strings.IndexByte(s[offset:], '|')
		if i < 0 {
			break
		}
		i += offset
		offset = i + 1
		j := i
		for j > 0 && s[j-1] == '\\' {
			j--
		}
		if (i-j)%2 != 0 {
			continue
		}
		if start == 0 {
			sb.Grow(len(s) + strings.Count(s, "|"))
		}
		sb.WriteString(s[start:i])
		sb.WriteString("\\|")
		start = offset
	}
	if start == 0 {
		return s
	}
	sb.WriteString(s[start:])
	return sb.String()
}

// joinHeaderLine appends each cell of line to the same cell of header, separated by a space.
func joinHeaderLine(header, line []string) []string {
	if header == nil {
		return append([]string{}, line...)
	}
	for i, cell := range line {
		cell = strings.TrimSpace(cell)
		switch {
		case i >= len(header):
			header = append(header, cell)
		case strings.TrimSpace(header[i]) == tw.Empty:
			header[i] = cell
		case cell != tw.Empty:
			header[i] += tw.Space + cell
		}
	}
	return header
}

// joinRowLines joins the lines of a body cell with a space. Blank lines are kept as <br>,
// the only line break a Markdown table cell can hold.
func joinRowLines(lines []string) string {
	const lineBreak = "<br>"
	var sb strings.Builder
	blanks := 0
	for _, line := range lines {
		if line == tw.Empty {
			blanks++
			continue
		}
		switch {
		case sb.Len() == 0:
			sb.WriteString(strings.Repeat(lineBreak, blanks))
		case blanks > 0:
			sb.WriteString(strings.Repeat(lineBreak, blanks+1))
		default:
			sb.WriteString(tw.Space)
		}
		sb.WriteString(line)
		blanks = 0
	}
	// A cell of blank lines only is empty, e.g. one merged into the cell above
	if sb.Len() > 0 {
		sb.WriteString(strings.Repeat(lineBreak, blanks))
	}
	return sb.String()
}

func markdownPadding(pad string, padWidth, width int) string {
	if padWidth <= 1 {
		return strings.Repeat(pad, width)
	}
	return strings.Repeat(pad, width/padWidth) + strings.Repeat(tw.Space, width%padWidth)
}

// mergeMarkdownConfig combines user-provided config with Markdown defaults, enforcing Markdown-specific settings.
func mergeMarkdownConfig(defaults, overrides tw.Rendition) tw.Rendition {
	defaults = mergeRendition(defaults, overrides)
	// Enforce Markdown requirements
	defaults.Settings.Lines.ShowHeaderLine = tw.On
	defaults.Settings.Separators.BetweenColumns = tw.On
	return defaults
}
