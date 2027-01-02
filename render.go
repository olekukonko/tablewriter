package tablewriter

import (
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/olekukonko/errors"
	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwarp"
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func (t *Table) appendPreparedCell(result [][]string, finalLinesForCell []string, colIdx, effectiveNumCols int) [][]string {
	for len(result) < len(finalLinesForCell) {
		newRow := make([]string, effectiveNumCols)
		for j := range newRow {
			newRow[j] = tw.Empty
		}
		result = append(result, newRow)
	}

	for j := 0; j < len(result); j++ {
		cellLineContent := tw.Empty
		if j < len(finalLinesForCell) {
			cellLineContent = finalLinesForCell[j]
		}
		if colIdx < len(result[j]) {
			result[j][colIdx] = cellLineContent
		} else {
			t.logger.Warnf("prepareContent: Column index %d out of bounds (%d) during result matrix population. EffectiveNumCols: %d. This indicates a logic error.",
				colIdx, len(result[j]), effectiveNumCols)
		}
	}
	return result
}

// determineLocation determines the boundary location for a line.
// Parameters include lineIdx, totalLines, hasTopPad, and hasBottomPad.
// Returns a tw.Location indicating First, Middle, or End.
func (t *Table) determineLocation(lineIdx, totalLines int, hasTopPad, hasBottomPad bool) tw.Location {
	if lineIdx == 0 && !hasTopPad {
		return tw.LocationFirst
	}
	if lineIdx == totalLines-1 && !hasBottomPad {
		return tw.LocationEnd
	}
	return tw.LocationMiddle
}

// footerBottomPaddingCells builds the footer bottom padding cells shared by
// batch and streaming renderers.
func (t *Table) footerBottomPaddingCells(widths tw.Mapper[int, int], merges map[int]tw.MergeState, numCols int) ([]string, []string) {
	paddingLineContent := make([]string, numCols)
	formattedPaddingCells := make([]string, numCols)
	for j := 0; j < numCols; j++ {
		colWd := widths.Get(j)
		mergeState := tw.MergeState{}
		if merges != nil {
			if state, ok := merges[j]; ok {
				mergeState = state
			}
		}
		if mergeState.Horizontal.Present && !mergeState.Horizontal.Start {
			paddingLineContent[j] = ""
			formattedPaddingCells[j] = ""
			continue
		}
		padChar := " "
		if j < len(t.config.Footer.Padding.PerColumn) && t.config.Footer.Padding.PerColumn[j].Bottom != tw.Empty {
			padChar = t.config.Footer.Padding.PerColumn[j].Bottom
		} else if t.config.Footer.Padding.Global.Bottom != tw.Empty {
			padChar = t.config.Footer.Padding.Global.Bottom
		}
		paddingLineContent[j] = padChar
		padWidth := max(twwidth.Width(padChar), 1)
		repeatCount := 0
		if colWd > 0 && padWidth > 0 {
			repeatCount = colWd / padWidth
		}
		if colWd > 0 && repeatCount < 1 && padChar != " " {
			repeatCount = 1
		}
		if colWd == 0 {
			repeatCount = 0
		}
		rawPaddingContent := strings.Repeat(padChar, repeatCount)
		currentWd := twwidth.Width(rawPaddingContent)
		if currentWd < colWd {
			rawPaddingContent += strings.Repeat(" ", colWd-currentWd)
		}
		if currentWd > colWd && colWd > 0 {
			rawPaddingContent = twwidth.Truncate(rawPaddingContent, colWd)
		}
		if colWd == 0 {
			rawPaddingContent = ""
		}
		formattedPaddingCells[j] = rawPaddingContent
	}

	return paddingLineContent, formattedPaddingCells
}

// prepareContent processes cell content with formatting and wrapping.
// Parameters include cells to process and config for formatting rules.
// Returns a slice of string slices representing processed lines.
func (t *Table) prepareContent(cells []string, config tw.CellConfig, resolvedWidths tw.Mapper[int, int]) [][]string {
	result, _ := t.prepareContentLines(cells, config, resolvedWidths)
	return result
}

// prepareContentLines is prepareContent that also returns how many lines each cell has
// before shorter cells are filled up with empty lines.
func (t *Table) prepareContentLines(cells []string, config tw.CellConfig, resolvedWidths tw.Mapper[int, int]) ([][]string, []int) {
	isStreaming := t.config.Stream.Enable && t.hasPrinted
	t.logger.Call(func(l *ll.Logger) {
		l.Debugf("prepareContent: Processing cells=%v (streaming: %v)", cells, isStreaming)
	})
	initialInputCellCount := len(cells)
	result := make([][]string, 0)

	effectiveNumCols := initialInputCellCount
	if isStreaming {
		if t.streamNumCols > 0 {
			effectiveNumCols = t.streamNumCols
			t.logger.Debugf("prepareContent: Streaming mode, using fixed streamNumCols: %d", effectiveNumCols)
			if len(cells) != effectiveNumCols {
				t.logger.Warnf("prepareContent: Streaming mode, input cell count (%d) does not match streamNumCols (%d). Input cells will be padded/truncated.", len(cells), effectiveNumCols)
				cells = fitCells(cells, effectiveNumCols)
			}
		} else {
			t.logger.Warnf("prepareContent: Streaming mode enabled but streamNumCols is 0. Using input cell count %d. Stream widths may not be available.", effectiveNumCols)
		}
	}

	lineCounts := make([]int, effectiveNumCols)
	for i := 0; i < effectiveNumCols; i++ {
		cellContent := ""
		if i < len(cells) {
			cellContent = cells[i]
		} else {
			cellContent = tw.Empty
		}

		cellContent = t.Trimmer(cellContent)

		// Treat Windows line endings as plain newlines so no "\r" reaches the output
		cellContent = tw.NormalizeNewLines(cellContent)

		if strings.Contains(cellContent, twwidth.TabString.String()) {
			// Get the detected width from the singleton
			width := twwidth.TabWidth()
			spaces := strings.Repeat(tw.Space, width)
			cellContent = strings.ReplaceAll(cellContent, twwidth.TabString.String(), spaces)
		}

		colPad := resolveCellPadding(config.Padding, i)

		padLeftWidth := twwidth.Width(colPad.Left)
		padRightWidth := twwidth.Width(colPad.Right)

		effectiveContentMaxWidth := t.calculateContentMaxWidth(i, config, padLeftWidth, padRightWidth, resolvedWidths)

		if config.Formatting.AutoFormat.Enabled() {
			cellContent = tw.FormatHeaderCell(cellContent)
		}

		finalLinesForCell := t.wrapCellLines(cellContent, config, effectiveContentMaxWidth)

		lineCounts[i] = len(finalLinesForCell)
		result = t.appendPreparedCell(result, finalLinesForCell, i, effectiveNumCols)
	}

	t.logger.Debugf("prepareContent: Content prepared, result %d lines.", len(result))
	return result, lineCounts
}

// prepareContexts initializes rendering and merge contexts.
// No parameters are required.
// Returns renderContext, mergeContext, and an error if initialization fails.
func (t *Table) prepareContexts() (*renderContext, *mergeContext, error) {
	numOriginalCols := t.maxColumns()
	t.logger.Debugf("prepareContexts: Original number of columns: %d", numOriginalCols)

	ctx := &renderContext{
		table:    t,
		renderer: t.renderer,
		cfg:      t.renderer.Config(),
		numCols:  numOriginalCols,
		widths: map[tw.Position]tw.Mapper[int, int]{
			tw.Header: tw.NewMapper[int, int](),
			tw.Row:    tw.NewMapper[int, int](),
			tw.Footer: tw.NewMapper[int, int](),
		},
		logger: t.logger,
	}

	// Process raw rows into visual, multi-line rows (First Pass without final constraints)
	processedRowLines := make([][][]string, len(t.rows))
	ctx.rowLineCounts = make([][]int, len(t.rows))
	for i, rawRow := range t.rows {
		processedRowLines[i], ctx.rowLineCounts[i] = t.prepareContentLines(rawRow, t.config.Row, nil)
	}
	ctx.rowLines = processedRowLines

	if len(t.rawHeaders) > 0 {
		ctx.headerLines = t.prepareContent(t.rawHeaders, t.config.Header, nil)
	} else {
		ctx.headerLines = nil
	}

	if len(t.rawFooters) > 0 {
		ctx.footerLines, ctx.footerCounts = t.prepareContentLines(t.rawFooters, t.config.Footer, nil)
	} else {
		ctx.footerLines = nil
	}

	ctx.emptyColumns = t.getEmptyColumnInfo(ctx.rowLines, numOriginalCols)

	mctx := &mergeContext{
		headerMerges: make(map[int]tw.MergeState),
		rowMerges:    make([]map[int]tw.MergeState, len(ctx.rowLines)),
		footerMerges: make(map[int]tw.MergeState),
	}
	for i := range mctx.rowMerges {
		mctx.rowMerges[i] = make(map[int]tw.MergeState)
	}

	if err := t.calculateAndNormalizeWidths(ctx); err != nil {
		t.logger.Debugf("Error during initial width calculation: %v", err)
		return nil, nil, err
	}
	t.logger.Debugf("Initial normalized widths (before hiding): H=%v, R=%v, F=%v",
		ctx.widths[tw.Header], ctx.widths[tw.Row], ctx.widths[tw.Footer])

	// ONLY run Pass 2 if a global width constraint is active, which means calculateAndNormalizeWidths
	// might have dynamically scaled columns down. If not active, the Pass 1 prepared content is perfectly sized.
	globalLimitActive := t.effectiveMaxWidth() > 0

	if globalLimitActive {
		if len(t.rawHeaders) > 0 {
			reWrappedHeader := t.prepareContent(t.rawHeaders, t.config.Header, ctx.widths[tw.Header])
			ctx.headerLines, mctx.headerMerges = t.prepareWithMerges(reWrappedHeader, t.config.Header, tw.Header)
			t.headers = ctx.headerLines
		} else {
			t.headers = nil
		}

		// Re-process row lines for merges now that widths are fully known
		processedRowLinesWithMerges := make([][][]string, len(t.rows))
		for i, rawRow := range t.rows {
			if mctx.rowMerges[i] == nil {
				mctx.rowMerges[i] = make(map[int]tw.MergeState)
			}
			reWrappedRow, lineCounts := t.prepareContentLines(rawRow, t.config.Row, ctx.widths[tw.Row])
			ctx.rowLineCounts[i] = lineCounts
			processedRowLinesWithMerges[i], mctx.rowMerges[i] = t.prepareWithMerges(reWrappedRow, t.config.Row, tw.Row)
		}
		ctx.rowLines = processedRowLinesWithMerges
	} else {
		// Use Pass 1 contents and just compute merges
		if len(t.rawHeaders) > 0 {
			ctx.headerLines, mctx.headerMerges = t.prepareWithMerges(ctx.headerLines, t.config.Header, tw.Header)
			t.headers = ctx.headerLines
		} else {
			t.headers = nil
		}

		processedRowLinesWithMerges := make([][][]string, len(t.rows))
		for i := range ctx.rowLines {
			if mctx.rowMerges[i] == nil {
				mctx.rowMerges[i] = make(map[int]tw.MergeState)
			}
			processedRowLinesWithMerges[i], mctx.rowMerges[i] = t.prepareWithMerges(ctx.rowLines[i], t.config.Row, tw.Row)
		}
		ctx.rowLines = processedRowLinesWithMerges
	}

	t.applyHorizontalMerges(tw.Header, ctx, mctx.headerMerges)

	mergeMode := effectiveMergeMode(t.config.Row)

	if mergeMode&tw.MergeVertical != 0 {
		t.applyVerticalMerges(ctx, mctx)
	}
	if mergeMode&tw.MergeHierarchical != 0 {
		t.applyHierarchicalMerges(ctx, mctx)
	}

	t.prepareFooter(ctx, mctx)
	t.logger.Debugf("Footer prepared. Widths before hiding: H=%v, R=%v, F=%v",
		ctx.widths[tw.Header], ctx.widths[tw.Row], ctx.widths[tw.Footer])

	if t.config.Behavior.AutoHide.Enabled() {
		t.logger.Debugf("Applying AutoHide: Adjusting widths for empty columns.")
		if ctx.emptyColumns == nil {
			t.logger.Debugf("Warning: ctx.emptyColumns is nil during width adjustment.")
		} else if len(ctx.emptyColumns) != ctx.numCols {
			t.logger.Debugf("Warning: Length mismatch between emptyColumns (%d) and numCols (%d). Skipping adjustment.", len(ctx.emptyColumns), ctx.numCols)
		} else {
			t.hideEmptyColumns(ctx, mctx)
			t.logger.Debugf("Widths after AutoHide adjustment: H=%v, R=%v, F=%v",
				ctx.widths[tw.Header], ctx.widths[tw.Row], ctx.widths[tw.Footer])
		}
	} else {
		t.logger.Debugf("AutoHide is disabled, skipping width adjustment.")
	}
	t.logger.Debugf("prepareContexts completed all stages.")
	return ctx, mctx, nil
}

// processVariadic handles the common logic for processing variadic arguments
// that could be either individual elements or a slice of elements
func (t *Table) processVariadic(elements []any) []any {
	if len(elements) == 1 {
		switch v := elements[0].(type) {
		case []string:
			t.logger.Debugf("Detected single []string argument. Unpacking it (fast path).")
			out := make([]any, len(v))
			for i := range v {
				out[i] = v[i]
			}
			return out

		case []interface{}:
			t.logger.Debugf("Detected single []interface{} argument. Unpacking it (fast path).")
			out := make([]any, len(v))
			copy(out, v)
			return out
		}
		if out, ok := unpackCells(elements[0]); ok {
			t.logger.Debugf("Detected single %T argument. Unpacking it.", elements[0])
			return out
		}
	}

	t.logger.Debugf("Input has multiple elements or single non-slice. Using variadic elements as-is.")
	return elements
}

// unpackCells returns the elements of a slice or array as separate cells, so
// that Header and Footer read []int, []float64, an array or a named slice type
// the way Append does. A value that formats itself and a byte slice, which is
// text, stay one cell.
func unpackCells(value any) ([]any, bool) {
	switch value.(type) {
	case nil, []byte, tw.Formatter, fmt.Stringer:
		return nil, false
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	// The []byte case above does not match named types such as sql.RawBytes,
	// but they hold text just the same, so they stay one cell instead of
	// becoming one cell per byte.
	if rv.Kind() == reflect.Slice && rv.Type().Elem() == reflect.TypeFor[byte]() {
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

// render generates the table output using the configured renderer.
// No parameters are required.
// Returns an error if rendering fails in any section.
func (t *Table) render() error {
	t.ensureInitialized()

	// Header and Footer drop their content while the section is hidden. A
	// section that was hidden only after its content was set is left out here
	// instead, and comes back if it is shown again.
	if t.config.Behavior.Header.Hide.Enabled() && len(t.rawHeaders) > 0 {
		hiddenHeaders := t.rawHeaders
		t.rawHeaders = nil
		defer func() { t.rawHeaders = hiddenHeaders }()
	}
	if t.config.Behavior.Footer.Hide.Enabled() && len(t.rawFooters) > 0 {
		hiddenFooters := t.rawFooters
		t.rawFooters = nil
		defer func() { t.rawFooters = hiddenFooters }()
	}

	// Save the original writer and schedule its restoration upon function exit.
	// This guarantees the table's writer is restored even if errors occur.
	originalWriter := t.writer
	output := &renderOutput{writer: originalWriter}
	t.writer = output
	defer func() {
		t.writer = originalWriter
	}()

	// Keep the entire MultiWriter inside renderOutput so failures from
	// counters are recorded just like failures from the destination.
	if len(t.counters) > 0 {
		allWriters := []io.Writer{originalWriter}
		for _, c := range t.counters {
			allWriters = append(allWriters, c)
		}
		output.writer = io.MultiWriter(allWriters...)
	}

	if t.config.Stream.Enable {
		t.logger.Warn("Render() called in streaming mode. Use Start/Append/Close methods instead.")
		return errors.New("render called in streaming mode; use Start/Append/Close")
	}

	// Calculate and cache the column count for this specific batch render pass.
	t.batchRenderNumCols = t.maxColumns()
	t.isBatchRenderNumColsSet = true
	defer func() {
		t.isBatchRenderNumColsSet = false
		t.logger.Debugf("Render(): Cleared isBatchRenderNumColsSet to false (batchRenderNumCols was %d).", t.batchRenderNumCols)
	}()

	hasCaption := t.caption.Text != "" && t.caption.Spot != tw.SpotNone
	isTopOrBottomCaption := hasCaption &&
		(t.caption.Spot >= tw.SpotTopLeft && t.caption.Spot <= tw.SpotBottomRight)

	// HTML has an element for the caption, inside the table. Let such a renderer
	// write it instead of printing plain text above or below the output.
	captionRenderer, rendersCaption := t.renderer.(interface{ WriteCaption(tw.Caption) error })
	rendersCaption = rendersCaption && isTopOrBottomCaption
	if rendersCaption {
		isTopOrBottomCaption = false
	}

	var tableStringBuffer *strings.Builder
	finalWriter := t.writer
	targetWriter := finalWriter

	// If a caption is present, the main table content must be rendered to an
	// in-memory buffer first to calculate its final width.
	if isTopOrBottomCaption {
		tableStringBuffer = &strings.Builder{}
		targetWriter = tableStringBuffer
		t.logger.Debugf("Top/Bottom caption detected. Rendering table core to buffer first.")
	} else {
		t.logger.Debugf("No caption detected. Rendering table core directly to writer.")
	}

	// Point the table's writer to the target (either the final destination or the buffer).
	t.writer = targetWriter
	ctx, mctx, err := t.prepareContexts()
	if err != nil {
		t.logger.Errorf("prepareContexts failed: %v", err)
		return errors.Newf("failed to prepare table contexts").Wrap(err)
	}

	if err := ctx.renderer.Start(t.writer); err != nil {
		t.logger.Errorf("Renderer Start() error: %v", err)
		return errors.Newf("renderer start failed").Wrap(err)
	}

	if rendersCaption {
		if err := captionRenderer.WriteCaption(t.caption); err != nil {
			t.logger.Errorf("Renderer WriteCaption() error: %v", err)
			return errors.Newf("failed to render caption").Wrap(err)
		}
	}

	// A zero width can also come from WithColumnWidths. Let renderers that
	// distinguish the two cases use the actual AutoHide decision.
	if t.config.Behavior.AutoHide.Enabled() && len(ctx.emptyColumns) == ctx.numCols {
		if r, ok := ctx.renderer.(interface{ SetAutoHiddenColumns([]bool) }); ok {
			r.SetAutoHiddenColumns(ctx.emptyColumns)
		}
	}

	renderError := false
	var firstRenderErr error
	renderFuncs := []func(*renderContext, *mergeContext) error{
		t.renderHeader,
		t.renderRow,
		t.renderFooter,
	}
	for i, renderFn := range renderFuncs {
		sectionName := []string{"Header", "Row", "Footer"}[i]
		if renderErr := renderFn(ctx, mctx); renderErr != nil {
			t.logger.Errorf("Renderer section error (%s): %v", sectionName, renderErr)
			if !renderError {
				firstRenderErr = errors.Newf("failed to render %s section", sectionName).Wrap(renderErr)
			}
			renderError = true
			break
		}
	}

	if !renderError && output.err != nil {
		firstRenderErr = errors.Newf("failed to write table output").Wrap(output.err)
		renderError = true
	}

	if closeErr := ctx.renderer.Close(); closeErr != nil {
		t.logger.Errorf("Renderer Close() error: %v", closeErr)
		if !renderError {
			firstRenderErr = errors.Newf("renderer close failed").Wrap(closeErr)
		}
		renderError = true
	}

	// Restore the output writer for the caption-handling logic.
	// This is necessary because the caption must be written to the final
	// destination, not the temporary buffer used for the table body.
	t.writer = finalWriter

	if renderError {
		return firstRenderErr
	}

	// Caption Handling & Final Output
	if isTopOrBottomCaption {
		renderedTableContent := tableStringBuffer.String()
		t.logger.Debugf("[Render] Table core buffer length: %d", len(renderedTableContent))

		// Handle edge case where table is empty but should have borders.
		shouldHaveBorders := t.renderer != nil && (t.renderer.Config().Borders.Top.Enabled() || t.renderer.Config().Borders.Bottom.Enabled())
		if len(renderedTableContent) == 0 && shouldHaveBorders {
			var sb strings.Builder
			if t.renderer.Config().Borders.Top.Enabled() {
				sb.WriteString("+--+")
				sb.WriteString(tw.NewLine)
			}
			if t.renderer.Config().Borders.Bottom.Enabled() {
				sb.WriteString("+--+")
			}
			renderedTableContent = sb.String()
			t.logger.Warnf("[Render] Table buffer was empty despite enabled borders. Manually generated minimal output: %q", renderedTableContent)
		}

		actualTableWidth := 0
		trimmedBuffer := strings.TrimRight(renderedTableContent, "\r\n \t")
		for _, line := range strings.Split(trimmedBuffer, "\n") {
			w := twwidth.Width(line)
			if w > actualTableWidth {
				actualTableWidth = w
			}
		}
		t.logger.Debugf("[Render] Calculated actual table width: %d (from content: %q)", actualTableWidth, renderedTableContent)

		isTopCaption := t.caption.Spot >= tw.SpotTopLeft && t.caption.Spot <= tw.SpotTopRight

		if isTopCaption {
			t.logger.Debugf("[Render] Printing Top Caption.")
			t.printTopBottomCaption(t.writer, actualTableWidth)
		}

		if len(renderedTableContent) > 0 {
			t.logger.Debugf("[Render] Printing table content (length %d) to final writer.", len(renderedTableContent))
			t.writer.Write([]byte(renderedTableContent))
			if !isTopCaption && t.caption.Text != "" && !strings.HasSuffix(renderedTableContent, tw.NewLine) {
				t.writer.Write([]byte(tw.NewLine))
				t.logger.Debugf("[Render] Added trailing newline after table content before bottom caption.")
			}
		} else {
			t.logger.Debugf("[Render] No table content (original buffer or generated) to print.")
		}

		if !isTopCaption {
			t.logger.Debugf("[Render] Calling printTopBottomCaption for Bottom Caption. Width: %d", actualTableWidth)
			t.printTopBottomCaption(t.writer, actualTableWidth)
			t.logger.Debugf("[Render] Returned from printTopBottomCaption for Bottom Caption.")
		}
	}

	if output.err != nil {
		return errors.Newf("failed to write table output").Wrap(output.err)
	}

	t.hasPrinted = true
	t.logger.Info("Render() completed.")
	return nil
}

func (t *Table) renderBetweenRowsSeparator(ctx *renderContext, mctx *mergeContext, hctx *helperContext, f tw.Renderer, colAligns map[int]tw.Align, colPadding map[int]tw.Padding, i int, isLastRow, footerExists bool) {
	cfg := ctx.cfg
	if cfg.Settings.Separators.BetweenRows.Enabled() && !isLastRow {
		ctx.logger.Debug("Rendering between-rows separator after logical row %d", i)
		respCurrent := t.buildCellContexts(ctx, mctx, hctx, colAligns, colPadding)

		var nextCellsForSeparator map[int]tw.CellContext = nil
		nextRowIdx := i + 1
		if nextRowIdx < len(ctx.rowLines) && nextRowIdx < len(mctx.rowMerges) {
			hctxNext := &helperContext{position: tw.Row, rowIdx: nextRowIdx, location: tw.LocationMiddle}
			nextRowActualLines := ctx.rowLines[nextRowIdx]
			nextRowMerges := mctx.rowMerges[nextRowIdx]

			if padChars := topPadding(t.config.Row.Padding, ctx.numCols); padChars != nil {
				hctxNext.lineIdx = -1
				hctxNext.line = t.buildPaddingLine(padChars, ctx.widths[tw.Row], ctx.numCols, nextRowMerges)
			} else if len(nextRowActualLines) > 0 {
				hctxNext.lineIdx = 0
				hctxNext.line = padLine(nextRowActualLines[0], ctx.numCols)
			} else {
				hctxNext.lineIdx = 0
				hctxNext.line = make([]string, ctx.numCols)
			}
			respNext := t.buildCellContexts(ctx, mctx, hctxNext, colAligns, colPadding)
			nextCellsForSeparator = respNext.cells
		} else {
			ctx.logger.Debug("Separator context: No next logical row for separator after row %d.", i)
		}

		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       ctx.widths[tw.Row],
				Current:      respCurrent.cells,
				Previous:     respCurrent.prevCells,
				Next:         nextCellsForSeparator,
				Position:     tw.Row,
				Location:     tw.LocationMiddle,
				ColMaxWidths: t.getColMaxWidths(tw.Row),
			},
			Level:     tw.LevelBody,
			IsSubRow:  false,
			HasFooter: footerExists,
		})
	}
}

// renderFooter renders the table's footer section with borders and padding.
// Parameters ctx and mctx hold rendering and merge state.
// Returns an error if rendering fails.
func (t *Table) renderFooter(ctx *renderContext, mctx *mergeContext) error {
	if !ctx.footerPrepared {
		t.prepareFooter(ctx, mctx)
	}

	f := ctx.renderer
	cfg := ctx.cfg

	hasContent := len(ctx.footerLines) > 0
	topPadChars := topPadding(t.config.Footer.Padding, ctx.numCols)
	hasTopPadding := topPadChars != nil
	hasBottomPaddingConfig := t.config.Footer.Padding.Global.Bottom != tw.Empty || t.hasPerColumnBottomPadding()
	hasAnyFooterElement := hasContent || hasTopPadding || hasBottomPaddingConfig

	if !hasAnyFooterElement {
		hasContentAbove := len(ctx.rowLines) > 0 || len(ctx.headerLines) > 0
		if hasContentAbove && cfg.Borders.Bottom.Enabled() && cfg.Settings.Lines.ShowBottom.Enabled() {
			ctx.logger.Debugf("Footer is empty, rendering table bottom border based on last row/header")
			var lastLineAboveCtx *helperContext
			var lastLineAligns map[int]tw.Align
			var lastLinePadding map[int]tw.Padding

			if len(ctx.rowLines) > 0 {
				lastRowIdx := len(ctx.rowLines) - 1
				lastRowLineIdx := -1
				var lastRowLine []string
				if lastRowIdx >= 0 && len(ctx.rowLines[lastRowIdx]) > 0 {
					lastRowLineIdx = len(ctx.rowLines[lastRowIdx]) - 1
					lastRowLine = padLine(ctx.rowLines[lastRowIdx][lastRowLineIdx], ctx.numCols)
				} else {
					lastRowLine = make([]string, ctx.numCols)
				}
				lastLineAboveCtx = &helperContext{
					position: tw.Row,
					rowIdx:   lastRowIdx,
					lineIdx:  lastRowLineIdx,
					line:     lastRowLine,
					location: tw.LocationEnd,
				}
				lastLineAligns = t.buildAligns(t.config.Row)
				lastLinePadding = t.buildPadding(t.config.Row.Padding)
			} else {
				lastHeaderLineIdx := -1
				var lastHeaderLine []string
				if len(ctx.headerLines) > 0 {
					lastHeaderLineIdx = len(ctx.headerLines) - 1
					lastHeaderLine = padLine(ctx.headerLines[lastHeaderLineIdx], ctx.numCols)
				} else {
					lastHeaderLine = make([]string, ctx.numCols)
				}
				lastLineAboveCtx = &helperContext{
					position: tw.Header,
					rowIdx:   0,
					lineIdx:  lastHeaderLineIdx,
					line:     lastHeaderLine,
					location: tw.LocationEnd,
				}
				lastLineAligns = t.buildAligns(t.config.Header)
				lastLinePadding = t.buildPadding(t.config.Header.Padding)
			}

			resp := t.buildCellContexts(ctx, mctx, lastLineAboveCtx, lastLineAligns, lastLinePadding)
			ctx.logger.Debugf("Bottom border: Using Widths=%v", ctx.widths[tw.Row])
			f.Line(tw.Formatting{
				Row: tw.RowContext{
					Widths:       ctx.widths[tw.Row],
					Current:      resp.cells,
					Previous:     resp.prevCells,
					Position:     lastLineAboveCtx.position,
					Location:     tw.LocationEnd,
					ColMaxWidths: t.getColMaxWidths(tw.Footer),
				},
				Level:    tw.LevelFooter,
				IsSubRow: false,
			})
		} else {
			ctx.logger.Debugf("Footer is empty and no content above or borders disabled, skipping footer render")
		}
		return nil
	}

	ctx.logger.Debugf("Rendering footer section (has elements)")
	hasContentAbove := len(ctx.rowLines) > 0 || len(ctx.headerLines) > 0
	colAligns := t.buildAligns(t.config.Footer)
	colPadding := t.buildPadding(t.config.Footer.Padding)
	hctx := &helperContext{position: tw.Footer}
	// Declare paddingLineContentForContext with a default value
	paddingLineContentForContext := make([]string, ctx.numCols)

	if !hasContentAbove {
		t.renderFooterOnlyTopBorder(ctx, mctx)
	}

	// Without rows, the header line already separates the header from the footer.
	hasHeaderLineAbove := len(ctx.rowLines) == 0 && cfg.Settings.Lines.ShowHeaderLine.Enabled()
	if hasContentAbove && !hasHeaderLineAbove && cfg.Settings.Lines.ShowFooterLine.Enabled() && !hasTopPadding && len(ctx.footerLines) > 0 {
		ctx.logger.Debugf("Rendering footer separator line")
		var lastLineAboveCtx *helperContext
		var lastLineAligns map[int]tw.Align
		var lastLinePadding map[int]tw.Padding
		var lastLinePosition tw.Position

		if len(ctx.rowLines) > 0 {
			lastRowIdx := len(ctx.rowLines) - 1
			lastRowLineIdx := -1
			var lastRowLine []string
			if lastRowIdx >= 0 && len(ctx.rowLines[lastRowIdx]) > 0 {
				lastRowLineIdx = len(ctx.rowLines[lastRowIdx]) - 1
				lastRowLine = padLine(ctx.rowLines[lastRowIdx][lastRowLineIdx], ctx.numCols)
			} else {
				lastRowLine = make([]string, ctx.numCols)
			}
			lastLineAboveCtx = &helperContext{
				position: tw.Row,
				rowIdx:   lastRowIdx,
				lineIdx:  lastRowLineIdx,
				line:     lastRowLine,
				location: tw.LocationMiddle,
			}
			lastLineAligns = t.buildAligns(t.config.Row)
			lastLinePadding = t.buildPadding(t.config.Row.Padding)
			lastLinePosition = tw.Row
		} else {
			lastHeaderLineIdx := -1
			var lastHeaderLine []string
			if len(ctx.headerLines) > 0 {
				lastHeaderLineIdx = len(ctx.headerLines) - 1
				lastHeaderLine = padLine(ctx.headerLines[lastHeaderLineIdx], ctx.numCols)
			} else {
				lastHeaderLine = make([]string, ctx.numCols)
			}
			lastLineAboveCtx = &helperContext{
				position: tw.Header,
				rowIdx:   0,
				lineIdx:  lastHeaderLineIdx,
				line:     lastHeaderLine,
				location: tw.LocationMiddle,
			}
			lastLineAligns = t.buildAligns(t.config.Header)
			lastLinePadding = t.buildPadding(t.config.Header.Padding)
			lastLinePosition = tw.Header
		}

		resp := t.buildCellContexts(ctx, mctx, lastLineAboveCtx, lastLineAligns, lastLinePadding)
		var nextCells map[int]tw.CellContext
		if hasContent {
			nextCells = make(map[int]tw.CellContext)
			for j, cellData := range padLine(ctx.footerLines[0], ctx.numCols) {
				mergeState := tw.MergeState{}
				if mctx.footerMerges != nil {
					mergeState = mctx.footerMerges[j]
				}
				nextCells[j] = tw.CellContext{Data: cellData, Merge: mergeState, Width: ctx.widths[tw.Footer].Get(j)}
			}
		}
		ctx.logger.Debugf("Footer separator: Using Widths=%v", ctx.widths[tw.Row])
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       ctx.widths[tw.Row],
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Next:         nextCells,
				Position:     lastLinePosition,
				Location:     tw.LocationMiddle,
				ColMaxWidths: t.getColMaxWidths(tw.Footer),
			},
			Level:     tw.LevelFooter,
			IsSubRow:  false,
			HasFooter: true,
		})
	}

	if hasTopPadding {
		hctx.rowIdx = 0
		hctx.lineIdx = -1
		if !hasContentAbove || !cfg.Settings.Lines.ShowFooterLine.Enabled() {
			hctx.location = tw.LocationFirst
		} else {
			hctx.location = tw.LocationMiddle
		}
		hctx.line = t.buildPaddingLine(topPadChars, ctx.widths[tw.Footer], ctx.numCols, mctx.footerMerges)
		ctx.logger.Debugf("Calling renderPadding for Footer Top Padding line: %v (loc: %v)", hctx.line, hctx.location)
		t.renderPadding(ctx, mctx, hctx)
	}

	lastRenderedLineIdx := -2
	if hasTopPadding {
		lastRenderedLineIdx = -1
	}
	for i, line := range ctx.footerLines {
		hctx.rowIdx = 0
		hctx.lineIdx = i
		hctx.line = padLine(line, ctx.numCols)
		isFirstContentLine := i == 0
		isLastContentLine := i == len(ctx.footerLines)-1
		if isFirstContentLine && !hasTopPadding && (!hasContentAbove || !cfg.Settings.Lines.ShowFooterLine.Enabled()) {
			hctx.location = tw.LocationFirst
		} else if isLastContentLine && !hasBottomPaddingConfig {
			hctx.location = tw.LocationEnd
		} else {
			hctx.location = tw.LocationMiddle
		}
		ctx.logger.Debugf("Rendering footer content line %d with location %v", i, hctx.location)
		invokeCellCallbacks(t.config.Footer.Callbacks, ctx.numCols)
		t.renderLine(ctx, mctx, hctx, colAligns, colPadding)
		lastRenderedLineIdx = i
	}

	if hasBottomPaddingConfig {
		var formattedPaddingCells []string
		paddingLineContentForContext, formattedPaddingCells = t.footerBottomPaddingCells(ctx.widths[tw.Footer], mctx.footerMerges, ctx.numCols)
		t.renderFooterBottomPadding(ctx, mctx, f, formattedPaddingCells)
		hctx.rowIdx = 0
		hctx.lineIdx = len(ctx.footerLines)
		hctx.line = paddingLineContentForContext
		hctx.location = tw.LocationEnd
		lastRenderedLineIdx = hctx.lineIdx
	}

	t.renderFooterBottomBorder(ctx, mctx, hctx, f, colAligns, colPadding, lastRenderedLineIdx, paddingLineContentForContext)

	return nil
}

func (t *Table) renderFooterBottomBorder(ctx *renderContext, mctx *mergeContext, hctx *helperContext, f tw.Renderer, colAligns map[int]tw.Align, colPadding map[int]tw.Padding, lastRenderedLineIdx int, paddingLineContentForContext []string) {
	cfg := ctx.cfg
	if cfg.Borders.Bottom.Enabled() && cfg.Settings.Lines.ShowBottom.Enabled() {
		ctx.logger.Debugf("Rendering final table bottom border")
		if lastRenderedLineIdx == len(ctx.footerLines) {
			hctx.rowIdx = 0
			hctx.lineIdx = lastRenderedLineIdx
			hctx.line = paddingLineContentForContext
			hctx.location = tw.LocationEnd
			ctx.logger.Debugf("Setting border context based on bottom padding line")
		} else if lastRenderedLineIdx >= 0 {
			hctx.rowIdx = 0
			hctx.lineIdx = lastRenderedLineIdx
			hctx.line = padLine(ctx.footerLines[hctx.lineIdx], ctx.numCols)
			hctx.location = tw.LocationEnd
			ctx.logger.Debugf("Setting border context based on last content line idx %d", hctx.lineIdx)
		} else if lastRenderedLineIdx == -1 {
			hctx.rowIdx = 0
			hctx.lineIdx = -1
			hctx.line = paddingLineContentForContext
			hctx.location = tw.LocationEnd
			ctx.logger.Debugf("Setting border context based on top padding line")
		} else {
			hctx.rowIdx = 0
			hctx.lineIdx = -2
			hctx.line = make([]string, ctx.numCols)
			hctx.location = tw.LocationEnd
			ctx.logger.Debugf("Warning: Cannot determine context for bottom border")
		}
		resp := t.buildCellContexts(ctx, mctx, hctx, colAligns, colPadding)
		ctx.logger.Debugf("Bottom border: Using Widths=%v", ctx.widths[tw.Row])
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       ctx.widths[tw.Row],
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Position:     tw.Footer,
				Location:     tw.LocationEnd,
				ColMaxWidths: t.getColMaxWidths(tw.Footer),
			},
			Level:    tw.LevelFooter,
			IsSubRow: false,
		})
	}

}

func (t *Table) renderFooterBottomPadding(ctx *renderContext, mctx *mergeContext, f tw.Renderer, formattedCells []string) {
	cells := t.buildCoreCellContexts(formattedCells, mctx.footerMerges, ctx.widths[tw.Footer], nil, nil, ctx.numCols)
	markFillerCells(cells, nil, -1)
	t.logger.Debugf("Rendering Footer Bottom Padding line through renderer: %v", formattedCells)
	f.Footer([][]string{formattedCells}, tw.Formatting{
		Row: tw.RowContext{
			Widths:       ctx.widths[tw.Footer],
			ColMaxWidths: t.getColMaxWidths(tw.Footer),
			Current:      cells,
			Position:     tw.Footer,
			Location:     tw.LocationEnd,
		},
		Level:            tw.LevelFooter,
		IsSubRow:         true,
		NormalizedWidths: ctx.widths[tw.Row],
	})
}

// renderHeader renders the table's header section with borders and padding.
// Parameters ctx and mctx hold rendering and merge state.
// Returns an error if rendering fails.
func (t *Table) renderHeader(ctx *renderContext, mctx *mergeContext) error {
	if len(ctx.headerLines) == 0 {
		return nil
	}
	ctx.logger.Debug("Rendering header section")

	f := ctx.renderer
	cfg := ctx.cfg
	colAligns := t.buildAligns(t.config.Header)
	colPadding := t.buildPadding(t.config.Header.Padding)
	hctx := &helperContext{position: tw.Header}

	if cfg.Borders.Top.Enabled() && cfg.Settings.Lines.ShowTop.Enabled() {
		ctx.logger.Debug("Rendering table top border")
		nextCells := make(map[int]tw.CellContext)
		if len(ctx.headerLines) > 0 {
			for j, cell := range ctx.headerLines[0] {
				nextCells[j] = tw.CellContext{Data: cell, Merge: mctx.headerMerges[j]}
			}
		}
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:   ctx.widths[tw.Row],
				Next:     nextCells,
				Position: tw.Header,
				Location: tw.LocationFirst,
			},
			Level:    tw.LevelHeader,
			IsSubRow: false,
		})
	}

	topPadChars := topPadding(t.config.Header.Padding, ctx.numCols)
	bottomPadChars := bottomPadding(t.config.Header.Padding, ctx.numCols)
	if topPadChars != nil {
		hctx.location = tw.LocationFirst
		hctx.line = t.buildPaddingLine(topPadChars, ctx.widths[tw.Header], ctx.numCols, mctx.headerMerges)
		t.renderPadding(ctx, mctx, hctx)
	}

	for i, line := range ctx.headerLines {
		hctx.rowIdx = 0
		hctx.lineIdx = i
		hctx.line = padLine(line, ctx.numCols)
		hctx.location = t.determineLocation(i, len(ctx.headerLines), topPadChars != nil, bottomPadChars != nil)

		ctx.logger.Debug("Executing header callbacks for line %d", i)
		invokeCellCallbacks(t.config.Header.Callbacks, ctx.numCols)

		t.renderLine(ctx, mctx, hctx, colAligns, colPadding)
	}

	if bottomPadChars != nil {
		hctx.location = tw.LocationEnd
		hctx.line = t.buildPaddingLine(bottomPadChars, ctx.widths[tw.Header], ctx.numCols, mctx.headerMerges)
		t.renderPadding(ctx, mctx, hctx)
	}

	if cfg.Settings.Lines.ShowHeaderLine.Enabled() && (len(ctx.rowLines) > 0 || len(ctx.footerLines) > 0) {
		ctx.logger.Debug("Rendering header separator line")
		resp := t.buildCellContexts(ctx, mctx, hctx, colAligns, colPadding)

		var nextSectionCells map[int]tw.CellContext
		var nextSectionWidths tw.Mapper[int, int]

		if len(ctx.rowLines) > 0 {
			nextSectionWidths = ctx.widths[tw.Row]
			rowColAligns := t.buildAligns(t.config.Row)
			rowColPadding := t.buildPadding(t.config.Row.Padding)
			firstRowHctx := &helperContext{
				position: tw.Row,
				rowIdx:   0,
				lineIdx:  0,
			}
			if len(ctx.rowLines[0]) > 0 {
				firstRowHctx.line = padLine(ctx.rowLines[0][0], ctx.numCols)
			} else {
				firstRowHctx.line = make([]string, ctx.numCols)
			}
			firstRowResp := t.buildCellContexts(ctx, mctx, firstRowHctx, rowColAligns, rowColPadding)
			nextSectionCells = firstRowResp.cells
		} else if len(ctx.footerLines) > 0 {
			nextSectionWidths = ctx.widths[tw.Row]
			footerColAligns := t.buildAligns(t.config.Footer)
			footerColPadding := t.buildPadding(t.config.Footer.Padding)
			firstFooterHctx := &helperContext{
				position: tw.Footer,
				rowIdx:   0,
				lineIdx:  0,
			}
			if len(ctx.footerLines) > 0 {
				firstFooterHctx.line = padLine(ctx.footerLines[0], ctx.numCols)
			} else {
				firstFooterHctx.line = make([]string, ctx.numCols)
			}
			firstFooterResp := t.buildCellContexts(ctx, mctx, firstFooterHctx, footerColAligns, footerColPadding)
			nextSectionCells = firstFooterResp.cells
		} else {
			nextSectionWidths = ctx.widths[tw.Header]
			nextSectionCells = nil
		}

		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:   nextSectionWidths,
				Current:  resp.cells,
				Previous: resp.prevCells,
				Next:     nextSectionCells,
				Position: tw.Header,
				Location: tw.LocationMiddle,
			},
			Level:    tw.LevelBody,
			IsSubRow: false,
		})
	}
	return nil
}

// renderLine renders a single line with callbacks and normalized widths.
// Parameters include ctx, mctx, hctx, aligns, and padding for rendering.
// Returns an error if rendering fails.
func (t *Table) renderLine(ctx *renderContext, mctx *mergeContext, hctx *helperContext, aligns map[int]tw.Align, padding map[int]tw.Padding) {
	resp := t.buildCellContexts(ctx, mctx, hctx, aligns, padding)
	f := ctx.renderer

	isPaddingLine := false
	switch hctx.position {
	case tw.Header:
		isPaddingLine = hctx.lineIdx == -1 || hctx.lineIdx == len(ctx.headerLines)
	case tw.Footer:
		isPaddingLine = hctx.lineIdx == -1 || hctx.lineIdx == len(ctx.footerLines)
		markFillerCells(resp.cells, ctx.footerCounts, hctx.lineIdx)
	case tw.Row:
		if hctx.rowIdx >= 0 && hctx.rowIdx < len(ctx.rowLines) {
			isPaddingLine = hctx.lineIdx == -1 || hctx.lineIdx == len(ctx.rowLines[hctx.rowIdx])
			markFillerCells(resp.cells, ctx.rowLineCounts[hctx.rowIdx], hctx.lineIdx)
		}
	}

	sectionWidths := ctx.widths[hctx.position]
	normalizedWidths := ctx.widths[tw.Row]

	formatting := tw.Formatting{
		Row: tw.RowContext{
			Widths:       sectionWidths,
			ColMaxWidths: t.getColMaxWidths(hctx.position),
			Current:      resp.cells,
			Previous:     resp.prevCells,
			Next:         resp.nextCells,
			Position:     hctx.position,
			Location:     hctx.location,
		},
		Level:            t.getLevel(hctx.position),
		IsSubRow:         hctx.lineIdx > 0 || isPaddingLine,
		NormalizedWidths: normalizedWidths,
	}

	if hctx.position == tw.Row {
		formatting.HasFooter = len(ctx.footerLines) > 0
	}

	switch hctx.position {
	case tw.Header:
		f.Header([][]string{hctx.line}, formatting)
	case tw.Row:
		f.Row(hctx.line, formatting)
	case tw.Footer:
		f.Footer([][]string{hctx.line}, formatting)
	}
}

// renderPadding renders padding lines for a section.
// Parameters include ctx, mctx, hctx, and padChar for padding content.
// Returns an error if rendering fails.
func (t *Table) renderPadding(ctx *renderContext, mctx *mergeContext, hctx *helperContext) {
	ctx.logger.Debug("Rendering padding line for %s", hctx.position)

	colAligns := t.buildAligns(t.config.Row)
	colPadding := t.buildPadding(t.config.Row.Padding)

	switch hctx.position {
	case tw.Header:
		colAligns = t.buildAligns(t.config.Header)
		colPadding = t.buildPadding(t.config.Header.Padding)
	case tw.Footer:
		colAligns = t.buildAligns(t.config.Footer)
		colPadding = t.buildPadding(t.config.Footer.Padding)
	}

	t.renderLine(ctx, mctx, hctx, colAligns, colPadding)
}

// renderRow renders the table's row section with borders and padding.
// Parameters ctx and mctx hold rendering and merge state.
// Returns an error if rendering fails.
func (t *Table) renderRow(ctx *renderContext, mctx *mergeContext) error {
	if len(ctx.rowLines) == 0 {
		return nil
	}
	ctx.logger.Debugf("Rendering row section (total rows: %d)", len(ctx.rowLines))

	f := ctx.renderer
	colAligns := t.buildAligns(t.config.Row)
	colPadding := t.buildPadding(t.config.Row.Padding)
	hctx := &helperContext{position: tw.Row}

	t.renderRowsTopBorder(ctx, mctx)

	rowTopPadChars := topPadding(t.config.Row.Padding, ctx.numCols)
	rowBottomPadChars := bottomPadding(t.config.Row.Padding, ctx.numCols)
	for i, lines := range ctx.rowLines {
		rowHasTopPadding := rowTopPadChars != nil
		if rowHasTopPadding {
			hctx.rowIdx = i
			hctx.lineIdx = -1
			if i == 0 && len(ctx.headerLines) == 0 {
				hctx.location = tw.LocationFirst
			} else {
				hctx.location = tw.LocationMiddle
			}
			hctx.line = t.buildPaddingLine(rowTopPadChars, ctx.widths[tw.Row], ctx.numCols, mctx.rowMerges[i])
			ctx.logger.Debug("Calling renderPadding for Row Top Padding (row %d): %v (loc: %v)", i, hctx.line, hctx.location)
			t.renderPadding(ctx, mctx, hctx)
		}

		footerExists := t.hasFooterElements()
		rowHasBottomPadding := rowBottomPadChars != nil
		isLastRow := i == len(ctx.rowLines)-1

		for j, visualLineData := range lines {
			hctx.rowIdx = i
			hctx.lineIdx = j
			hctx.line = padLine(visualLineData, ctx.numCols)

			if t.config.Behavior.TrimLine.Enabled() {
				if j > 0 {
					visualLineHasActualContent := false
					for kCellIdx, cellContentInVisualLine := range hctx.line {
						if t.Trimmer(cellContentInVisualLine) != "" {
							visualLineHasActualContent = true
							ctx.logger.Debug("Visual line [%d][%d] has content in cell %d: '%s'. Not skipping.", i, j, kCellIdx, cellContentInVisualLine)
							break
						}
					}

					if !visualLineHasActualContent {
						ctx.logger.Debug("Skipping visual line [%d][%d] as it's entirely blank after trimming. Line: %q", i, j, hctx.line)
						continue
					}
				}
			}

			isFirstRow := i == 0
			isLastLineOfRow := j == len(lines)-1

			if isFirstRow && j == 0 && !rowHasTopPadding && len(ctx.headerLines) == 0 {
				hctx.location = tw.LocationFirst
			} else if isLastRow && isLastLineOfRow && !rowHasBottomPadding && !footerExists {
				hctx.location = tw.LocationEnd
			} else {
				hctx.location = tw.LocationMiddle
			}

			ctx.logger.Call(func(l *ll.Logger) {
				l.Debugf("Rendering row %d line %d with location %v. Content: %q", i, j, hctx.location, hctx.line)
			})
			invokeCellCallbacks(t.config.Row.Callbacks, ctx.numCols)
			t.renderLine(ctx, mctx, hctx, colAligns, colPadding)
		}

		if rowHasBottomPadding {
			hctx.rowIdx = i
			hctx.lineIdx = len(lines)
			if isLastRow && !footerExists {
				hctx.location = tw.LocationEnd
			} else {
				hctx.location = tw.LocationMiddle
			}
			hctx.line = t.buildPaddingLine(rowBottomPadChars, ctx.widths[tw.Row], ctx.numCols, mctx.rowMerges[i])
			ctx.logger.Debug("Calling renderPadding for Row Bottom Padding (row %d): %v (loc: %v)", i, hctx.line, hctx.location)
			t.renderPadding(ctx, mctx, hctx)
		}

		t.renderBetweenRowsSeparator(ctx, mctx, hctx, f, colAligns, colPadding, i, isLastRow, footerExists)

	}
	return nil
}

// renderFooterOnlyTopBorder draws the top border of a table that has a footer
// but neither a header nor rows, which would otherwise start without one.
func (t *Table) renderFooterOnlyTopBorder(ctx *renderContext, mctx *mergeContext) {
	cfg := ctx.cfg
	if !cfg.Borders.Top.Enabled() || !cfg.Settings.Lines.ShowTop.Enabled() {
		return
	}
	ctx.logger.Debug("Rendering table top border (footer only table)")
	nextCells := make(map[int]tw.CellContext)
	if len(ctx.footerLines) > 0 {
		for j, cell := range padLine(ctx.footerLines[0], ctx.numCols) {
			mergeState := tw.MergeState{}
			if mctx.footerMerges != nil {
				mergeState = mctx.footerMerges[j]
			}
			nextCells[j] = tw.CellContext{Data: cell, Merge: mergeState, Width: ctx.widths[tw.Footer].Get(j)}
		}
	}
	ctx.renderer.Line(tw.Formatting{
		Row: tw.RowContext{
			Widths:   ctx.widths[tw.Row],
			Next:     nextCells,
			Position: tw.Footer,
			Location: tw.LocationFirst,
		},
		Level:    tw.LevelHeader,
		IsSubRow: false,
	})
}

func (t *Table) renderRowsTopBorder(ctx *renderContext, mctx *mergeContext) {
	f := ctx.renderer
	cfg := ctx.cfg
	if len(ctx.headerLines) != 0 || !cfg.Borders.Top.Enabled() || !cfg.Settings.Lines.ShowTop.Enabled() {
		return
	}
	ctx.logger.Debug("Rendering table top border (no header)")
	nextCells := make(map[int]tw.CellContext)
	if len(ctx.rowLines) > 0 && len(ctx.rowLines[0]) > 0 && len(mctx.rowMerges) > 0 {
		firstLine := ctx.rowLines[0][0]
		firstMerges := mctx.rowMerges[0]
		for j, cell := range padLine(firstLine, ctx.numCols) {
			mergeState := tw.MergeState{}
			if firstMerges != nil {
				mergeState = firstMerges[j]
			}
			nextCells[j] = tw.CellContext{Data: cell, Merge: mergeState, Width: ctx.widths[tw.Row].Get(j)}
		}
	}
	f.Line(tw.Formatting{
		Row: tw.RowContext{
			Widths:   ctx.widths[tw.Row],
			Next:     nextCells,
			Position: tw.Row,
			Location: tw.LocationFirst,
		},
		Level:    tw.LevelHeader,
		IsSubRow: false,
	})
}

func (t *Table) wrapCellLines(cellContent string, config tw.CellConfig, effectiveContentMaxWidth int) []string {
	lines := strings.Split(cellContent, "\n")
	finalLinesForCell := make([]string, 0)
	autoWrap := config.Formatting.AutoWrap
	// Markdown joins the lines of a cell with a space, so only break between words
	_, joinsLines := t.renderer.(*renderer.Markdown)
	if joinsLines && autoWrap == tw.WrapBreak {
		autoWrap = tw.WrapNormal
	}
	for _, line := range lines {
		if effectiveContentMaxWidth > 0 {
			switch autoWrap {
			case tw.WrapNormal:
				wrap, split := twwarp.WrapStringWithSpaces, twwarp.SplitLongWordsWithSpaces
				if t.config.Behavior.TrimSpace.Enabled() && t.config.Behavior.TrimTab.Enabled() {
					wrap, split = twwarp.WrapString, twwarp.SplitLongWords
				}
				wrapped, limit := wrap(line, effectiveContentMaxWidth)
				if limit > effectiveContentMaxWidth && !joinsLines {
					// A word does not fit in the column, so the wrapper widened its
					// limit and the extra width would be cut off when rendering.
					// Split the long words and wrap again.
					wrapped, _ = wrap(split(line, effectiveContentMaxWidth), effectiveContentMaxWidth)
				}
				finalLinesForCell = append(finalLinesForCell, wrapped...)
			case tw.WrapTruncate:
				if twwidth.Width(line) > effectiveContentMaxWidth {
					ellipsisWidth := twwidth.Width(tw.CharEllipsis)
					if effectiveContentMaxWidth >= ellipsisWidth {
						finalLinesForCell = append(finalLinesForCell, twwidth.Truncate(line, effectiveContentMaxWidth, tw.CharEllipsis))
					} else {
						finalLinesForCell = append(finalLinesForCell, twwidth.Truncate(line, effectiveContentMaxWidth, ""))
					}
				} else {
					finalLinesForCell = append(finalLinesForCell, line)
				}
			case tw.WrapBreak:
				wrapped := make([]string, 0)
				currentLine := line
				breakCharWidth := twwidth.Width(tw.CharBreak)
				for twwidth.Width(currentLine) > effectiveContentMaxWidth {
					targetWidth := max(effectiveContentMaxWidth-breakCharWidth, 0)
					breakPoint := twwidth.BreakPoint(currentLine, max(targetWidth, 1))
					runes := []rune(currentLine)
					wrapped = append(wrapped, string(runes[:breakPoint])+tw.CharBreak)
					currentLine = string(runes[breakPoint:])
				}
				// Keep a blank line, so the lines still match those of the other cells.
				if twwidth.Width(currentLine) > 0 || len(wrapped) == 0 {
					wrapped = append(wrapped, currentLine)
				}
				finalLinesForCell = append(finalLinesForCell, wrapped...)
			default:
				finalLinesForCell = append(finalLinesForCell, line)
			}
		} else {
			finalLinesForCell = append(finalLinesForCell, line)
		}
	}

	// Balance OSC 8 links and SGR sequences across every physical line of the
	// cell, whether the break came from wrapping or from a newline.
	if len(finalLinesForCell) > 1 && strings.Contains(cellContent, "\x1b]8;") {
		twwarp.BalanceWrappedLinks(finalLinesForCell)
	}
	twwarp.BalanceWrappedSGR(finalLinesForCell)
	return finalLinesForCell
}
