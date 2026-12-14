package tablewriter

import (
	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// padLine pads a line to the specified column count by appending empty cells.
func padLine(line []string, numCols int) []string {
	if len(line) >= numCols {
		return line
	}
	padded := make([]string, numCols)
	copy(padded, line)
	for i := len(line); i < numCols; i++ {
		padded[i] = tw.Empty
	}
	return padded
}

// fitCells pads or truncates cells to exactly numCols.
func fitCells(cells []string, numCols int) []string {
	if numCols <= 0 {
		return []string{}
	}
	if len(cells) == numCols {
		return cells
	}
	fitted := make([]string, numCols)
	copy(fitted, cells)
	return fitted
}

// effectiveMaxWidth returns Widths.Global when set, otherwise MaxWidth.
func (t *Table) effectiveMaxWidth() int {
	if t.config.Widths.Global > 0 {
		return t.config.Widths.Global
	}
	if t.config.MaxWidth > 0 {
		return t.config.MaxWidth
	}
	return 0
}

// resolveCellPadding returns per-column padding when it is set and paddable,
// otherwise the section's global padding.
func resolveCellPadding(padding tw.CellPadding, col int) tw.Padding {
	if col < len(padding.PerColumn) && padding.PerColumn[col].Paddable() {
		return padding.PerColumn[col]
	}
	return padding.Global
}

func captionAlignForSpot(spot tw.Spot) tw.Align {
	switch spot {
	case tw.SpotTopLeft, tw.SpotBottomLeft:
		return tw.AlignLeft
	case tw.SpotTopRight, tw.SpotBottomRight:
		return tw.AlignRight
	default:
		return tw.AlignCenter
	}
}

// horizontalMergedWidths returns a copy of baseWidths with horizontal merge
// spans applied.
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
			totalWidth += baseWidths.Get(col + i)
			if i > 0 && separatorWidth > 0 {
				totalWidth += separatorWidth
			}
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
