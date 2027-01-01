package tablewriter

import (
	"reflect"
	"slices"

	"github.com/olekukonko/tablewriter/tw"
)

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

// cloneCellConfig returns cfg with per-column slices and maps of its own.
// The table writes into them, for one when a row's struct tags set a column's
// width, padding or alignment, and a config handed to an option belongs to the
// caller, who may give it to other tables as well.
func cloneCellConfig(cfg tw.CellConfig) tw.CellConfig {
	cfg.Padding.PerColumn = clonePerColumn(cfg.Padding.PerColumn)
	cfg.Alignment.PerColumn = clonePerColumn(cfg.Alignment.PerColumn)
	cfg.ColumnAligns = clonePerColumn(cfg.ColumnAligns)
	cfg.Filter.PerColumn = clonePerColumn(cfg.Filter.PerColumn)
	cfg.Callbacks.PerColumn = clonePerColumn(cfg.Callbacks.PerColumn)
	if cfg.ColMaxWidths.PerColumn != nil {
		cfg.ColMaxWidths.PerColumn = cfg.ColMaxWidths.PerColumn.Clone()
	}
	if cfg.Merging.ByColumnIndex != nil {
		cfg.Merging.ByColumnIndex = cfg.Merging.ByColumnIndex.Clone()
	}
	return cfg
}

// clonePerColumn returns a copy of per-column settings; nil stays nil.
func clonePerColumn[T any](perColumn []T) []T {
	return slices.Clone(perColumn)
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

// topPadding returns the characters for the line above the cells of a section, one per
// column, or nil if there is no such line. A column without its own uses the global one.
func topPadding(padding tw.CellPadding, numCols int) []string {
	return verticalPadding(padding, numCols, func(p tw.Padding) string { return p.Top })
}

// bottomPadding is topPadding for the line below the cells.
func bottomPadding(padding tw.CellPadding, numCols int) []string {
	return verticalPadding(padding, numCols, func(p tw.Padding) string { return p.Bottom })
}

func verticalPadding(padding tw.CellPadding, numCols int, side func(tw.Padding) string) []string {
	found := false
	chars := make([]string, numCols)
	for col := range chars {
		chars[col] = side(padding.Global)
		if col < len(padding.PerColumn) && side(padding.PerColumn[col]) != tw.Empty {
			chars[col] = side(padding.PerColumn[col])
		}
		found = found || chars[col] != tw.Empty
	}
	if !found {
		return nil
	}
	return chars
}

// isNilRenderer reports whether r holds no renderer: a nil interface, or an
// interface around a nil value such as a (*renderer.Blueprint)(nil).
func isNilRenderer(r tw.Renderer) bool {
	if r == nil {
		return true
	}
	switch v := reflect.ValueOf(r); v.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
