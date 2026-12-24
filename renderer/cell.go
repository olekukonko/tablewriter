package renderer

import (
	"strings"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// horizontalMergeWidthOptions configures horizontal merge width accounting.
type horizontalMergeWidthOptions struct {
	// columnLimit is the exclusive upper bound on column indices. A
	// non-positive value means no bound.
	columnLimit int
	// separatorWidth is the display width of a column separator. Zero
	// disables separator accounting.
	separatorWidth int
	// separatorAfterZeroWidth counts a separator before a zero-width column.
	// When false, separators are only counted before columns with a positive
	// width.
	separatorAfterZeroWidth bool
	clampNegative           bool
}

// cellFormatOptions controls the renderer-specific parts of shared cell
// formatting.
type cellFormatOptions struct {
	// emptyPaddingAsSpace replaces empty padding strings with a space.
	emptyPaddingAsSpace bool
	// fillAlignmentWithSpace uses spaces instead of the side's padding
	// character for alignment gaps.
	fillAlignmentWithSpace bool
	// mergePaddingIntoFill repeats the padding character across the padded
	// region, matching Blueprint's legacy behavior.
	mergePaddingIntoFill bool
	minWidth             int
	// minWidthFitsContent grows the target width to fit content plus padding.
	minWidthFitsContent bool
	// centerClampsToPadding keeps centered left padding at least the width of
	// the left padding string, matching Markdown's behavior.
	centerClampsToPadding bool
}

// cellParts holds the constituent pieces of a formatted cell.
type cellParts struct {
	targetWidth int
	content     string

	leftPadChar   string
	rightPadChar  string
	leftPadWidth  int
	rightPadWidth int

	leftPad   string
	leftFill  string
	rightFill string
	rightPad  string

	leftRegionWidth  int
	rightRegionWidth int
}

func (p cellParts) String() string {
	return p.leftPad + p.leftFill + p.content + p.rightFill + p.rightPad
}

// columnCountFromCells uses the cell contexts when present, otherwise fallback.
func columnCountFromCells(cells map[int]tw.CellContext, fallback int) int {
	if len(cells) > 0 {
		return maxColumnCount(cells)
	}
	return fallback
}

// columnSeparatorWidth returns the display width reserved for the separator
// between columns, or zero when column separators are disabled.
func columnSeparatorWidth(settings tw.Settings, symbols tw.Symbols) int {
	if !settings.Separators.BetweenColumns.Enabled() {
		return 0
	}
	return twwidth.Width(symbols.Column())
}

// defaultAlignForPosition returns the default alignment for a table section.
func defaultAlignForPosition(pos tw.Position) tw.Align {
	switch pos {
	case tw.Header:
		return tw.AlignCenter
	case tw.Footer:
		return tw.AlignRight
	default:
		return tw.AlignLeft
	}
}

// fitCellWidth pads or truncates a formatted cell to its target width.
// When prependShortfall is set, right-aligned shortfalls are padded on the
// left so the content stays right-aligned. pad applies to corrective spaces.
func fitCellWidth(output string, width int, align tw.Align, prependShortfall bool, pad func(string) string) string {
	current := twwidth.Width(output)
	if current > width {
		return twwidth.Truncate(output, width)
	}
	if current < width {
		spaces := strings.Repeat(tw.Space, width-current)
		if pad != nil {
			spaces = pad(spaces)
		}
		if prependShortfall && align == tw.AlignRight {
			return spaces + output
		}
		return output + spaces
	}
	return output
}

// fillCells repeats pad to exactly width display cells. The pad can be wider than
// one cell, so the last one may be cut short; cells it can't fill are spaces.
func fillCells(pad string, width int) string {
	if width <= 0 {
		return tw.Empty
	}
	padWidth := twwidth.Width(pad)
	if padWidth <= 0 {
		return strings.Repeat(tw.Space, width)
	}
	fill := strings.Repeat(pad, (width+padWidth-1)/padWidth)
	if padWidth > 1 {
		fill = twwidth.Truncate(fill, width)
		fill += strings.Repeat(tw.Space, max(width-twwidth.Width(fill), 0))
	}
	return fill
}

// formatCellParts lays out a cell's content, padding, and alignment in a
// shared representation that renderers can color or assemble as needed.
func formatCellParts(content string, width int, padding tw.Padding, align tw.Align, opts cellFormatOptions) cellParts {
	if width <= 0 && opts.minWidth <= 0 {
		return cellParts{}
	}

	leftPadChar := padding.Left
	rightPadChar := padding.Right
	if opts.emptyPaddingAsSpace {
		if leftPadChar == tw.Empty {
			leftPadChar = tw.Space
		}
		if rightPadChar == tw.Empty {
			rightPadChar = tw.Space
		}
	}

	leftPadWidth := twwidth.Width(leftPadChar)
	rightPadWidth := twwidth.Width(rightPadChar)

	targetWidth := width
	if opts.minWidth > targetWidth {
		targetWidth = opts.minWidth
	}
	if opts.minWidthFitsContent {
		fitsContent := twwidth.Width(content) + leftPadWidth + rightPadWidth
		if fitsContent > targetWidth {
			targetWidth = fitsContent
		}
	}

	availableContentWidth := max(targetWidth-leftPadWidth-rightPadWidth, 0)
	contentWidth := twwidth.Width(content)
	if contentWidth > availableContentWidth {
		content = twwidth.Truncate(content, availableContentWidth)
		contentWidth = twwidth.Width(content)
	}

	remaining := max(availableContentWidth-contentWidth, 0)
	leftFillWidth := 0
	rightFillWidth := 0
	switch align {
	case tw.AlignRight:
		leftFillWidth = remaining
	case tw.AlignCenter:
		if opts.centerClampsToPadding {
			totalPadding := leftPadWidth + rightPadWidth + remaining
			leftPaddingWidth := min(max(totalPadding/2, leftPadWidth), totalPadding-rightPadWidth)
			leftFillWidth = max(leftPaddingWidth-leftPadWidth, 0)
			rightFillWidth = remaining - leftFillWidth
		} else {
			leftFillWidth = remaining / 2
			rightFillWidth = remaining - leftFillWidth
		}
	default:
		rightFillWidth = remaining
	}

	leftFillChar := leftPadChar
	if opts.fillAlignmentWithSpace || leftFillChar == tw.Empty {
		leftFillChar = tw.Space
	}
	rightFillChar := rightPadChar
	if opts.fillAlignmentWithSpace || rightFillChar == tw.Empty {
		rightFillChar = tw.Space
	}

	parts := cellParts{
		targetWidth:      targetWidth,
		content:          content,
		leftPadChar:      leftPadChar,
		rightPadChar:     rightPadChar,
		leftPadWidth:     leftPadWidth,
		rightPadWidth:    rightPadWidth,
		leftPad:          leftPadChar,
		leftFill:         fillCells(leftFillChar, leftFillWidth),
		rightFill:        fillCells(rightFillChar, rightFillWidth),
		rightPad:         rightPadChar,
		leftRegionWidth:  leftPadWidth + leftFillWidth,
		rightRegionWidth: rightFillWidth + rightPadWidth,
	}

	if opts.mergePaddingIntoFill {
		switch align {
		case tw.AlignRight:
			parts.leftPad = tw.Empty
			parts.leftFill = fillCells(leftFillChar, leftFillWidth+leftPadWidth)
		case tw.AlignCenter:
		default:
			parts.rightPad = tw.Empty
			parts.rightFill = fillCells(rightFillChar, rightFillWidth+rightPadWidth)
		}
	}

	return parts
}

// horizontalMergeWidth returns the combined display width of a horizontal
// merge starting at start and spanning span columns, including the separators
// between the merged columns.
func horizontalMergeWidth(widths tw.Mapper[int, int], start, span int, opts horizontalMergeWidthOptions) int {
	total := 0
	for k := 0; k < span; k++ {
		col := start + k
		if opts.columnLimit > 0 && col >= opts.columnLimit {
			break
		}
		w := widths.Get(col)
		if opts.clampNegative && w < 0 {
			w = 0
		}
		total += w
		if k > 0 && opts.separatorWidth > 0 && (opts.separatorAfterZeroWidth || w > 0) {
			total += opts.separatorWidth
		}
	}
	return total
}

// isExplicitAlign reports whether align names a concrete alignment rather than
// an unset value such as AlignNone or Skip.
func isExplicitAlign(align tw.Align) bool {
	switch align {
	case tw.AlignLeft, tw.AlignRight, tw.AlignCenter:
		return true
	}
	return false
}

// maxColumnCount returns one plus the highest column index present in m.
// It returns zero for an empty map.
func maxColumnCount[V any](m map[int]V) int {
	maxKey := -1
	for k := range m {
		if k > maxKey {
			maxKey = k
		}
	}
	return maxKey + 1
}

// resolveCellAlign returns align when it is explicit, otherwise the default
// alignment for pos. AlignNone, Skip, and malformed values all resolve to the
// section default.
func resolveCellAlign(align tw.Align, pos tw.Position) tw.Align {
	if isExplicitAlign(align) {
		return align
	}
	return defaultAlignForPosition(pos)
}
