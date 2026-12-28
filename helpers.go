package tablewriter

import "github.com/olekukonko/tablewriter/tw"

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

// effectiveMergeMode returns the merge mode of a section: Merging.Mode when it
// is set, otherwise the deprecated Formatting.MergeMode.
func effectiveMergeMode(cfg tw.CellConfig) int {
	if cfg.Merging.Mode != tw.MergeNone {
		return cfg.Merging.Mode
	}
	return cfg.Formatting.MergeMode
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

func invokeCellCallbacks(callbacks tw.CellCallbacks, numCols int) {
	if callbacks.Global != nil {
		callbacks.Global()
	}
	for colIdx, cb := range callbacks.PerColumn {
		if colIdx < numCols && cb != nil {
			cb()
		}
	}
}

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

// resolveCellPadding returns per-column padding when it is set and paddable,
// otherwise the section's global padding.
func resolveCellPadding(padding tw.CellPadding, col int) tw.Padding {
	if col < len(padding.PerColumn) && padding.PerColumn[col].Paddable() {
		return padding.PerColumn[col]
	}
	return padding.Global
}
