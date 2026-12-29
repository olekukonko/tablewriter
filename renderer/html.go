package renderer

import (
	"errors"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/tw"
)

// HTMLConfig defines settings for the HTML table renderer.
type HTMLConfig struct {
	EscapeContent  bool   // Whether to escape cell content
	AddLinesTag    bool   // Whether to wrap multiline content in <lines> tags
	TableClass     string // CSS class for <table>
	HeaderClass    string // CSS class for <thead>
	BodyClass      string // CSS class for <tbody>
	FooterClass    string // CSS class for <tfoot>
	RowClass       string // CSS class for <tr> in body
	HeaderRowClass string // CSS class for <tr> in header
	FooterRowClass string // CSS class for <tr> in footer
}

// HTML renders tables in HTML format with customizable classes and content handling.
type HTML struct {
	config       HTMLConfig  // Renderer configuration
	w            io.Writer   // Output w
	trace        []string    // Debug trace messages
	tableStarted bool        // Tracks if <table> tag is open
	theadStarted bool        // Tracks if <thead> tag is open
	tbodyStarted bool        // Tracks if <tbody> tag is open
	tfootStarted bool        // Tracks if <tfoot> tag is open
	vMergeTrack  map[int]int // Tracks vertical merge spans by column index
	autoHidden   []bool      // Auto-hidden columns mask from batch AutoHide
	logger       *ll.Logger
	// Lines of the current body row, written as one <tr> once the row ends
	pendingRow    [][]string
	pendingRowCtx tw.Formatting
}

// NewHTML initializes an HTML renderer with the given w, debug setting, and optional configuration.
// It panics if the w is nil and applies defaults for unset config fields.
// Update: see https://github.com/olekukonko/tablewriter/issues/258
func NewHTML(configs ...HTMLConfig) *HTML {
	cfg := HTMLConfig{
		EscapeContent: true,
		AddLinesTag:   false,
	}
	if len(configs) > 0 {
		userCfg := configs[0]
		cfg.EscapeContent = userCfg.EscapeContent
		cfg.AddLinesTag = userCfg.AddLinesTag
		cfg.TableClass = userCfg.TableClass
		cfg.HeaderClass = userCfg.HeaderClass
		cfg.BodyClass = userCfg.BodyClass
		cfg.FooterClass = userCfg.FooterClass
		cfg.RowClass = userCfg.RowClass
		cfg.HeaderRowClass = userCfg.HeaderRowClass
		cfg.FooterRowClass = userCfg.FooterRowClass
	}
	return &HTML{
		config:       cfg,
		vMergeTrack:  make(map[int]int),
		tableStarted: false,
		tbodyStarted: false,
		tfootStarted: false,
		logger:       ll.New("html").Disable(),
	}
}

// Close ensures all open HTML tags (<table>, <thead>, <tbody>, <tfoot>) are properly closed.
func (h *HTML) Close() error {
	if h.w == nil {
		return errors.New("HTML Renderer Close called on nil internal w")
	}

	if h.tableStarted {
		h.logger.Debug("HTML.Close() called.")
		h.closePreviousSection()
		h.logger.Debug("Closing <table> tag.")
		_, err := fmt.Fprintln(h.w, "</table>")
		h.tableStarted = false
		h.tbodyStarted = false
		h.tfootStarted = false
		h.vMergeTrack = make(map[int]int)
		h.autoHidden = nil
		return err
	}
	h.logger.Debug("HTML.Close() called, but table was not started (no-op).")
	return nil
}

// Config returns a Rendition representation of the current configuration.
func (h *HTML) Config() tw.Rendition {
	return tw.Rendition{
		Borders:   tw.BorderNone,
		Symbols:   tw.NewSymbols(tw.StyleNone),
		Settings:  tw.Settings{},
		Streaming: false,
	}
}

// debugLog appends a formatted message to the debug trace if debugging is enabled.
// func (h *HTML) debugLog(format string, a ...interface{}) {
//	if h.debug {
//		msg := fmt.Sprintf(format, a...)
//		h.trace = append(h.trace, fmt.Sprintf("[HTML] %s", msg))
//	}
//}

// Debug returns the accumulated debug trace messages.
func (h *HTML) Debug() []string {
	return h.trace
}

// Footer renders the <tfoot> section with footer rows, supporting horizontal merges.
func (h *HTML) Footer(footers [][]string, ctx tw.Formatting) {
	if !h.tableStarted {
		h.logger.Debug("WARN: Footer called before Start")
		return
	}
	if len(footers) == 0 || len(footers[0]) == 0 {
		h.logger.Debug("Footer: No footers")
		return
	}

	// Each line of a multi-line footer arrives as its own call; keep them in one <tfoot>.
	if !h.tfootStarted {
		h.closePreviousSection()
		classAttr := tw.Empty
		if h.config.FooterClass != tw.Empty {
			classAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.FooterClass))
		}
		fmt.Fprintf(h.w, "<tfoot%s>\n", classAttr)
		h.tfootStarted = true
	}

	footerRow := footers[0]
	numCols := columnCountFromCells(ctx.Row.Current, len(footerRow))

	indent := "  "
	rowClassAttr := tw.Empty
	if h.config.FooterRowClass != tw.Empty {
		rowClassAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.FooterRowClass))
	}
	fmt.Fprintf(h.w, "%s<tr%s>", indent, rowClassAttr)

	renderedCols := 0
	for colIdx := 0; renderedCols < numCols && colIdx < numCols; {
		alignCol := h.firstVisibleColumn(colIdx, ctx.Row.Current[colIdx].Merge.Horizontal)
		if alignCol < 0 {
			colIdx++
			continue
		}
		// Skip columns consumed by vertical merges
		if remainingSpan, merging := h.vMergeTrack[colIdx]; merging && remainingSpan > 1 {
			h.logger.Debugf("Footer: Skipping col %d due to vmerge", colIdx)
			h.vMergeTrack[colIdx]--
			if h.vMergeTrack[colIdx] <= 1 {
				delete(h.vMergeTrack, colIdx)
			}
			colIdx++
			continue
		}

		cellCtx, ok := ctx.Row.Current[colIdx]
		if !ok {
			cellCtx = tw.CellContext{Align: tw.AlignRight}
		}
		if alignCol != colIdx {
			cellCtx.Align = ctx.Row.Current[alignCol].Align
		}
		originalContent := tw.Empty
		if colIdx < len(footerRow) {
			originalContent = footerRow[colIdx]
		}

		tag, attributes, processedContent := h.renderRowCell(originalContent, cellCtx, false, colIdx)
		fmt.Fprintf(h.w, "<%s%s>%s</%s>", tag, attributes, processedContent, tag)
		renderedCols++

		hSpan := 1
		if cellCtx.Merge.Horizontal.Present && cellCtx.Merge.Horizontal.Start {
			hSpan = cellCtx.Merge.Horizontal.Span
			renderedCols += (hSpan - 1)
		}
		colIdx += hSpan
	}
	fmt.Fprintf(h.w, "</tr>\n")
}

// Header renders the <thead> section with header rows, supporting horizontal merges.
func (h *HTML) Header(headers [][]string, ctx tw.Formatting) {
	if !h.tableStarted {
		h.logger.Debug("WARN: Header called before Start")
		return
	}
	if len(headers) == 0 || len(headers[0]) == 0 {
		h.logger.Debug("Header: No headers")
		return
	}

	// Each line of a multi-line header arrives as its own call; keep them in one <thead>.
	if !h.theadStarted {
		h.closePreviousSection()
		classAttr := tw.Empty
		if h.config.HeaderClass != tw.Empty {
			classAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.HeaderClass))
		}
		fmt.Fprintf(h.w, "<thead%s>\n", classAttr)
		h.theadStarted = true
	}

	headerRow := headers[0]
	numCols := columnCountFromCells(ctx.Row.Current, len(headerRow))

	indent := "  "
	rowClassAttr := tw.Empty
	if h.config.HeaderRowClass != tw.Empty {
		rowClassAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.HeaderRowClass))
	}
	fmt.Fprintf(h.w, "%s<tr%s>", indent, rowClassAttr)

	renderedCols := 0
	for colIdx := 0; renderedCols < numCols && colIdx < numCols; {
		alignCol := h.firstVisibleColumn(colIdx, ctx.Row.Current[colIdx].Merge.Horizontal)
		if alignCol < 0 {
			colIdx++
			continue
		}
		// Skip columns consumed by vertical merges
		if remainingSpan, merging := h.vMergeTrack[colIdx]; merging && remainingSpan > 1 {
			h.logger.Debugf("Header: Skipping col %d due to vmerge", colIdx)
			h.vMergeTrack[colIdx]--
			if h.vMergeTrack[colIdx] <= 1 {
				delete(h.vMergeTrack, colIdx)
			}
			colIdx++
			continue
		}

		// Render cell
		cellCtx, ok := ctx.Row.Current[colIdx]
		if !ok {
			cellCtx = tw.CellContext{Align: tw.AlignCenter}
		}
		if alignCol != colIdx {
			cellCtx.Align = ctx.Row.Current[alignCol].Align
		}
		originalContent := tw.Empty
		if colIdx < len(headerRow) {
			originalContent = headerRow[colIdx]
		}

		tag, attributes, processedContent := h.renderRowCell(originalContent, cellCtx, true, colIdx)
		fmt.Fprintf(h.w, "<%s%s>%s</%s>", tag, attributes, processedContent, tag)
		renderedCols++

		// Handle horizontal merges
		hSpan := 1
		if cellCtx.Merge.Horizontal.Present && cellCtx.Merge.Horizontal.Start {
			hSpan = cellCtx.Merge.Horizontal.Span
			renderedCols += (hSpan - 1)
		}
		colIdx += hSpan
	}
	fmt.Fprintf(h.w, "</tr>\n")
}

// Line is a no-op for HTML rendering, as structural lines are handled by tags.
func (h *HTML) Line(ctx tw.Formatting) {}

func (h *HTML) Logger(logger *ll.Logger) {
	h.logger = logger
}

// Reset clears the renderer's internal state, including debug traces and merge tracking.
func (h *HTML) Reset() {
	h.logger.Debug("HTML.Reset() called.")
	h.tableStarted = false
	h.theadStarted = false
	h.tbodyStarted = false
	h.tfootStarted = false
	h.vMergeTrack = make(map[int]int)
	h.autoHidden = nil
	h.pendingRow = nil
	h.trace = nil
}

// SetAutoHiddenColumns receives the batch AutoHide mask after Start.
// HTML reads the slice until Close.
func (h *HTML) SetAutoHiddenColumns(hidden []bool) {
	h.autoHidden = hidden
}

func (h *HTML) isAutoHidden(colIdx int) bool {
	return colIdx >= 0 && colIdx < len(h.autoHidden) && h.autoHidden[colIdx]
}

// firstVisibleColumn returns the first column of the cell starting at colIdx that
// is not auto-hidden, or -1 if all of them are. A merged cell that starts in a
// hidden column is still rendered when it spans a visible one.
func (h *HTML) firstVisibleColumn(colIdx int, merge tw.MergeStateOption) int {
	span := 1
	if merge.Present && merge.Start {
		span = max(1, merge.Span)
	}
	for k := 0; k < span; k++ {
		if !h.isAutoHidden(colIdx + k) {
			return colIdx + k
		}
	}
	return -1
}

// Row collects a body row. Each line of a multi-line row arrives as its own call;
// the lines are joined per cell and written as one <tr> when the next row starts
// or the section closes.
func (h *HTML) Row(row []string, ctx tw.Formatting) {
	if !h.tableStarted {
		h.logger.Debug("WARN: Row called before Start")
		return
	}
	if isFillerLine(ctx) {
		return
	}
	if ctx.IsSubRow && h.pendingRow != nil {
		h.pendingRow = appendRowLine(h.pendingRow, row, ctx)
		return
	}
	h.flushRow()

	if !h.tbodyStarted {
		h.closePreviousSection()
		classAttr := tw.Empty
		if h.config.BodyClass != tw.Empty {
			classAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.BodyClass))
		}
		h.logger.Debugf("Writing opening <tbody%s> tag", classAttr)
		fmt.Fprintf(h.w, "<tbody%s>\n", classAttr)
		h.tbodyStarted = true
	}
	h.pendingRow = appendRowLine([][]string{}, row, ctx)
	h.pendingRowCtx = ctx
}

// flushRow writes the collected body row as a <tr>, supporting horizontal and vertical merges.
func (h *HTML) flushRow() {
	if h.pendingRow == nil {
		return
	}
	ctx := h.pendingRowCtx
	row := make([]string, len(h.pendingRow))
	for i, lines := range h.pendingRow {
		row[i] = strings.Join(lines, tw.NewLine)
		// A cell of blank lines only is empty, e.g. one merged into the cell above
		if strings.Trim(row[i], tw.NewLine) == tw.Empty {
			row[i] = tw.Empty
		}
	}
	h.pendingRow = nil

	h.logger.Debugf("Rendering row data: %v", row)
	numCols := columnCountFromCells(ctx.Row.Current, len(row))

	indent := "  "
	rowClassAttr := tw.Empty
	if h.config.RowClass != tw.Empty {
		rowClassAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.RowClass))
	}
	fmt.Fprintf(h.w, "%s<tr%s>", indent, rowClassAttr)

	renderedCols := 0
	for colIdx := 0; renderedCols < numCols && colIdx < numCols; {
		alignCol := h.firstVisibleColumn(colIdx, ctx.Row.Current[colIdx].Merge.Horizontal)
		if alignCol < 0 {
			colIdx++
			continue
		}
		// Skip columns consumed by vertical merges
		if remainingSpan, merging := h.vMergeTrack[colIdx]; merging && remainingSpan > 1 {
			h.logger.Debugf("Row: Skipping render for col %d due to vertical merge (remaining %d)", colIdx, remainingSpan-1)
			h.vMergeTrack[colIdx]--
			if h.vMergeTrack[colIdx] <= 1 {
				delete(h.vMergeTrack, colIdx)
			}
			colIdx++
			continue
		}

		// Render cell
		cellCtx, ok := ctx.Row.Current[colIdx]
		if !ok {
			cellCtx = tw.CellContext{Align: tw.AlignLeft}
		}
		if alignCol != colIdx {
			cellCtx.Align = ctx.Row.Current[alignCol].Align
		}
		originalContent := tw.Empty
		if colIdx < len(row) {
			originalContent = row[colIdx]
		}

		tag, attributes, processedContent := h.renderRowCell(originalContent, cellCtx, false, colIdx)
		fmt.Fprintf(h.w, "<%s%s>%s</%s>", tag, attributes, processedContent, tag)
		renderedCols++

		// Handle horizontal merges
		hSpan := 1
		if cellCtx.Merge.Horizontal.Present && cellCtx.Merge.Horizontal.Start {
			hSpan = cellCtx.Merge.Horizontal.Span
			renderedCols += (hSpan - 1)
		}
		colIdx += hSpan
	}
	fmt.Fprintf(h.w, "</tr>\n")
}

// Start begins the HTML table rendering by opening the <table> tag.
func (h *HTML) Start(w io.Writer) error {
	h.w = w
	h.Reset()
	h.logger.Debug("HTML.Start() called.")

	classAttr := tw.Empty
	if h.config.TableClass != tw.Empty {
		classAttr = fmt.Sprintf(` class="%s"`, html.EscapeString(h.config.TableClass))
	}
	h.logger.Debugf("Writing opening <table%s> tag", classAttr)
	_, err := fmt.Fprintf(h.w, "<table%s>\n", classAttr)
	if err != nil {
		return err
	}
	h.tableStarted = true
	return nil
}

// WriteCaption writes the table's caption as a <caption> element. It has to be the
// first element of the table, so this is called right after Start.
func (h *HTML) WriteCaption(caption tw.Caption) error {
	text := svgANSI.ReplaceAllLiteralString(caption.Text, tw.Empty)
	if h.config.EscapeContent {
		text = html.EscapeString(text)
	}
	text = strings.ReplaceAll(text, tw.NewLine, "<br>")

	style := "caption-side: top;"
	if caption.Spot >= tw.SpotBottomLeft && caption.Spot <= tw.SpotBottomRight {
		style = "caption-side: bottom;"
	}
	switch caption.Align {
	case tw.AlignLeft, tw.AlignCenter, tw.AlignRight:
		style += fmt.Sprintf(" text-align: %s;", caption.Align)
	}
	_, err := fmt.Fprintf(h.w, `<caption style="%s">%s</caption>%s`, style, text, tw.NewLine)
	return err
}

// closePreviousSection closes any open <thead>, <tbody> or <tfoot> sections.
func (h *HTML) closePreviousSection() {
	if h.theadStarted {
		h.logger.Debug("Closing <thead> tag")
		fmt.Fprintln(h.w, "</thead>")
		h.theadStarted = false
	}
	if h.tbodyStarted {
		h.flushRow()
		h.logger.Debug("Closing <tbody> tag")
		fmt.Fprintln(h.w, "</tbody>")
		h.tbodyStarted = false
	}
	if h.tfootStarted {
		h.logger.Debug("Closing <tfoot> tag")
		fmt.Fprintln(h.w, "</tfoot>")
		h.tfootStarted = false
	}
}

// renderRowCell generates HTML for a single cell, handling content escaping, merges, and alignment.
func (h *HTML) renderRowCell(originalContent string, cellCtx tw.CellContext, isHeader bool, colIdx int) (tag, attributes, processedContent string) {
	tag = "td"
	if isHeader {
		tag = "th"
	}

	// Process content
	// Terminal escape sequences (colors, hyperlinks) mean nothing in HTML and
	// would show as stray characters, so only the text they style is kept.
	if strings.ContainsRune(originalContent, '\x1b') {
		originalContent = svgANSI.ReplaceAllLiteralString(originalContent, tw.Empty)
	}
	processedContent = originalContent
	containsNewline := strings.Contains(originalContent, "\n")

	if h.config.EscapeContent {
		processedContent = html.EscapeString(originalContent)
	}
	if containsNewline {
		processedContent = strings.ReplaceAll(processedContent, "\n", "<br>")
	}

	if containsNewline && h.config.AddLinesTag {
		processedContent = "<lines>" + processedContent + "</lines>"
	}

	// Build attributes
	var attrBuilder strings.Builder
	merge := cellCtx.Merge

	if merge.Horizontal.Present && merge.Horizontal.Start && merge.Horizontal.Span > 1 {
		visibleSpan := 0
		for k := 0; k < merge.Horizontal.Span; k++ {
			if !h.isAutoHidden(colIdx + k) {
				visibleSpan++
			}
		}
		if visibleSpan > 1 {
			fmt.Fprintf(&attrBuilder, ` colspan="%d"`, visibleSpan)
		}
	}

	vSpan := 0
	if !isHeader {
		if merge.Vertical.Present && merge.Vertical.Start {
			vSpan = merge.Vertical.Span
		} else if merge.Hierarchical.Present && merge.Hierarchical.Start {
			vSpan = merge.Hierarchical.Span
		}
		if vSpan > 1 {
			fmt.Fprintf(&attrBuilder, ` rowspan="%d"`, vSpan)
			// The rows below skip every column the cell covers, not just the first.
			hSpan := 1
			if merge.Horizontal.Present && merge.Horizontal.Start && merge.Horizontal.Span > 1 {
				hSpan = merge.Horizontal.Span
			}
			for k := 0; k < hSpan; k++ {
				h.vMergeTrack[colIdx+k] = vSpan
			}
			h.logger.Debugf("renderRowCell: Tracking rowspan=%d for cols %d-%d", vSpan, colIdx, colIdx+hSpan-1)
		}
	}

	if style := getHTMLStyle(cellCtx.Align); style != tw.Empty {
		attrBuilder.WriteString(style)
	}
	attributes = attrBuilder.String()
	return
}

func getHTMLStyle(align tw.Align) string {
	styleContent := tw.Empty
	switch align {
	case tw.AlignRight:
		styleContent = "text-align: right;"
	case tw.AlignCenter:
		styleContent = "text-align: center;"
	case tw.AlignLeft:
		styleContent = "text-align: left;"
	}
	if styleContent != tw.Empty {
		return fmt.Sprintf(` style="%s"`, styleContent)
	}
	return tw.Empty
}
