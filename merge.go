package tablewriter

import (
	"math"
	"strings"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// applyFooterLeadMerge merges the empty cells at the start of a footer with the first cell
// that has text, often a "TOTAL", and moves every line of that text to the first column.
func (t *Table) applyFooterLeadMerge(position tw.Position, content [][]string, result [][]string, numCols int, mergeMap map[int]tw.MergeState, horzMergeMap map[int]bool) {
	if position != tw.Footer {
		return
	}

	firstContentIdx := 0
	for firstContentIdx < numCols && t.Trimmer(cellText(content, firstContentIdx)) == tw.Empty {
		firstContentIdx++
	}
	// "-" is often a placeholder not to merge over
	if firstContentIdx == 0 || firstContentIdx == numCols || t.Trimmer(cellText(content, firstContentIdx)) == "-" {
		return
	}

	span := firstContentIdx + 1 // Merge from col 0 up to and including firstContentIdx
	t.logger.Debugf("Footer lead-merge applied: content from col %d moved to col 0, span %d", firstContentIdx, span)

	for _, line := range result {
		line[0] = line[firstContentIdx]
		for k := 1; k < span; k++ { // Clear out other cells in the span
			line[k] = tw.Empty
		}
	}

	for k := 0; k < span; k++ {
		state := mergeMap[k]
		state.Horizontal = tw.MergeStateOption{Present: true, Span: span, Start: k == 0, End: k == span-1}
		mergeMap[k] = state
		horzMergeMap[k] = true // Mark as processed
	}
}

// applyHierarchicalMerges applies hierarchical merges to row content.
// Parameters ctx and mctx hold rendering and merge state.
// No return value.
func (t *Table) applyHierarchicalMerges(ctx *renderContext, mctx *mergeContext) {
	// First, ensure we should even run this logic.
	mergeMode := effectiveMergeMode(t.config.Row)
	if !(mergeMode&tw.MergeHierarchical != 0) {
		return
	}

	mergeColumnMapper := t.config.Row.Merging.ByColumnIndex
	if mergeColumnMapper.Len() == 0 {
		mergeColumnMapper = nil // nil or empty means all columns
	}
	if mergeColumnMapper != nil {
		ctx.logger.Debugf("Applying hierarchical merges ONLY to specified columns: %v", mergeColumnMapper.Keys())
	} else {
		ctx.logger.Debug("Applying hierarchical merges (left-to-right vertical flow - snapshot comparison)")
	}

	if len(ctx.rowLines) <= 1 {
		ctx.logger.Debug("Skipping hierarchical merges - less than 2 rows")
		return
	}
	numCols := ctx.numCols

	originalRowLines := make([][][]string, len(ctx.rowLines))
	for i, row := range ctx.rowLines {
		originalRowLines[i] = make([][]string, len(row))
		for j, line := range row {
			originalRowLines[i][j] = make([]string, len(line))
			copy(originalRowLines[i][j], line)
		}
	}
	ctx.logger.Debug("Created snapshot of original row data for hierarchical merge comparison.")

	hMergeStartRow := make(map[int]int)
	autoHide := t.config.Behavior.AutoHide.Enabled()

	for r := 1; r < len(ctx.rowLines); r++ {
		// The first visible column has no column to its left to follow.
		leftCellContinuedHierarchical := true

		for c := 0; c < numCols; c++ {
			// A column that AutoHide hides is not in the table, so the next
			// column follows the visible column before it.
			if autoHide && c < len(ctx.emptyColumns) && ctx.emptyColumns[c] {
				continue
			}

			// If a column map is specified, skip columns that are not in it.
			if mergeColumnMapper != nil && !mergeColumnMapper.Has(c) {
				leftCellContinuedHierarchical = false // Reset hierarchy tracking
				continue
			}

			if mctx.rowMerges[r] == nil {
				mctx.rowMerges[r] = make(map[int]tw.MergeState)
			}
			if mctx.rowMerges[r-1] == nil {
				mctx.rowMerges[r-1] = make(map[int]tw.MergeState)
			}

			canCompare := r > 0 &&
				len(originalRowLines[r]) > 0 &&
				len(originalRowLines[r-1]) > 0

			if !canCompare {
				currentState := mctx.rowMerges[r][c]
				currentState.Hierarchical = tw.MergeStateOption{}
				mctx.rowMerges[r][c] = currentState
				ctx.logger.Debugf("HCompare Skipped: r=%d, c=%d - Insufficient data in snapshot", r, c)
				leftCellContinuedHierarchical = false
				continue
			}

			// Join all lines of the cell for comparison
			currentVal := t.Trimmer(cellText(originalRowLines[r], c))
			aboveVal := t.Trimmer(cellText(originalRowLines[r-1], c))

			currentState := mctx.rowMerges[r][c]
			prevStateAbove := mctx.rowMerges[r-1][c]

			valuesMatch := currentVal == aboveVal && currentVal != "" && currentVal != "-"
			hierarchyAllowed := leftCellContinuedHierarchical
			shouldContinue := valuesMatch && hierarchyAllowed

			ctx.logger.Debugf("HCompare: r=%d, c=%d; current='%s', above='%s'; match=%v; leftCont=%v; shouldCont=%v",
				r, c, currentVal, aboveVal, valuesMatch, leftCellContinuedHierarchical, shouldContinue)

			if shouldContinue {
				currentState.Hierarchical.Present = true
				currentState.Hierarchical.Start = false

				if prevStateAbove.Hierarchical.Present && !prevStateAbove.Hierarchical.End {
					startRow, ok := hMergeStartRow[c]
					if !ok {
						ctx.logger.Debugf("Hierarchical merge WARNING: Recovering lost start row at r=%d, c=%d. Assuming r-1 was start.", r, c)
						startRow = r - 1
						hMergeStartRow[c] = startRow
						startState := mctx.rowMerges[startRow][c]
						startState.Hierarchical.Present = true
						startState.Hierarchical.Start = true
						startState.Hierarchical.End = false
						mctx.rowMerges[startRow][c] = startState
					}
					ctx.logger.Debugf("Hierarchical merge CONTINUED row %d, col %d. Block previously started row %d", r, c, startRow)
				} else {
					startRow := r - 1
					hMergeStartRow[c] = startRow
					startState := mctx.rowMerges[startRow][c]
					startState.Hierarchical.Present = true
					startState.Hierarchical.Start = true
					startState.Hierarchical.End = false
					mctx.rowMerges[startRow][c] = startState
					ctx.logger.Debugf("Hierarchical merge START detected for block ending at or after row %d, col %d (started at row %d)", r, c, startRow)
				}

				for lineIdx := range ctx.rowLines[r] {
					if c < len(ctx.rowLines[r][lineIdx]) {
						ctx.rowLines[r][lineIdx][c] = tw.Empty
					}
				}

				leftCellContinuedHierarchical = true
			} else {
				currentState.Hierarchical = tw.MergeStateOption{}

				if startRow, ok := hMergeStartRow[c]; ok {
					t.finalizeHierarchicalMergeBlock(ctx, mctx, c, startRow, r-1)
					delete(hMergeStartRow, c)
				}

				leftCellContinuedHierarchical = false
			}

			mctx.rowMerges[r][c] = currentState
		}
	}

	lastRowIdx := len(ctx.rowLines) - 1
	if lastRowIdx >= 0 {
		for c, startRow := range hMergeStartRow {
			t.finalizeHierarchicalMergeBlock(ctx, mctx, c, startRow, lastRowIdx)
		}
	}
	ctx.logger.Debug("Hierarchical merge processing completed")
}

// applyHorizontalMerges adjusts column widths for horizontal merges.
// Parameters include position, ctx for rendering, and mergeStates for merges.
// No return value.
func (t *Table) applyHorizontalMerges(position tw.Position, ctx *renderContext, mergeStates map[int]tw.MergeState) {
	if mergeStates == nil {
		t.logger.Debugf("applyHorizontalMerges: Skipping %s - no merge states", position)
		return
	}
	t.logger.Debugf("applyHorizontalMerges: Applying HMerge width recalc for %s", position)

	ctx.widths[position] = t.horizontalMergedWidths(ctx.widths[position], mergeStates, ctx.numCols)
	ctx.logger.Debugf("applyHorizontalMerges: Final widths for %s: %v", position, ctx.widths[position])
}

// applyVerticalMerges applies vertical merges to row content.
// Parameters ctx and mctx hold rendering and merge state.
// No return value.
func (t *Table) applyVerticalMerges(ctx *renderContext, mctx *mergeContext) {
	// First, ensure we should even run this logic.
	mergeMode := effectiveMergeMode(t.config.Row)
	if !(mergeMode&tw.MergeVertical != 0) {
		return
	}

	mergeColumnMapper := t.config.Row.Merging.ByColumnIndex
	if mergeColumnMapper.Len() == 0 {
		mergeColumnMapper = nil // nil or empty means all columns
	}
	if mergeColumnMapper != nil {
		ctx.logger.Debugf("Applying vertical merges ONLY to specified columns: %v", mergeColumnMapper.Keys())
	} else {
		ctx.logger.Debugf("Applying vertical merges across %d rows", len(ctx.rowLines))
	}

	numCols := ctx.numCols
	mergeStartRow := make(map[int]int)
	mergeStartContent := make(map[int]string)
	mergeStartWidth := make(map[int]int)

	for i := 0; i < len(ctx.rowLines); i++ {
		if i >= len(mctx.rowMerges) {
			newRowMerges := make([]map[int]tw.MergeState, i+1)
			copy(newRowMerges, mctx.rowMerges)
			for k := len(mctx.rowMerges); k <= i; k++ {
				newRowMerges[k] = make(map[int]tw.MergeState)
			}
			mctx.rowMerges = newRowMerges
			ctx.logger.Debugf("Extended rowMerges to index %d", i)
		} else if mctx.rowMerges[i] == nil {
			mctx.rowMerges[i] = make(map[int]tw.MergeState)
		}

		if len(ctx.rowLines[i]) == 0 {
			continue
		}
		currentLineContent := ctx.rowLines[i]

		for col := 0; col < numCols; col++ {
			// If a column map is specified, skip columns that are not in it.
			if mergeColumnMapper != nil && !mergeColumnMapper.Has(col) {
				continue
			}

			// Join all lines of the cell to compare full content
			currentValStr := t.Trimmer(cellText(currentLineContent, col))

			startRow, ongoingMerge := mergeStartRow[col]
			startContent := mergeStartContent[col]
			mergeState := mctx.rowMerges[i][col]

			if ongoingMerge && currentValStr == startContent && currentValStr != "" && horizontalWidth(mergeState) == mergeStartWidth[col] {
				mergeState.Vertical = tw.MergeStateOption{
					Present: true,
					Span:    0,
					Start:   false,
					End:     false,
				}
				mctx.rowMerges[i][col] = mergeState
				for lineIdx := range ctx.rowLines[i] {
					if col < len(ctx.rowLines[i][lineIdx]) {
						ctx.rowLines[i][lineIdx][col] = tw.Empty
					}
				}
				ctx.logger.Debugf("Vertical merge continued at row %d, col %d", i, col)
			} else {
				if ongoingMerge {
					endedRow := i - 1
					if endedRow >= 0 && endedRow >= startRow {
						startState := mctx.rowMerges[startRow][col]
						startState.Vertical.Span = (endedRow - startRow) + 1
						startState.Vertical.End = startState.Vertical.Span == 1
						mctx.rowMerges[startRow][col] = startState

						endState := mctx.rowMerges[endedRow][col]
						endState.Vertical.End = true
						endState.Vertical.Span = startState.Vertical.Span
						mctx.rowMerges[endedRow][col] = endState
						ctx.logger.Debugf("Vertical merge ended at row %d, col %d, span %d", endedRow, col, startState.Vertical.Span)
					}
					delete(mergeStartRow, col)
					delete(mergeStartContent, col)
					delete(mergeStartWidth, col)
				}

				if currentValStr != "" {
					mergeState.Vertical = tw.MergeStateOption{
						Present: true,
						Span:    1,
						Start:   true,
						End:     false,
					}
					mctx.rowMerges[i][col] = mergeState
					mergeStartRow[col] = i
					mergeStartContent[col] = currentValStr
					mergeStartWidth[col] = horizontalWidth(mergeState)
					ctx.logger.Debugf("Vertical merge started at row %d, col %d", i, col)
				} else if !mergeState.Horizontal.Present {
					mergeState.Vertical = tw.MergeStateOption{}
					mctx.rowMerges[i][col] = mergeState
				}
			}
		}
	}

	lastRowIdx := len(ctx.rowLines) - 1
	if lastRowIdx >= 0 {
		for col, startRow := range mergeStartRow {
			startState := mctx.rowMerges[startRow][col]
			finalSpan := (lastRowIdx - startRow) + 1
			startState.Vertical.Span = finalSpan
			startState.Vertical.End = finalSpan == 1
			mctx.rowMerges[startRow][col] = startState

			endState := mctx.rowMerges[lastRowIdx][col]
			endState.Vertical.Present = true
			endState.Vertical.End = true
			endState.Vertical.Span = finalSpan
			if startRow != lastRowIdx {
				endState.Vertical.Start = false
			}
			mctx.rowMerges[lastRowIdx][col] = endState
			ctx.logger.Debugf("Vertical merge finalized at row %d, col %d, span %d", lastRowIdx, col, finalSpan)
		}
	}

	// A vertical merge of horizontally merged cells covers a block of
	// columns. Give the covered columns the same vertical state so
	// renderers see the whole block, not just its first column.
	//
	// The block wins over the covered columns' own vertical state: a
	// covered cell is part of the block, so its column's merge cannot
	// reach past the block's rows. A run of the same value in a covered
	// column just above or below the block stays a cell of its own.
	for i := range mctx.rowMerges {
		for col := 0; col < numCols; col++ {
			state := mctx.rowMerges[i][col]
			width := horizontalWidth(state)
			if width == 1 || !state.Vertical.Present || (state.Vertical.Start && state.Vertical.Span <= 1) {
				continue
			}
			for k := 1; k < width && col+k < numCols; k++ {
				covered := mctx.rowMerges[i][col+k]
				covered.Vertical = state.Vertical
				mctx.rowMerges[i][col+k] = covered
			}
		}
	}
	ctx.logger.Debug("Vertical merges completed")
}

// finalizeHierarchicalMergeBlock sets Span and End for hierarchical merges.
// Parameters include ctx, mctx, col, startRow, and endRow.
// No return value.
func (t *Table) finalizeHierarchicalMergeBlock(ctx *renderContext, mctx *mergeContext, col, startRow, endRow int) {
	if endRow < startRow {
		ctx.logger.Debugf("Hierarchical merge FINALIZE WARNING: Invalid block col %d, start %d > end %d", col, startRow, endRow)
		return
	}
	if startRow < 0 || endRow < 0 {
		ctx.logger.Debugf("Hierarchical merge FINALIZE WARNING: Negative row indices col %d, start %d, end %d", col, startRow, endRow)
		return
	}
	requiredLen := endRow + 1
	if requiredLen > len(mctx.rowMerges) {
		ctx.logger.Debugf("Hierarchical merge FINALIZE WARNING: rowMerges slice too short (len %d) for endRow %d", len(mctx.rowMerges), endRow)
		return
	}
	if mctx.rowMerges[startRow] == nil {
		mctx.rowMerges[startRow] = make(map[int]tw.MergeState)
	}
	if mctx.rowMerges[endRow] == nil {
		mctx.rowMerges[endRow] = make(map[int]tw.MergeState)
	}

	finalSpan := (endRow - startRow) + 1
	ctx.logger.Debugf("Finalizing H-merge block: col=%d, startRow=%d, endRow=%d, span=%d", col, startRow, endRow, finalSpan)

	startState := mctx.rowMerges[startRow][col]
	if startState.Hierarchical.Present && startState.Hierarchical.Start {
		startState.Hierarchical.Span = finalSpan
		startState.Hierarchical.End = finalSpan == 1
		mctx.rowMerges[startRow][col] = startState
		ctx.logger.Debugf(" -> Updated start state: %+v", startState.Hierarchical)
	} else {
		ctx.logger.Debugf("Hierarchical merge FINALIZE WARNING: col %d, startRow %d was not marked as Present/Start? Current state: %+v. Attempting recovery.", col, startRow, startState.Hierarchical)
		startState.Hierarchical.Present = true
		startState.Hierarchical.Start = true
		startState.Hierarchical.Span = finalSpan
		startState.Hierarchical.End = finalSpan == 1
		mctx.rowMerges[startRow][col] = startState
	}

	if endRow > startRow {
		endState := mctx.rowMerges[endRow][col]
		if endState.Hierarchical.Present && !endState.Hierarchical.Start {
			endState.Hierarchical.End = true
			endState.Hierarchical.Span = finalSpan
			mctx.rowMerges[endRow][col] = endState
			ctx.logger.Debugf(" -> Updated end state: %+v", endState.Hierarchical)
		} else {
			ctx.logger.Debugf("Hierarchical merge FINALIZE WARNING: col %d, endRow %d was not marked as Present/Continuation? Current state: %+v. Attempting recovery.", col, endRow, endState.Hierarchical)
			endState.Hierarchical.Present = true
			endState.Hierarchical.Start = false
			endState.Hierarchical.End = true
			endState.Hierarchical.Span = finalSpan
			mctx.rowMerges[endRow][col] = endState
		}
	} else {
		ctx.logger.Debugf(" -> Span is 1, startRow is also endRow.")
	}
}

// horizontalMergedWidths returns a copy of baseWidths with horizontal merge
// spans applied. Columns without a width are not drawn and have no separator, so
// a merged cell is as wide as the visible columns it covers.
func (t *Table) horizontalMergedWidths(baseWidths tw.Mapper[int, int], mergeStates map[int]tw.MergeState, numCols int) tw.Mapper[int, int] {
	adjusted := tw.NewMapper[int, int]()
	for i := 0; i < numCols; i++ {
		adjusted.Set(i, baseWidths.Get(i))
	}
	if len(mergeStates) == 0 {
		return adjusted
	}

	separatorWidth := 0
	if t.renderer != nil {
		rendererConfig := t.renderer.Config()
		if rendererConfig.Settings.Separators.BetweenColumns.Enabled() {
			separatorWidth = twwidth.Width(rendererConfig.Symbols.Column())
		}
	}

	processed := make(map[int]bool)
	for col := 0; col < numCols; col++ {
		if processed[col] {
			continue
		}
		state, exists := mergeStates[col]
		if !exists || !state.Horizontal.Present || !state.Horizontal.Start {
			continue
		}
		totalWidth := 0
		span := state.Horizontal.Span
		for i := 0; i < span && col+i < numCols; i++ {
			width := baseWidths.Get(col + i)
			if width <= 0 {
				continue
			}
			if totalWidth > 0 {
				totalWidth += separatorWidth
			}
			totalWidth += width
		}
		adjusted.Set(col, totalWidth)
		processed[col] = true
		for i := 1; i < span && col+i < numCols; i++ {
			adjusted.Set(col+i, 0)
			processed[col+i] = true
		}
	}
	return adjusted
}

// hideEmptyColumns takes the width of the columns that AutoHide hides. Merged
// header and footer cells stay as wide as the visible columns they cover.
func (t *Table) hideEmptyColumns(ctx *renderContext, mctx *mergeContext) {
	// The row widths are the plain column widths, without header or footer merges.
	widths := ctx.widths[tw.Row]
	visible, total := 0, 0
	for col := 0; col < ctx.numCols; col++ {
		if ctx.emptyColumns[col] {
			t.logger.Debugf("AutoHide: Hiding column %d by setting width to 0.", col)
			widths.Set(col, 0)
		}
		if width := widths.Get(col); width > 0 {
			visible++
			total += width
		}
	}
	room := math.MaxInt // how much wider the table may get
	if limit := t.effectiveMaxWidth(); limit > 0 {
		room = limit - total - t.bordersWidth(visible)
	}
	room = t.fitTextOfHiddenColumns(ctx, ctx.headerLines, mctx.headerMerges, t.config.Header.Padding, room)
	t.fitTextOfHiddenColumns(ctx, ctx.footerLines, mctx.footerMerges, t.config.Footer.Padding, room)

	ctx.widths[tw.Header] = t.horizontalMergedWidths(widths, mctx.headerMerges, ctx.numCols)
	ctx.widths[tw.Footer] = t.horizontalMergedWidths(widths, mctx.footerMerges, ctx.numCols)
}

// fitTextOfHiddenColumns widens a visible column under each merged cell that
// needs the room of a hidden column for its text, such as a footer whose "TOTAL"
// stands in a hidden column. The columns grow by at most room in total, and the
// room that is left is returned.
func (t *Table) fitTextOfHiddenColumns(ctx *renderContext, lines [][]string, merges map[int]tw.MergeState, padding tw.CellPadding, room int) int {
	widths := ctx.widths[tw.Row]
	for col := 0; col < ctx.numCols; col++ {
		merge := merges[col].Horizontal
		if !merge.Present || !merge.Start {
			continue
		}
		coversHidden := false
		target := -1 // the last visible column whose width is not set by the user
		for i := col; i < min(col+merge.Span, ctx.numCols); i++ {
			if ctx.emptyColumns[i] {
				coversHidden = true
			} else if _, fixed := t.config.Widths.PerColumn.OK(i); !fixed {
				target = i
			}
		}
		if !coversHidden || target < 0 {
			continue
		}
		textWidth := 0
		for _, line := range lines {
			if col < len(line) {
				textWidth = max(textWidth, twwidth.Width(line[col]))
			}
		}
		pad := resolveCellPadding(padding, col)
		missing := textWidth + twwidth.Width(pad.Left) + twwidth.Width(pad.Right) -
			t.horizontalMergedWidths(widths, merges, ctx.numCols).Get(col)
		if missing = min(missing, room); missing > 0 {
			widths.Set(target, widths.Get(target)+missing)
			room -= missing
		}
	}
	return room
}

// prepareFooter processes footer content and applies merges.
// Parameters ctx and mctx hold rendering and merge state.
// No return value.
func (t *Table) prepareFooter(ctx *renderContext, mctx *mergeContext) {
	if len(t.rawFooters) == 0 {
		ctx.logger.Debugf("Skipping footer preparation - no footer data")
		if ctx.widths[tw.Footer] == nil {
			ctx.widths[tw.Footer] = tw.NewMapper[int, int]()
		}
		numCols := ctx.numCols
		for i := 0; i < numCols; i++ {
			ctx.widths[tw.Footer].Set(i, ctx.widths[tw.Row].Get(i))
		}
		t.logger.Debug("Initialized empty footer widths based on row widths: %v", ctx.widths[tw.Footer])
		ctx.footerPrepared = true
		return
	}

	t.logger.Debugf("Preparing footer with merge mode: %d", effectiveMergeMode(t.config.Footer))

	globalLimitActive := t.effectiveMaxWidth() > 0
	var footerContent [][]string
	if globalLimitActive {
		footerContent, ctx.footerCounts = t.prepareContentLines(t.rawFooters, t.config.Footer, ctx.widths[tw.Footer])
	} else {
		footerContent = ctx.footerLines
	}

	preparedLines, mergeStates := t.prepareWithMerges(footerContent, t.config.Footer, tw.Footer)
	coverMovedText(ctx.footerCounts, preparedLines)
	t.footers = preparedLines
	mctx.footerMerges = mergeStates
	ctx.footerLines = t.footers
	t.logger.Debugf("Base footer widths (normalized from rows/header): %v", ctx.widths[tw.Footer])
	t.applyHorizontalMerges(tw.Footer, ctx, mctx.footerMerges)
	ctx.footerPrepared = true
	t.logger.Debugf("Footer preparation completed. Final footer widths: %v", ctx.widths[tw.Footer])
}

// prepareWithMerges processes content and detects horizontal merges.
// Parameters include content, config, and position (Header, Row, Footer).
// Returns processed lines, merge states, and horizontal merge map.
func (t *Table) prepareWithMerges(content [][]string, config tw.CellConfig, position tw.Position) ([][]string, map[int]tw.MergeState) {
	mergeMode := effectiveMergeMode(config)
	t.logger.Call(func(l *ll.Logger) {
		l.Debugf("PrepareWithMerges START: position=%s, mergeMode=%d", position, mergeMode)
	})
	if len(content) == 0 {
		t.logger.Debugf("PrepareWithMerges END: No content.")
		return content, nil
	}

	numCols := 0
	if len(content) > 0 && len(content[0]) > 0 { // Assumes content[0] exists and has items
		numCols = len(content[0])
	} else { // Fallback if first line is empty or content is empty
		for _, line := range content { // Find max columns from any line
			if len(line) > numCols {
				numCols = len(line)
			}
		}
		if numCols == 0 { // If still 0, try table-wide max (batch mode context)
			numCols = t.maxColumns()
		}
	}

	if numCols == 0 {
		t.logger.Debugf("PrepareWithMerges END: numCols is zero.")
		return content, nil
	}

	horzMergeMap := make(map[int]bool)      // Tracks if a column is part of any horizontal merge for this logical row
	mergeMap := make(map[int]tw.MergeState) // Final merge states for this logical row

	// Ensure all lines in 'content' are padded to numCols for consistent processing
	// This result is what will be modified and returned.
	result := make([][]string, len(content))
	for i := range content {
		result[i] = padLine(content[i], numCols)
	}

	if mergeMode&tw.MergeHorizontal != 0 {
		t.logger.Debugf("Checking for horizontal merges (logical cell comparison) for %d visual lines, %d columns", len(content), numCols)

		t.applyFooterLeadMerge(position, content, result, numCols, mergeMap, horzMergeMap)

		// ByColumnIndex limits merging to the columns it lists, as it does for
		// vertical and hierarchical merges. A column that is not listed keeps
		// its own cell: it neither starts a span nor joins one.
		mergeColumnMapper := config.Merging.ByColumnIndex
		if mergeColumnMapper.Len() == 0 {
			mergeColumnMapper = nil // nil or empty means all columns
		}

		// Standard horizontal merge logic based on full logical cell content
		col := 0
		for col < numCols {
			if horzMergeMap[col] { // If already part of a footer lead-merge, skip
				col++
				continue
			}
			if mergeColumnMapper != nil && !mergeColumnMapper.Has(col) {
				col++
				continue
			}

			// Get full content of logical cell 'col'
			currentLogicalCellTrimmed := t.Trimmer(cellText(content, col))
			if currentLogicalCellTrimmed == "" || currentLogicalCellTrimmed == "-" {
				col++
				continue
			}

			span := 1
			for nextCol := col + 1; nextCol < numCols; nextCol++ {
				if horzMergeMap[nextCol] { // Don't merge into an already merged (e.g. footer lead) column
					break
				}
				if mergeColumnMapper != nil && !mergeColumnMapper.Has(nextCol) {
					break
				}
				nextLogicalCellTrimmed := t.Trimmer(cellText(content, nextCol))
				if currentLogicalCellTrimmed == nextLogicalCellTrimmed && nextLogicalCellTrimmed != "-" {
					span++
				} else {
					break
				}
			}

			if span > 1 {
				t.logger.Debugf("Standard horizontal merge (logical cell): startCol %d, span %d for content '%s'", col, span, currentLogicalCellTrimmed)
				startState := mergeMap[col]
				startState.Horizontal = tw.MergeStateOption{Present: true, Span: span, Start: true, End: (span == 1)}
				mergeMap[col] = startState
				horzMergeMap[col] = true

				// For all visual lines, clear out the content of the merged-over cells
				for lineIdx := 0; lineIdx < len(result); lineIdx++ {
					for k := col + 1; k < col+span; k++ {
						if k < len(result[lineIdx]) {
							result[lineIdx][k] = tw.Empty
						}
					}
				}

				// Set merge state for subsequent columns in the span
				for k := col + 1; k < col+span; k++ {
					colState := mergeMap[k]
					colState.Horizontal = tw.MergeStateOption{Present: true, Span: span, Start: false, End: k == col+span-1}
					mergeMap[k] = colState
					horzMergeMap[k] = true
				}
				col += span
			} else {
				col++
			}
		}
	}

	t.logger.Call(func(l *ll.Logger) {
		l.Debugf("PrepareWithMerges END: position=%s, lines=%d, mergeMapH: %v", position, len(result), func() map[int]tw.MergeStateOption {
			m := make(map[int]tw.MergeStateOption)
			for k, v := range mergeMap {
				m[k] = v.Horizontal
			}
			return m
		}())
	})
	return result, mergeMap
}

// cellText returns the text of column col across the visual lines of a cell.
// The lines are joined with newlines, so cells such as "ab\nc" and "a\nbc"
// do not compare as equal when merges are detected. Empty lines at the end,
// which only pad the cell to the height of the row, are left out.
func cellText(lines [][]string, col int) string {
	parts := make([]string, 0, len(lines))
	for _, line := range lines {
		if col < len(line) {
			parts = append(parts, line[col])
		} else {
			parts = append(parts, tw.Empty)
		}
	}
	for len(parts) > 0 && parts[len(parts)-1] == tw.Empty {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, tw.NewLine)
}

// horizontalWidth returns the number of columns a cell covers in its row.
func horizontalWidth(state tw.MergeState) int {
	if state.Horizontal.Present && state.Horizontal.Start && state.Horizontal.Span > 1 {
		return state.Horizontal.Span
	}
	return 1
}
