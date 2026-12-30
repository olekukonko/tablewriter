package tablewriter

import (
	"io"
	"strings"

	"github.com/olekukonko/errors"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// streamCaptionWriter passes renderer output through to w, printing a top
// caption ahead of the first write and tracking the table width for a bottom one.
type streamCaptionWriter struct {
	t       *Table
	w       io.Writer
	width   int
	written bool
}

func (c *streamCaptionWriter) Write(p []byte) (int, error) {
	for _, line := range strings.Split(string(p), tw.NewLine) {
		c.width = max(c.width, twwidth.Width(line))
	}
	if !c.written {
		c.written = true
		if c.isTop() {
			c.t.printTopBottomCaption(c.w, c.width)
		}
	}
	return c.w.Write(p)
}

func (c *streamCaptionWriter) close() {
	if !c.written || !c.isTop() {
		c.t.printTopBottomCaption(c.w, c.width)
	}
}

func (c *streamCaptionWriter) isTop() bool {
	return c.t.caption.Spot >= tw.SpotTopLeft && c.t.caption.Spot <= tw.SpotTopRight
}

// Close finalizes the table stream.
// It requires the stream to be started (by calling NewStreamTable).
// It calls the renderer's Close method to render final elements (like the bottom border) and close the stream.
func (t *Table) Close() error {
	t.logger.Debug("Close() called. Finalizing stream.")

	// Ensure stream was actually started and enabled
	if !t.config.Stream.Enable || !t.hasPrinted {
		t.logger.Warn("Close() called but streaming not enabled or not started. Ignoring Close() actions.")
		// If renderer has a Close method that should always be called, consider that.
		// For Blueprint, Close is a no-op, so returning early is fine.
		// If we always call renderer.Close(), ensure it's safe if renderer.Start() wasn't called.
		// Let's only call renderer.Close if stream was started.
		if t.hasPrinted && t.renderer != nil { // Check if renderer is not nil for safety
			t.renderer.Close() // Still call renderer's close for cleanup
		}
		t.hasPrinted = false // Reset flag
		return nil
	}

	// A write failure from an earlier stream operation is the first error.
	firstErr := t.streamWriteError()

	// Only nil rows were added, so nothing else sets the column count.
	if len(t.streamHeldRows) > 0 {
		if err := t.ensureStreamWidthsCalculated(t.streamHeldRows[0], t.config.Row); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	// Render stored footer if any
	if len(t.streamFooterLines) > 0 {
		t.logger.Debug("Close(): Rendering stored footer.")
		if err := t.streamRenderFooter(t.streamFooterLines); err != nil {
			t.logger.Errorf("Close(): Failed to render stream footer: %v", err)
			if firstErr == nil {
				firstErr = err
			}
			// Continue to try and close renderer and render bottom border
		}
		if firstErr == nil {
			firstErr = t.streamWriteError()
		}
	}

	// Render the final table bottom border
	t.logger.Debug("Close(): Rendering stream bottom border.")
	if err := t.streamRenderBottomBorder(); err != nil {
		t.logger.Errorf("Close(): Failed to render stream bottom border: %v", err)
		if firstErr == nil {
			firstErr = err
		}
		// Continue to try and close renderer
	}
	if firstErr == nil {
		firstErr = t.streamWriteError()
	}

	// Call the underlying renderer's Close method
	closeErr := t.renderer.Close()
	if closeErr != nil {
		t.logger.Errorf("Renderer.Close() failed: %v", closeErr)
	}
	if firstErr == nil {
		if writeErr := t.streamWriteError(); writeErr != nil {
			firstErr = writeErr
		} else if closeErr != nil {
			firstErr = closeErr
		}
	}

	// Print a bottom caption, or a top one if nothing was written before now.
	if t.streamCaption != nil {
		t.streamCaption.close()
		t.streamCaption = nil
	}
	if firstErr == nil {
		firstErr = t.streamWriteError()
	}

	// Reset streaming state
	t.hasPrinted = false
	t.headerRendered = false
	t.firstRowRendered = false
	t.lastRenderedLineContent = nil
	t.lastRenderedMergeState = nil
	t.lastRenderedPosition = ""
	t.streamFooterLines = nil
	t.streamFooterCounts = nil
	t.streamFooterMerges = nil
	// t.streamWidths should persist if we want to make multiple Start/Close calls on same config?
	// For now, let's assume Start re-evaluates. If widths are from StreamConfig, they'd be reused.
	// If derived, they'd be re-derived. Let's clear for true reset.
	t.streamWidths = tw.NewMapper[int, int]()
	t.streamNumCols = 0
	t.streamOutput = nil

	t.logger.Debug("Stream ended. hasPrinted = false.")
	return firstErr
}

// Start initializes the table stream.
// In this streaming model, renderer.Start() is primarily called in NewStreamTable.
// This method serves as a safeguard or point for adding pre-rendering logic.
// Start initializes the table stream.
// It is the entry point for streaming mode.
// Requires t.config.Stream.Enable to be true.
// Returns an error if streaming is disabled or the renderer does not support streaming,
// or if called multiple times on the same stream.
func (t *Table) Start() error {
	t.ensureInitialized() // Ensures basic setup like loggers

	if !t.config.Stream.Enable {
		// Start() should only be called when streaming is explicitly enabled.
		// Otherwise, the user should call Render() for batch mode.
		t.logger.Warn("Start() called but streaming is disabled. Call Render() instead for batch mode.")
		return errors.New("start() called but streaming is disabled")
	}

	if !t.renderer.Config().Streaming {
		// Check if the configured renderer actually supports streaming.
		t.logger.Error("Configured renderer does not support streaming.")
		return errors.Newf("renderer does not support streaming")
	}

	// t.renderer.Start(t.writer)
	// t.renderer.Logger(t.logger)

	if t.hasPrinted {
		// Prevent calling Start() multiple times on the same stream instance.
		t.logger.Warn("Start() called multiple times for the same table stream. Ignoring subsequent calls.")
		return nil
	}

	t.logger.Debug("Starting table stream.")

	// Initialize/reset streaming state flags and buffers
	t.headerRendered = false
	t.firstRowRendered = false
	t.lastRenderedLineContent = nil
	t.lastRenderedPosition = "" // Reset last rendered position
	t.streamFooterLines = nil   // Reset footer buffer
	t.streamFooterCounts = nil  // Reset footer line counts
	t.streamFooterMerges = nil  // Reset footer merge states
	t.streamNumCols = 0         // Reset derived column count
	t.streamHeldRows = nil      // Reset held nil rows

	// Defer width calculation until the first data (Header, Row, or Footer) arrives
	// so partial Config.Widths.PerColumn maps can combine with derived widths for
	// unconfigured columns and the full column count is known.
	t.streamWidths = tw.NewMapper[int, int]()
	t.streamNumCols = 0

	// Log warnings if incompatible features are enabled in streaming config
	// Vertical/Hierarchical merges require processing all rows together.
	if effectiveMergeMode(t.config.Header)&(tw.MergeVertical|tw.MergeHierarchical) != 0 {
		t.logger.Warnf("Vertical or Hierarchical merge modes enabled on Header config (%d) but are unsupported in streaming mode. Only Horizontal merge will be considered.", effectiveMergeMode(t.config.Header))
	}
	if effectiveMergeMode(t.config.Row)&(tw.MergeVertical|tw.MergeHierarchical) != 0 {
		t.logger.Warnf("Vertical or Hierarchical merge modes enabled on Row config (%d) but are unsupported in streaming mode. Only Horizontal merge will be considered.", effectiveMergeMode(t.config.Row))
	}
	if effectiveMergeMode(t.config.Footer)&(tw.MergeVertical|tw.MergeHierarchical) != 0 {
		t.logger.Warnf("Vertical or Hierarchical merge modes enabled on Footer config (%d) but are unsupported in streaming mode. Only Horizontal merge will be considered.", effectiveMergeMode(t.config.Footer))
	}
	// AutoHide requires processing all row data to find empty columns.
	if t.config.Behavior.AutoHide.Enabled() {
		t.logger.Warn("AutoHide is enabled in config but is ignored in streaming mode.")
	}

	// Call the renderer's start method for the stream.
	// The table width is only known once the renderer writes, so the writer is
	// wrapped to place the caption around the streamed output.
	output := &renderOutput{writer: t.writer}
	// Counters see everything the stream writes, as they do in a batch render.
	if len(t.counters) > 0 {
		allWriters := []io.Writer{t.writer}
		for _, c := range t.counters {
			allWriters = append(allWriters, c)
		}
		output.writer = io.MultiWriter(allWriters...)
	}
	t.streamOutput = output
	t.streamCaption = &streamCaptionWriter{t: t, w: output}
	err := t.renderer.Start(t.streamCaption)
	if err == nil {
		err = t.streamWriteError()
	}
	if err == nil {
		t.hasPrinted = true // Mark as started successfully only if renderer.Start works
		t.logger.Debug("Renderer.Start() succeeded. Table stream initiated.")
	} else {
		// Reset state if renderer.Start fails
		t.hasPrinted = false
		t.headerRendered = false
		t.firstRowRendered = false
		t.lastRenderedLineContent = nil
		t.lastRenderedPosition = ""
		t.streamFooterLines = nil
		t.streamFooterCounts = nil
		t.streamFooterMerges = nil
		t.streamWidths = tw.NewMapper[int, int]() // Clear any widths that might have been set
		t.streamNumCols = 0
		t.streamCaption = nil
		t.streamOutput = nil
		t.logger.Errorf("Renderer.Start() failed: %v. Streaming initialization failed.", err)
	}
	return err
}

func (t *Table) applyStreamGlobalWidthLimit() {
	// Apply Global Constraint (Widths.Global takes precedence over MaxWidth, matching batch mode)
	globalLimit := t.effectiveMaxWidth()
	if globalLimit > 0 && t.streamNumCols > 0 {
		t.logger.Debug("streamCalculateWidths: Applying global stream width constraint %d", globalLimit)
		currentTotalColumnWidthsSum := 0
		t.streamWidths.Each(func(_, w int) {
			currentTotalColumnWidthsSum += w
		})

		// Factor in the actual Outer Borders to the total physical width
		numSeparators := 0
		if t.renderer != nil {
			rCfg := t.renderer.Config()
			if t.streamNumCols > 1 && rCfg.Settings.Separators.BetweenColumns.Enabled() {
				numSeparators += (t.streamNumCols - 1) * twwidth.Width(rCfg.Symbols.Column())
			}
			if rCfg.Borders.Left.Enabled() {
				numSeparators += twwidth.Width(rCfg.Symbols.Column())
			}
			if rCfg.Borders.Right.Enabled() {
				numSeparators += twwidth.Width(rCfg.Symbols.Column())
			}
		} else {
			// Fallback if renderer is not configured yet
			if t.streamNumCols > 1 {
				numSeparators += (t.streamNumCols - 1)
			}
			numSeparators += 2
		}

		totalWidthIncludingSeparators := currentTotalColumnWidthsSum + numSeparators

		if globalLimit < totalWidthIncludingSeparators && totalWidthIncludingSeparators > 0 {
			t.logger.Debug("streamCalculateWidths: Total calculated width (%d incl separators) exceeds global stream width (%d). Shrinking.", totalWidthIncludingSeparators, globalLimit)

			targetSumForColumnWidths := globalLimit - numSeparators
			if targetSumForColumnWidths < t.streamNumCols && t.streamNumCols > 0 { // Ensure at least 1 per column if possible
				targetSumForColumnWidths = t.streamNumCols
			} else if targetSumForColumnWidths < 0 {
				targetSumForColumnWidths = 0
			}

			excess := currentTotalColumnWidthsSum - targetSumForColumnWidths
			for excess > 0 {
				maxW := -1
				for i := 0; i < t.streamNumCols; i++ {
					w := t.streamWidths.Get(i)
					if w > 1 && w > maxW { // min width 1
						maxW = w
					}
				}
				if maxW <= 1 {
					break
				}
				var maxCols []int
				for i := 0; i < t.streamNumCols; i++ {
					if t.streamWidths.Get(i) == maxW {
						maxCols = append(maxCols, i)
					}
				}
				for i := len(maxCols) - 1; i >= 0; i-- {
					colIdx := maxCols[i]
					if excess > 0 {
						t.streamWidths.Set(colIdx, maxW-1)
						excess--
					}
				}
			}
			t.logger.Debug("streamCalculateWidths: Widths after scaling and distribution: %v", t.streamWidths)
		} else {
			t.logger.Debug("streamCalculateWidths: Total calculated width (%d) fits global stream width (%d). No scaling needed.", totalWidthIncludingSeparators, globalLimit)
		}
	}
}

func (t *Table) deriveStreamWidths(sampling []string, config tw.CellConfig) {
	// Use padding and autowrap from the provided config
	paddingForWidthCalc := config.Padding
	autoWrapForWidthCalc := config.Formatting.AutoWrap

	hasPerColumn := t.config.Widths.PerColumn != nil && t.config.Widths.PerColumn.Len() > 0
	needsSample := !hasPerColumn
	if hasPerColumn {
		for i := 0; i < t.streamNumCols; i++ {
			if _, ok := t.config.Widths.PerColumn.OK(i); !ok {
				needsSample = true
				break
			}
		}
	}

	var sampleContentDisplayWidths []int
	if needsSample && len(sampling) > 0 {
		// Run sampling through prepareContent to apply AutoFormat (Title case),
		// trims, and tabs BEFORE calculating the required space.
		processedLines := t.prepareContent(sampling, config, nil)

		// Extract the true formatted display width of the content (without padding)
		sampleContentDisplayWidths = make([]int, t.streamNumCols)
		escaper, escapes := t.renderer.(tw.ContentEscaper)
		for i := 0; i < t.streamNumCols; i++ {
			maxW := 0
			for _, line := range processedLines {
				if i < len(line) {
					content := line[i]
					if escapes {
						content = escaper.EscapeContent(content)
					}
					w := twwidth.Width(content)
					if w > maxW {
						maxW = w
					}
				}
			}
			sampleContentDisplayWidths[i] = maxW
		}
	}

	ellipsisWidthBuffer := 0
	if autoWrapForWidthCalc == tw.WrapTruncate {
		ellipsisWidthBuffer = twwidth.Width(tw.CharEllipsis)
	}
	varianceBuffer := 2 // Your suggested variance
	minTotalColWidth := tw.MinimumColumnWidth

	for i := 0; i < t.streamNumCols; i++ {
		if hasPerColumn {
			if width, ok := t.config.Widths.PerColumn.OK(i); ok {
				if width < 0 {
					width = 0
				}
				t.streamWidths.Set(i, width)
				continue
			}
		}

		colPad := resolveCellPadding(paddingForWidthCalc, i)
		currentPadLWidth := twwidth.Width(colPad.Left)
		currentPadRWidth := twwidth.Width(colPad.Right)
		currentTotalPaddingWidth := currentPadLWidth + currentPadRWidth

		// Extract the true formatted content width
		sampleContentDisplayWidth := 0
		if i < len(sampleContentDisplayWidths) {
			sampleContentDisplayWidth = sampleContentDisplayWidths[i]
		}

		// Start with the target content width logic
		targetContentWidth := sampleContentDisplayWidth
		if autoWrapForWidthCalc == tw.WrapTruncate {
			// If content is short, ensure it's at least wide enough for an ellipsis
			if targetContentWidth < ellipsisWidthBuffer {
				targetContentWidth = ellipsisWidthBuffer
			}
		}
		targetContentWidth += varianceBuffer // Add variance

		// Now calculate the total cell width based on this buffered content target + padding
		calculatedWidth := targetContentWidth + currentTotalPaddingWidth

		// Apply an absolute minimum total column width
		if calculatedWidth > 0 && calculatedWidth < minTotalColWidth {
			t.logger.Debug("streamCalculateWidths: Col %d, InitialCalcW=%d (ContentTarget=%d + Pad=%d) is less than MinTotalW=%d. Adjusting to MinTotalW.",
				i, calculatedWidth, targetContentWidth, currentTotalPaddingWidth, minTotalColWidth)
			calculatedWidth = minTotalColWidth
		} else if calculatedWidth <= 0 && sampleContentDisplayWidth > 0 { // If content exists but calc width is 0
			// Ensure at least min width or content + padding + buffers
			fallbackWidth := sampleContentDisplayWidth + currentTotalPaddingWidth
			if autoWrapForWidthCalc == tw.WrapTruncate {
				fallbackWidth += ellipsisWidthBuffer
			}
			fallbackWidth += varianceBuffer
			calculatedWidth = tw.Max(minTotalColWidth, fallbackWidth)
			if calculatedWidth <= 0 && (currentTotalPaddingWidth+1) > 0 { // last resort if all else is zero
				calculatedWidth = currentTotalPaddingWidth + 1
			} else if calculatedWidth <= 0 {
				calculatedWidth = 1 // absolute last resort
			}

			t.logger.Debug("streamCalculateWidths: Col %d, CalculatedW was <=0 despite content. Adjusted to %d.", i, calculatedWidth)
		} else if calculatedWidth <= 0 && sampleContentDisplayWidth == 0 {
			// Column is truly empty in sample and buffers didn't make it positive, or minTotalColWidth is 0.
			// Keep width 0 (it will be hidden by renderer if all content is empty for this col)
			// Or, if we want empty columns to have a minimum presence (even if just padding):
			// calculatedWidth = currentTotalPaddingWidth // This would make it just wide enough for padding
			// For now, let truly empty sample + no min width result in 0.
			calculatedWidth = 0 // Explicitly set to 0 if it ended up non-positive and no content
		}

		// The sampled section's own maximum still applies: a column must not
		// start out wider than ColMaxWidths allows just because the sample
		// was long. As in batch mode, the per-column value wins over the
		// global one, and both count the padding.
		colMax := 0
		if config.ColMaxWidths.PerColumn != nil {
			if w, ok := config.ColMaxWidths.PerColumn.OK(i); ok && w > 0 {
				colMax = w
			}
		}
		if colMax == 0 && config.ColMaxWidths.Global > 0 {
			colMax = config.ColMaxWidths.Global
		}
		if colMax > 0 && calculatedWidth > colMax {
			t.logger.Debug("streamCalculateWidths: Col %d, CalculatedW=%d exceeds ColMaxWidths %d. Capping.", i, calculatedWidth, colMax)
			calculatedWidth = colMax
		}

		t.streamWidths.Set(i, calculatedWidth)
		t.logger.Debug("streamCalculateWidths: Col %d, SampleContentW=%d, PadW=%d, EllipsisBufIfTruncate=%d, VarianceBuf=%d -> FinalTotalColW=%d",
			i, sampleContentDisplayWidth, currentTotalPaddingWidth, ellipsisWidthBuffer, varianceBuffer, calculatedWidth)
	}
}

func (t *Table) recordStreamLine(resp renderMergeResponse, position tw.Position) {
	t.lastRenderedLineContent = resp.cellsContent
	t.lastRenderedMergeState = make(map[int]tw.MergeState, len(resp.cells))
	for colIdx, cellCtx := range resp.cells {
		t.lastRenderedMergeState[colIdx] = cellCtx.Merge
	}
	t.lastRenderedPosition = position
}

// streamAppendRow processes and renders a single row in streaming mode.
// It calculates/uses fixed stream widths, processes content, renders separators and lines,
// and updates streaming state.
// It assumes Start() has already been called and t.hasPrinted is true.
func (t *Table) streamAppendRow(row interface{}) error {
	t.logger.Debugf("streamAppendRow called with row: %v (type: %T)", row, row)

	if !t.config.Stream.Enable {
		return errors.New("streaming mode is disabled")
	}

	rawCellsSlice, err := t.convertCellsToStrings(row, t.config.Row)
	if err != nil {
		t.logger.Errorf("streamAppendRow: Failed to convert row to strings: %v", err)
		return errors.Newf("failed to convert row to strings").Wrap(err)
	}

	if len(rawCellsSlice) == 0 {
		t.logger.Debug("streamAppendRow: No raw cells after conversion, skipping row rendering.")
		// A held nil row is still the first row to draw and needs the top border.
		if !t.firstRowRendered && len(t.streamHeldRows) == 0 {
			t.firstRowRendered = true
			t.logger.Debug("streamAppendRow: Marked first row rendered (empty content after processing).")
		}
		return nil
	}

	// A nil row has no cells to count, so it must not set the column count of
	// the stream. Hold it until a header, row or footer does.
	if t.streamNumCols == 0 && len(rawCellsSlice) == 1 && isNilValue(row) {
		t.logger.Debug("streamAppendRow: Holding nil row until the column count is known.")
		t.streamHeldRows = append(t.streamHeldRows, rawCellsSlice)
		return nil
	}

	if err := t.ensureStreamWidthsCalculated(rawCellsSlice, t.config.Row); err != nil {
		return errors.New("failed to establish stream column count/widths").Wrap(err)
	}

	// Now, check for column mismatch if a column count has been established.
	if t.streamNumCols > 0 {
		if len(rawCellsSlice) != t.streamNumCols {
			if t.config.Stream.StrictColumns {
				err := errors.Newf("input row column count (%d) does not match established stream column count (%d) and StrictColumns is enabled", len(rawCellsSlice), t.streamNumCols)
				t.logger.Error(err.Error())
				return err
			}
			// If not strict, retain the old lenient behavior (warn and pad/truncate)
			t.logger.Warnf("streamAppendRow: Input row column count (%d) != stream column count (%d). Padding/Truncating (StrictColumns is false).", len(rawCellsSlice), t.streamNumCols)
			rawCellsSlice = fitCells(rawCellsSlice, t.streamNumCols)
		}
	} else if len(rawCellsSlice) > 0 && t.config.Stream.StrictColumns {
		err := errors.Newf("failed to establish stream column count from first data row (%d cells) and StrictColumns is enabled", len(rawCellsSlice))
		t.logger.Error(err.Error())
		return err
	}

	if t.streamNumCols == 0 {
		t.logger.Warn("streamAppendRow: streamNumCols is 0. Cannot render row.")
		return errors.New("cannot render row, column count is zero and could not be determined")
	}

	t.streamRenderRow(rawCellsSlice)
	return nil
}

// streamRenderHeldRows renders the nil rows that were added before the column
// count of the stream was known.
func (t *Table) streamRenderHeldRows() {
	rows := t.streamHeldRows
	t.streamHeldRows = nil
	for _, cells := range rows {
		t.streamRenderRow(fitCells(cells, t.streamNumCols))
	}
}

// streamRenderRow renders the cells of one row, with the border or separator
// line above it. The cells must already match the stream's column count.
func (t *Table) streamRenderRow(rawCellsSlice []string) {
	processedRowLines, lineCounts := t.prepareContentLines(rawCellsSlice, t.config.Row, t.streamWidths)
	processedRowLines, rowMerges := t.prepareWithMerges(processedRowLines, t.config.Row, tw.Row)
	t.logger.Debugf("streamAppendRow: Processed row lines: %d lines", len(processedRowLines))

	f := t.renderer
	cfg := t.renderer.Config()

	if !t.headerRendered && !t.firstRowRendered && t.lastRenderedPosition == "" {
		if cfg.Borders.Top.Enabled() && cfg.Settings.Lines.ShowTop.Enabled() {
			t.logger.Debug("streamAppendRow: Rendering table top border (first element is a row).")
			var nextCellsCtx map[int]tw.CellContext
			if len(processedRowLines) > 0 {
				firstRowLineResp := t.streamBuildCellContexts(
					tw.Row, 0, 0, processedRowLines, rowMerges, t.config.Row,
				)
				nextCellsCtx = firstRowLineResp.cells
			}
			f.Line(tw.Formatting{
				Row: tw.RowContext{
					Widths:       t.streamWidths,
					ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
					Next:         nextCellsCtx,
					Position:     tw.Row,
					Location:     tw.LocationFirst,
				},
				Level:    tw.LevelHeader,
				IsSubRow: false,

				NormalizedWidths: t.streamWidths,
			})
			t.logger.Debug("streamAppendRow: Top border rendered.")
		}
	}

	shouldDrawHeaderRowSeparator := t.headerRendered && !t.firstRowRendered && cfg.Settings.Lines.ShowHeaderLine.Enabled()
	shouldDrawRowRowSeparator := t.firstRowRendered && cfg.Settings.Separators.BetweenRows.Enabled()

	firstCellForLog := ""
	if len(rawCellsSlice) > 0 {
		firstCellForLog = rawCellsSlice[0]
	}
	t.logger.Debugf("streamAppendRow: Separator Pre-Check for row starting with '%s': headerRendered=%v, firstRowRendered=%v, ShowHeaderLine=%v, BetweenRows=%v, lastRenderedPos=%q",
		firstCellForLog, t.headerRendered, t.firstRowRendered, cfg.Settings.Lines.ShowHeaderLine.Enabled(),
		cfg.Settings.Separators.BetweenRows.Enabled(), t.lastRenderedPosition)
	t.logger.Debugf("streamAppendRow: Separator Decision Flags for row starting with '%s': shouldDrawHeaderRowSeparator=%v, shouldDrawRowRowSeparator=%v",
		firstCellForLog, shouldDrawHeaderRowSeparator, shouldDrawRowRowSeparator)

	if (shouldDrawHeaderRowSeparator || shouldDrawRowRowSeparator) && t.lastRenderedPosition != tw.Position("separator") {
		t.logger.Debugf("streamAppendRow: Rendering separator line for row starting with '%s'.", firstCellForLog)
		prevCellsCtx := t.streamRenderedMergeState(t.lastRenderedLineContent, t.lastRenderedMergeState)
		var nextCellsCtx map[int]tw.CellContext
		if len(processedRowLines) > 0 {
			firstRowLineResp := t.streamBuildCellContexts(tw.Row, 0, 0, processedRowLines, rowMerges, t.config.Row)
			nextCellsCtx = firstRowLineResp.cells
		}
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       t.streamWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      prevCellsCtx,
				Previous:     nil,
				Next:         nextCellsCtx,
				Position:     tw.Row,
				Location:     tw.LocationMiddle,
			},
			Level:    tw.LevelBody,
			IsSubRow: false,

			NormalizedWidths: t.streamWidths,
		})
		t.lastRenderedPosition = tw.Position("separator")
		t.lastRenderedLineContent = nil
		t.lastRenderedMergeState = nil
		t.logger.Debug("streamAppendRow: Separator line rendered. Updated lastRenderedPosition to 'separator'.")
	} else {
		details := ""
		if !shouldDrawHeaderRowSeparator && !shouldDrawRowRowSeparator {
			details = "neither header/row nor row/row separator was flagged true"
		} else if t.lastRenderedPosition == tw.Position("separator") {
			details = "lastRenderedPosition is already 'separator'"
		} else {
			details = "an unexpected combination of conditions"
		}
		t.logger.Debugf("streamAppendRow: Separator not drawn for row '%s' because %s.", firstCellForLog, details)
	}

	if len(processedRowLines) == 0 {
		t.logger.Debugf("streamAppendRow: No processed row lines to render for row starting with '%s'.", firstCellForLog)
		if !t.firstRowRendered {
			t.firstRowRendered = true
			t.logger.Debugf("streamAppendRow: Marked first row rendered (empty content after processing).")
		}
		return
	}

	if padChars := topPadding(t.config.Row.Padding, t.streamNumCols); padChars != nil {
		location := tw.LocationMiddle
		if !t.headerRendered && !t.firstRowRendered && t.lastRenderedLineContent == nil {
			location = tw.LocationFirst
		}
		t.streamRenderRowPadding(padChars, rowMerges, processedRowLines, location)
	}

	totalRowLines := len(processedRowLines)
	for i := 0; i < totalRowLines; i++ {
		if t.config.Behavior.TrimLine.Enabled() && i > 0 {
			hasContent := false
			for _, cell := range padLine(processedRowLines[i], t.streamNumCols) {
				if t.Trimmer(cell) != "" {
					hasContent = true
					break
				}
			}
			if !hasContent {
				continue
			}
		}
		resp := t.streamBuildCellContexts(tw.Row, 0, i, processedRowLines, rowMerges, t.config.Row)
		markFillerCells(resp.cells, lineCounts, i)
		t.logger.Debug("streamAppendRow: Rendering row line %d/%d with location %v for row starting with '%s'.", i, totalRowLines, resp.location, firstCellForLog)
		invokeCellCallbacks(t.config.Row.Callbacks, t.streamNumCols)
		f.Row(resp.cellsContent, tw.Formatting{
			Row: tw.RowContext{
				Widths:       t.streamWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Next:         resp.nextCells,
				Position:     tw.Row,
				Location:     resp.location,
			},
			Level:    tw.LevelBody,
			IsSubRow: i > 0,

			NormalizedWidths: t.streamWidths,
			HasFooter:        t.hasStreamFooterElements(),
		})
		t.recordStreamLine(resp, tw.Row)
	}

	if padChars := bottomPadding(t.config.Row.Padding, t.streamNumCols); padChars != nil {
		t.streamRenderRowPadding(padChars, rowMerges, nil, tw.LocationMiddle)
	}

	if !t.firstRowRendered {
		t.firstRowRendered = true
		t.logger.Debug("streamAppendRow: Marked first row rendered (after processing content).")
	}

	t.logger.Debug("streamAppendRow: Row processing completed for row starting with '%s'.", firstCellForLog)
}

// streamBuildCellContexts creates CellContext objects for a given line in streaming mode.
// Parameters:
// - position: The section being processed (Header, Row, Footer).
// - rowIdx: The row index within its section (always 0 for Header/Footer, row number for Row).
// - lineIdx: The line index within the processed lines for this block.
// - processedLines: All multi-lines for the current row/header/footer block.
// - sectionMerges: Merge states for the section or row (map[int]tw.MergeState).
// - sectionConfig: The CellConfig for this section (Header, Row, Footer).
// Returns a renderMergeResponse with Current, Previous, Next cells, cellsContent, and the determined Location.
func (t *Table) streamBuildCellContexts(
	position tw.Position,
	rowIdx, lineIdx int,
	processedLines [][]string,
	sectionMerges map[int]tw.MergeState,
	sectionConfig tw.CellConfig,
) renderMergeResponse {
	t.logger.Debug("streamBuildCellContexts: Building contexts for position=%s, rowIdx=%d, lineIdx=%d", position, rowIdx, lineIdx)
	resp := renderMergeResponse{
		cells:        make(map[int]tw.CellContext),
		prevCells:    nil,
		nextCells:    nil,
		cellsContent: make([]string, t.streamNumCols),
		location:     tw.LocationMiddle,
	}

	if t.streamWidths == nil || t.streamWidths.Len() == 0 || t.streamNumCols == 0 {
		t.logger.Warn("streamBuildCellContexts: streamWidths is not set or streamNumCols is 0. Returning empty contexts.")
		return resp
	}

	currentLineContent := make([]string, t.streamNumCols)
	if lineIdx >= 0 && lineIdx < len(processedLines) {
		currentLineContent = padLine(processedLines[lineIdx], t.streamNumCols)
	} else {
		t.logger.Warnf("streamBuildCellContexts: lineIdx %d out of bounds for processedLines (len %d) at position %s, rowIdx %d. Using empty line.", lineIdx, len(processedLines), position, rowIdx)
		for j := range currentLineContent {
			currentLineContent[j] = tw.Empty
		}
	}
	resp.cellsContent = currentLineContent

	colAligns := t.buildAligns(sectionConfig)
	colPadding := t.buildPadding(sectionConfig.Padding)
	resp.cells = t.buildCoreCellContexts(currentLineContent, sectionMerges, t.streamWidths, colAligns, colPadding, t.streamNumCols)

	if t.lastRenderedLineContent != nil && t.lastRenderedPosition.Validate() == nil {
		resp.prevCells = t.streamRenderedMergeState(t.lastRenderedLineContent, t.lastRenderedMergeState)
	}

	totalLinesInBlock := len(processedLines)
	if lineIdx < totalLinesInBlock-1 {
		resp.nextCells = make(map[int]tw.CellContext)
		nextLineContent := padLine(processedLines[lineIdx+1], t.streamNumCols)
		nextCells := t.buildCoreCellContexts(nextLineContent, sectionMerges, t.streamWidths, colAligns, colPadding, t.streamNumCols)
		for j := 0; j < t.streamNumCols; j++ {
			resp.nextCells[j] = nextCells[j]
		}
	}

	isFirstLineOfBlock := (lineIdx == 0)
	if isFirstLineOfBlock && (t.lastRenderedLineContent == nil || t.lastRenderedPosition != position) {
		resp.location = tw.LocationFirst
	}

	t.logger.Debug("streamBuildCellContexts: Position %s, Row %d, Line %d/%d. Location: %v. Prev Pos: %v. Has Prev: %v.",
		position, rowIdx, lineIdx, totalLinesInBlock, resp.location, t.lastRenderedPosition, t.lastRenderedLineContent != nil)
	return resp
}

// streamCalculateWidths determines the fixed column widths for streaming mode.
// It prioritizes widths from Config.Widths.PerColumn, then Config.Widths.Global,
// then derives from the provided sample data lines.
// It populates t.streamWidths and t.streamNumCols if they are currently empty.
// The sampleDataLines should be the *raw* input lines (e.g., []string for Header/Footer, or the first row's []string cells for Row).
// The paddingConfig should be the CellPadding config relevant to the sample data (Header/Row/Footer).
// Returns the determined number of columns.
// This function should only be called when t.streamWidths is currently empty.
func (t *Table) streamCalculateWidths(sampling []string, config tw.CellConfig) int {
	if t.streamWidths != nil && t.streamWidths.Len() > 0 {
		t.logger.Debug("streamCalculateWidths: Called when streaming widths are already set (%d columns). Reusing existing.", t.streamNumCols)
		return t.streamNumCols
	}

	t.logger.Debug("streamCalculateWidths: Calculating streaming widths. Sample data cells: %d. Using section config: %+v", len(sampling), config.Formatting)

	determinedNumCols := len(sampling)
	if t.config.Widths.PerColumn != nil && t.config.Widths.PerColumn.Len() > 0 {
		maxColIdx := -1
		t.config.Widths.PerColumn.Each(func(col, width int) {
			if col > maxColIdx {
				maxColIdx = col
			}
		})
		if maxColIdx+1 > determinedNumCols {
			determinedNumCols = maxColIdx + 1
		}
	}
	if determinedNumCols == 0 {
		t.logger.Debug("streamCalculateWidths: Cannot determine numCols (no PerColumn config, no sample data)")
		t.streamNumCols = 0
		t.streamWidths = tw.NewMapper[int, int]()
		return 0
	}

	t.streamNumCols = determinedNumCols
	t.streamWidths = tw.NewMapper[int, int]()

	t.deriveStreamWidths(sampling, config)

	t.applyStreamGlobalWidthLimit()

	// Final sanitization
	t.streamWidths.Each(func(col, width int) {
		if width < 0 {
			t.streamWidths.Set(col, 0)
		}
	})

	t.logger.Debug("streamCalculateWidths: Final derived stream widths after all adjustments (%d columns): %v", t.streamNumCols, t.streamWidths)
	return t.streamNumCols
}

// streamRenderBottomBorder renders the bottom border of the table in streaming mode.
// It uses the fixed streamWidths and the last rendered content to create the border context.
// It assumes Start() has been called and t.hasPrinted is true.
// Returns an error if rendering fails.
func (t *Table) streamRenderBottomBorder() error {
	if t.streamWidths == nil || t.streamWidths.Len() == 0 {
		t.logger.Debug("streamRenderBottomBorder: No stream widths available, skipping bottom border.")
		return nil
	}

	cfg := t.renderer.Config()
	if !cfg.Borders.Bottom.Enabled() || !cfg.Settings.Lines.ShowBottom.Enabled() {
		t.logger.Debug("streamRenderBottomBorder: Bottom border disabled in config, skipping.")
		return nil
	}

	// The bottom border's "Current" context is the last rendered content line
	currentCells := make(map[int]tw.CellContext)
	if t.lastRenderedLineContent != nil {
		// Use a helper to convert last rendered state to cell contexts
		currentCells = t.streamRenderedMergeState(t.lastRenderedLineContent, t.lastRenderedMergeState)
	} else {
		// No content was ever rendered, but we might still want a bottom border if a top border was drawn.
		// Create empty cell contexts.
		for i := 0; i < t.streamNumCols; i++ {
			currentCells[i] = tw.CellContext{Width: t.streamWidths.Get(i)}
		}
		t.logger.Debug("streamRenderBottomBorder: No previous content line, creating empty context for bottom border.")
	}

	f := t.renderer
	f.Line(tw.Formatting{
		Row: tw.RowContext{
			Widths:       t.streamWidths,
			ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
			Current:      currentCells,           // Context of the line *above* the bottom border
			Previous:     nil,                    // No line before this, relative to the border itself (or use lastRendered's previous?)
			Next:         nil,                    // No line after the bottom border
			Position:     t.lastRenderedPosition, // Position of the content above the border (Row or Footer)
			Location:     tw.LocationEnd,         // This is the absolute end
		},
		Level:    tw.LevelFooter, // Bottom border is LevelFooter
		IsSubRow: false,

		NormalizedWidths: t.streamWidths,
	})
	t.logger.Debug("streamRenderBottomBorder: Bottom border rendered.")
	return nil
}

// streamRenderedMergeState converts the stored last rendered line content
// and its merge states into a map of CellContext, suitable for providing
// context (e.g., "Current" or "Previous") to the renderer.
// It uses the fixed streamWidths.
func (t *Table) streamRenderedMergeState(
	lineContent []string,
	lineMergeStates map[int]tw.MergeState,
) map[int]tw.CellContext {
	if t.streamWidths == nil || t.streamWidths.Len() == 0 || t.streamNumCols == 0 {
		t.logger.Warn("streamRenderedMergeState: streamWidths not set or streamNumCols is 0. Returning empty cell contexts.")
		return make(map[int]tw.CellContext)
	}
	return t.buildCoreCellContexts(
		padLine(lineContent, t.streamNumCols),
		lineMergeStates,
		t.streamWidths,
		nil,
		nil,
		t.streamNumCols,
	)
}

// streamRenderFooter renders the stored footer lines in streaming mode.
// It's called by Close(). It renders the Row/Footer separator line first.
// It assumes Start() has been called and t.hasPrinted is true.
// Returns an error if rendering fails.
func (t *Table) streamRenderFooter(processedFooterLines [][]string) error {
	t.logger.Debug("streamRenderFooter: Rendering %d processed footer lines.", len(processedFooterLines))

	if t.streamWidths == nil || t.streamWidths.Len() == 0 || t.streamNumCols == 0 {
		t.logger.Warn("streamRenderFooter: No stream widths or columns defined. Cannot render footer.")
		return errors.New("cannot render stream footer without defined column widths")
	}

	if len(processedFooterLines) == 0 {
		t.logger.Debug("streamRenderFooter: No footer lines to render.")
		return nil
	}

	f := t.renderer
	cfg := t.renderer.Config()
	footerMerges := t.streamFooterMerges
	footerWidths := t.horizontalMergedWidths(t.streamWidths, footerMerges, t.streamNumCols)
	topPadChars := topPadding(t.config.Footer.Padding, t.streamNumCols)
	hasTopPadding := topPadChars != nil
	hasContentAbove := t.lastRenderedPosition == tw.Row ||
		t.lastRenderedPosition == tw.Header ||
		t.lastRenderedPosition == tw.Position("separator")

	// A footer that is the first thing rendered still starts the table, so it
	// gets the top border that a header or a first row would have drawn.
	if t.lastRenderedPosition == "" && cfg.Borders.Top.Enabled() && cfg.Settings.Lines.ShowTop.Enabled() {
		t.logger.Debug("streamRenderFooter: Rendering table top border (first element is the footer).")
		firstFooterLineResp := t.streamBuildCellContexts(
			tw.Footer, 0, 0, processedFooterLines, t.streamFooterMerges, t.config.Footer,
		)
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       t.streamWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Next:         firstFooterLineResp.cells,
				Position:     tw.Footer,
				Location:     tw.LocationFirst,
			},
			Level:    tw.LevelHeader,
			IsSubRow: false,

			NormalizedWidths: t.streamWidths,
		})
	}

	//  Render Row/Footer or Header/Footer Separator Line
	// This separator is drawn if ShowFooterLine is enabled AND there was content before the footer.
	// The last rendered position (t.lastRenderedPosition) should be Row or Header. A "separator"
	// is the header line of a table without rows, so no second line is drawn below it.
	//
	// A header that no row followed has not drawn its own line yet: that line
	// waits for the first row. It is drawn here instead, whether or not the
	// footer line is enabled, as it is when the table is rendered in one go.
	drawFooterLine := hasContentAbove && t.lastRenderedPosition != tw.Position("separator") && cfg.Settings.Lines.ShowFooterLine.Enabled() && !hasTopPadding
	drawPendingHeaderLine := t.lastRenderedPosition == tw.Header && cfg.Settings.Lines.ShowHeaderLine.Enabled()
	if drawFooterLine || drawPendingHeaderLine {

		t.logger.Debug("streamRenderFooter: Rendering Row/Footer or Header/Footer separator line.")

		// Previous context is the last line rendered before this footer
		prevCells := t.streamRenderedMergeState(t.lastRenderedLineContent, t.lastRenderedMergeState)

		// Next context is the first line of this footer
		var nextCells map[int]tw.CellContext
		if len(processedFooterLines) > 0 {
			firstFooterLineResp := t.streamBuildCellContexts(
				tw.Footer, 0, 0, processedFooterLines, t.streamFooterMerges, t.config.Footer,
			)
			nextCells = firstFooterLineResp.cells
		}

		separatorLevel := tw.LevelFooter // Line before footer section is LevelFooter
		separatorPosition := tw.Footer   // Positioned relative to the footer it precedes
		separatorLocation := tw.LocationMiddle

		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       t.streamWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      prevCells, // Context of line above separator
				Previous:     nil,       // No line before Current in this specific context
				Next:         nextCells, // Context of line below separator (first footer line)
				Position:     separatorPosition,
				Location:     separatorLocation,
			},
			Level:    separatorLevel,
			IsSubRow: false,

			NormalizedWidths: t.streamWidths,
		})
		t.lastRenderedPosition = tw.Position("separator") // Update state
		t.lastRenderedLineContent = nil
		t.lastRenderedMergeState = nil
		t.logger.Debug("streamRenderFooter: Footer separator line rendered.")
	}
	//  End Render Separator Line

	if hasTopPadding {
		location := tw.LocationFirst
		if hasContentAbove && cfg.Settings.Lines.ShowFooterLine.Enabled() {
			location = tw.LocationMiddle
		}
		paddingLine := t.buildPaddingLine(topPadChars, footerWidths, t.streamNumCols, footerMerges)
		resp := t.streamBuildCellContexts(tw.Footer, 0, 0, [][]string{paddingLine}, footerMerges, t.config.Footer)
		resp.location = location
		if len(processedFooterLines) > 0 {
			nextResp := t.streamBuildCellContexts(tw.Footer, 0, 0, processedFooterLines, footerMerges, t.config.Footer)
			resp.nextCells = nextResp.cells
		}
		markFillerCells(resp.cells, nil, -1)
		t.logger.Debug("streamRenderFooter: Rendering footer top padding line: %v (loc: %v)", paddingLine, location)
		f.Footer([][]string{paddingLine}, tw.Formatting{
			Row: tw.RowContext{
				Widths:       footerWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Next:         resp.nextCells,
				Position:     tw.Footer,
				Location:     resp.location,
			},
			Level:    tw.LevelFooter,
			IsSubRow: true,

			NormalizedWidths: t.streamWidths,
		})
		t.recordStreamLine(resp, tw.Footer)
	}

	totalFooterLines := len(processedFooterLines)
	for i := 0; i < totalFooterLines; i++ {
		resp := t.streamBuildCellContexts(
			tw.Footer,
			0, // Row index within Footer (always 0)
			i, // Line index
			processedFooterLines,
			footerMerges, // Pass footer-specific merges if calculated and stored
			t.config.Footer,
		)
		markFillerCells(resp.cells, t.streamFooterCounts, i)

		// Special Location logic for the *very last line* of the table if this footer line is it.
		// This is complex because bottom border might follow.
		// Let streamBuildCellContexts handle LocationFirst/Middle for now.
		// streamRenderBottomBorder will handle the final LocationEnd for its line.
		// If this footer line is the last content and no bottom border, *it* should be LocationEnd.

		// If this is the last line of the last content block (footer), and no bottom border will be drawn,
		// its Location should be End.
		isLastLineOfTableContent := (i == totalFooterLines-1) &&
			(!cfg.Borders.Bottom.Enabled() || !cfg.Settings.Lines.ShowBottom.Enabled())
		if isLastLineOfTableContent {
			resp.location = tw.LocationEnd
			t.logger.Debug("streamRenderFooter: Setting LocationEnd for last footer line as no bottom border will follow.")
		}

		invokeCellCallbacks(t.config.Footer.Callbacks, t.streamNumCols)
		f.Footer([][]string{resp.cellsContent}, tw.Formatting{
			Row: tw.RowContext{
				Widths:       footerWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Next:         resp.nextCells, // Next is nil if last line of footer block
				Position:     tw.Footer,
				Location:     resp.location,
			},
			Level:    tw.LevelFooter,
			IsSubRow: (i > 0),

			NormalizedWidths: t.streamWidths,
		})

		t.recordStreamLine(resp, tw.Footer)
	}

	if t.config.Footer.Padding.Global.Bottom != tw.Empty || t.hasPerColumnBottomPadding() {
		contextCells, formattedPaddingCells := t.footerBottomPaddingCells(footerWidths, footerMerges, t.streamNumCols)
		paddingCells := t.buildCoreCellContexts(formattedPaddingCells, footerMerges, footerWidths, nil, nil, t.streamNumCols)
		markFillerCells(paddingCells, nil, -1)
		t.renderer.Footer([][]string{formattedPaddingCells}, tw.Formatting{
			Row: tw.RowContext{
				Widths:       footerWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      paddingCells,
				Position:     tw.Footer,
				Location:     tw.LocationEnd,
			},
			Level:            tw.LevelFooter,
			IsSubRow:         true,
			NormalizedWidths: t.streamWidths,
		})
		mergeStates := tw.NewMapper[int, tw.MergeState]()
		for colIdx, state := range footerMerges {
			mergeStates[colIdx] = state
		}
		t.lastRenderedLineContent = contextCells
		t.lastRenderedMergeState = mergeStates
		t.lastRenderedPosition = tw.Footer
	}

	t.logger.Debug("streamRenderFooter: Footer content rendering completed.")
	return nil
}

// streamRenderHeader processes and renders the header section in streaming mode.
// It calculates/uses fixed stream widths, processes content, renders borders/lines,
// and updates streaming state.
// It assumes Start() has already been called and t.hasPrinted is true.
func (t *Table) streamRenderHeader(headers []string) error {
	t.logger.Debug("streamRenderHeader called with headers: %v", headers)

	if !t.config.Stream.Enable {
		return errors.New("streaming mode is disabled")
	}

	if t.headerRendered {
		t.logger.Warn("streamRenderHeader called but header already rendered. Ignoring.")
		return nil
	}

	if err := t.ensureStreamWidthsCalculated(headers, t.config.Header); err != nil {
		return err
	}

	processedHeaderLines := t.prepareContent(headers, t.config.Header, t.streamWidths)
	processedHeaderLines, headerMerges := t.prepareWithMerges(processedHeaderLines, t.config.Header, tw.Header)
	t.logger.Debug("streamRenderHeader: Processed header lines: %d", len(processedHeaderLines))

	if t.streamNumCols > 0 {
		t.headerRendered = true
	}
	if len(processedHeaderLines) == 0 && t.streamNumCols == 0 {
		t.logger.Debug("streamRenderHeader: No header content and no columns determined.")
		return nil
	}

	f := t.renderer
	cfg := t.renderer.Config()
	headerWidths := t.horizontalMergedWidths(t.streamWidths, headerMerges, t.streamNumCols)

	t.streamRenderHeaderTopBorder(processedHeaderLines, headerMerges)

	t.streamRenderHeaderPadding(topPadding(t.config.Header.Padding, t.streamNumCols), tw.LocationFirst, headerMerges, headerWidths)

	totalHeaderLines := len(processedHeaderLines)
	for i := 0; i < totalHeaderLines; i++ {
		resp := t.streamBuildCellContexts(tw.Header, 0, i, processedHeaderLines, headerMerges, t.config.Header)
		t.logger.Debug("streamRenderHeader: Rendering header content line %d/%d with location %v", i, totalHeaderLines, resp.location)
		invokeCellCallbacks(t.config.Header.Callbacks, t.streamNumCols)
		f.Header([][]string{resp.cellsContent}, tw.Formatting{
			Row: tw.RowContext{
				Widths:       headerWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Next:         resp.nextCells,
				Position:     tw.Header,
				Location:     resp.location,
			},
			Level:    tw.LevelHeader,
			IsSubRow: i > 0,

			NormalizedWidths: t.streamWidths,
		})
		t.recordStreamLine(resp, tw.Header)
	}

	t.streamRenderHeaderPadding(bottomPadding(t.config.Header.Padding, t.streamNumCols), tw.LocationEnd, headerMerges, headerWidths)

	if cfg.Settings.Lines.ShowHeaderLine.Enabled() && (t.firstRowRendered || len(t.streamFooterLines) > 0) {
		t.logger.Debug("streamRenderHeader: Rendering header separator line.")
		resp := t.streamBuildCellContexts(tw.Header, 0, totalHeaderLines-1, processedHeaderLines, headerMerges, t.config.Header)
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       t.streamWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Current:      resp.cells,
				Previous:     resp.prevCells,
				Next:         nil,
				Position:     tw.Header,
				Location:     tw.LocationMiddle,
			},
			Level:    tw.LevelBody,
			IsSubRow: false,

			NormalizedWidths: t.streamWidths,
		})
		t.lastRenderedPosition = tw.Position("separator")
		t.lastRenderedLineContent = nil
		t.lastRenderedMergeState = nil
	}

	t.logger.Debug("streamRenderHeader: Header content rendering completed.")
	return nil
}

func (t *Table) streamRenderHeaderPadding(padChars []string, location tw.Location, headerMerges map[int]tw.MergeState, headerWidths tw.Mapper[int, int]) {
	if padChars == nil {
		return
	}
	paddingLine := t.buildPaddingLine(padChars, headerWidths, t.streamNumCols, headerMerges)
	resp := t.streamBuildCellContexts(tw.Header, 0, 0, [][]string{paddingLine}, headerMerges, t.config.Header)
	resp.location = location
	t.logger.Debug("streamRenderHeader: Rendering header padding line: %v (loc: %v)", resp.cellsContent, resp.location)
	t.renderer.Header([][]string{resp.cellsContent}, tw.Formatting{
		Row: tw.RowContext{
			Widths:       headerWidths,
			ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
			Current:      resp.cells,
			Previous:     resp.prevCells,
			Next:         resp.nextCells,
			Position:     tw.Header,
			Location:     resp.location,
		},
		Level:    tw.LevelHeader,
		IsSubRow: true,

		NormalizedWidths: t.streamWidths,
	})
	t.recordStreamLine(resp, tw.Header)
}

func (t *Table) streamRenderHeaderTopBorder(processedHeaderLines [][]string, headerMerges map[int]tw.MergeState) {
	cfg := t.renderer.Config()
	if t.lastRenderedPosition != "" || !cfg.Borders.Top.Enabled() || !cfg.Settings.Lines.ShowTop.Enabled() {
		return
	}
	f := t.renderer
	if t.lastRenderedPosition == "" && cfg.Borders.Top.Enabled() && cfg.Settings.Lines.ShowTop.Enabled() {
		t.logger.Debug("streamRenderHeader: Rendering table top border.")
		var nextCellsCtx map[int]tw.CellContext
		if len(processedHeaderLines) > 0 {
			firstHeaderLineResp := t.streamBuildCellContexts(
				tw.Header, 0, 0, processedHeaderLines, headerMerges, t.config.Header,
			)
			nextCellsCtx = firstHeaderLineResp.cells
		}
		f.Line(tw.Formatting{
			Row: tw.RowContext{
				Widths:       t.streamWidths,
				ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
				Next:         nextCellsCtx,
				Position:     tw.Header,
				Location:     tw.LocationFirst,
			},
			Level:    tw.LevelHeader,
			IsSubRow: false,

			NormalizedWidths: t.streamWidths,
		})
		t.logger.Debug("streamRenderHeader: Top border rendered.")
	}
}

func (t *Table) streamRenderRowPadding(padChars []string, rowMerges map[int]tw.MergeState, nextLines [][]string, location tw.Location) {
	paddingLine := t.buildPaddingLine(padChars, t.streamWidths, t.streamNumCols, rowMerges)
	resp := t.streamBuildCellContexts(tw.Row, 0, 0, [][]string{paddingLine}, rowMerges, t.config.Row)
	resp.location = location
	markFillerCells(resp.cells, nil, -1)
	if len(nextLines) > 0 {
		nextResp := t.streamBuildCellContexts(tw.Row, 0, 0, nextLines, rowMerges, t.config.Row)
		resp.nextCells = nextResp.cells
	}
	t.renderer.Row(paddingLine, tw.Formatting{
		Row: tw.RowContext{
			Widths:       t.streamWidths,
			ColMaxWidths: tw.CellWidth{PerColumn: t.streamWidths},
			Current:      resp.cells,
			Previous:     resp.prevCells,
			Next:         resp.nextCells,
			Position:     tw.Row,
			Location:     resp.location,
		},
		Level:            tw.LevelBody,
		IsSubRow:         true,
		NormalizedWidths: t.streamWidths,
		HasFooter:        t.hasStreamFooterElements(),
	})
	t.recordStreamLine(resp, tw.Row)
}

// streamStoreFooter processes the footer content and stores it for later rendering by Close()
// in streaming mode. It ensures stream widths are calculated if not already set.
func (t *Table) streamStoreFooter(footers []string) error {
	t.logger.Debug("streamStoreFooter called with footers: %v", footers)

	if !t.config.Stream.Enable {
		return errors.New("streaming mode is disabled")
	}

	if len(footers) == 0 {
		t.logger.Debug("streamStoreFooter: Empty footer cells, storing empty footer lines.")
		t.streamFooterLines = [][]string{}
		t.streamFooterMerges = nil
		return nil
	}

	if err := t.ensureStreamWidthsCalculated(footers, t.config.Footer); err != nil {
		t.logger.Warnf("streamStoreFooter: Failed to determine column count from footer data: %v", err)
		t.streamFooterLines = [][]string{}
		t.streamFooterMerges = nil
		return nil
	}

	if t.streamNumCols > 0 && len(footers) != t.streamNumCols {
		t.logger.Warnf("streamStoreFooter: Input footer column count (%d) does not match fixed stream column count (%d). Padding/Truncating input footers.", len(footers), t.streamNumCols)
		footers = fitCells(footers, t.streamNumCols)
	}

	if t.streamNumCols == 0 {
		t.logger.Warn("streamStoreFooter: streamNumCols is 0, cannot process/store footer lines meaningfully.")
		t.streamFooterLines = [][]string{}
		t.streamFooterMerges = nil
		return nil
	}

	processedFooterLines, lineCounts := t.prepareContentLines(footers, t.config.Footer, t.streamWidths)
	processedFooterLines, t.streamFooterMerges = t.prepareWithMerges(processedFooterLines, t.config.Footer, tw.Footer)
	coverMovedText(lineCounts, processedFooterLines)
	t.streamFooterLines = processedFooterLines
	t.streamFooterCounts = lineCounts
	t.logger.Debug("streamStoreFooter: Processed and stored footer lines: %d lines. Content: %v", len(t.streamFooterLines), t.streamFooterLines)

	return nil
}

// streamWriteError returns the first destination write error observed while
// streaming, if any.
func (t *Table) streamWriteError() error {
	if t.streamOutput == nil || t.streamOutput.err == nil {
		return nil
	}
	return errors.Newf("failed to write table output").Wrap(t.streamOutput.err)
}
