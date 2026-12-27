package renderer

import (
	"io"
	"strings"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// contentLineCallbacks binds a renderer's cell-specific behavior to the shared
// content-line renderer.
type contentLineCallbacks struct {
	// resolveWidth returns the visual width of a horizontal merge starting at
	// colIdx and spanning span columns.
	resolveWidth func(colIdx, span int, cell tw.CellContext, hasCell bool) int
	// padding returns the effective padding for a cell.
	padding func(cell tw.CellContext, hasCell bool) tw.Padding
	// format renders a cell's content.
	format func(colIdx int, cell tw.CellContext, content string, width int, padding tw.Padding, align tw.Align) string
	// missing renders a missing cell context when rawMissingCells is set.
	missing func(width int) string
}

// contentLineOptions configures the shared header/row/footer content-line loop.
type contentLineOptions struct {
	logger    *ll.Logger
	logPrefix string
	ctx       tw.Formatting

	// columns lists the ordered column indices to visit. When nil, 0..numCols-1
	// are visited.
	columns []int
	numCols int
	widths  tw.Mapper[int, int]
	// lineData holds fallback cell content for missing cell contexts.
	lineData []string

	prefix            string
	suffix            string
	separator         string
	separatorsEnabled bool
	separatorWidth    int
	newline           string

	skipZeroWidthColumns         bool
	separatorAfterHiddenMergeEnd bool
	rawMissingCells              bool
	blankNonStartMerges          bool
	mergeWidthEveryPosition      bool

	callbacks contentLineCallbacks
}

// horizontalLineSpec configures the shared horizontal separator-line loop.
type horizontalLineSpec struct {
	jr                *Junction
	keys              []int
	widths            tw.Mapper[int, int]
	prefix            string
	suffix            string
	separatorsEnabled bool
	newline           string
	// segment renders the segment at the i-th key using the given target width.
	segment func(index, colIdx, width int) string
	// junction renders the junction between the i-th and (i+1)-th keys.
	junction func(index, leftColIdx, rightColIdx int) string
}

// renderContentLine renders one header, row, or footer content line using the
// shared column loop, separator handling, and merge-span logic.
func renderContentLine(w io.Writer, opts contentLineOptions) {
	logger := opts.logger
	logPrefix := opts.logPrefix
	ctx := opts.ctx

	colAt := func(i int) int {
		if opts.columns != nil {
			return opts.columns[i]
		}
		return i
	}
	rowLen := opts.numCols
	if opts.columns != nil {
		rowLen = len(opts.columns)
	}

	var output strings.Builder
	totalLineWidth := 0

	if opts.prefix != tw.Empty {
		output.WriteString(opts.prefix)
		totalLineWidth += twwidth.Width(opts.prefix)
		if logger != nil {
			logger.Call(func(l *ll.Logger) {
				l.Debugf("%s: Prefix='%s' (f.width %d)", logPrefix, opts.prefix, twwidth.Width(opts.prefix))
			})
		}
	}

	hasVisibleCell := false
	for i := 0; i < rowLen; {
		colIdx := colAt(i)
		cellCtx, hasCtx := ctx.Row.Current[colIdx]
		isHMergeStart := hasCtx && cellCtx.Merge.Horizontal.Present && cellCtx.Merge.Horizontal.Start
		visualWidth := opts.widths.Get(colIdx)

		if opts.skipZeroWidthColumns && visualWidth == 0 && !isHMergeStart {
			if logger != nil {
				logger.Debugf("%s: Skipping col %d (zero width, not HMerge start)", logPrefix, colIdx)
			}
			i++
			continue
		}

		prevIsHMergeEnd := false
		if opts.separatorAfterHiddenMergeEnd && colIdx > 0 {
			if prevCtx, ok := ctx.Row.Current[colIdx-1]; ok &&
				prevCtx.Merge.Horizontal.Present && prevCtx.Merge.Horizontal.End {
				prevIsHMergeEnd = true
			}
		}
		shouldAddSeparator := opts.separatorsEnabled &&
			(hasVisibleCell || prevIsHMergeEnd) &&
			(!hasCtx || !cellCtx.Merge.Horizontal.Present || cellCtx.Merge.Horizontal.Start)
		if shouldAddSeparator {
			output.WriteString(opts.separator)
			totalLineWidth += opts.separatorWidth
			if logger != nil {
				logger.Call(func(l *ll.Logger) {
					l.Debugf("%s: Added separator '%s' before col %d (f.width %d)", logPrefix, opts.separator, colIdx, opts.separatorWidth)
				})
			}
		} else if colIdx > 0 && logger != nil {
			logger.Debugf("%s: Skipped separator before col %d due to no visible col before it or HMerge continuation", logPrefix, colIdx)
		}
		hasVisibleCell = true

		span := 1
		if isHMergeStart {
			span = cellCtx.Merge.Horizontal.Span
			if span <= 0 {
				span = 1
			}
			if opts.mergeWidthEveryPosition || ctx.Row.Position == tw.Row {
				if opts.callbacks.resolveWidth != nil {
					visualWidth = opts.callbacks.resolveWidth(colIdx, span, cellCtx, hasCtx)
				} else {
					visualWidth = opts.widths.Get(colIdx)
				}
			} else {
				visualWidth = opts.widths.Get(colIdx)
			}
		} else {
			visualWidth = opts.widths.Get(colIdx)
		}
		if visualWidth < 0 {
			visualWidth = 0
		}

		if hasCtx && cellCtx.Merge.Horizontal.Present && !cellCtx.Merge.Horizontal.Start {
			if logger != nil {
				logger.Debugf("%s: Skipping col %d processing (part of HMerge)", logPrefix, colIdx)
			}
			i++
			continue
		}

		if !hasCtx && opts.rawMissingCells {
			if visualWidth > 0 && opts.callbacks.missing != nil {
				missing := opts.callbacks.missing(visualWidth)
				output.WriteString(missing)
				totalLineWidth += twwidth.Width(missing)
			}
			if logger != nil {
				logger.Debugf("%s: No cell context for col %d, visualWidth=%d", logPrefix, colIdx, visualWidth)
			}
			i += max(span, 1)
			continue
		}

		content := tw.Empty
		if hasCtx {
			content = cellCtx.Data
		} else if colIdx < len(opts.lineData) {
			content = opts.lineData[colIdx]
		}

		cellPadding := cellCtx.Padding
		if opts.callbacks.padding != nil {
			cellPadding = opts.callbacks.padding(cellCtx, hasCtx)
		}
		align := resolveCellAlign(cellCtx.Align, ctx.Row.Position)

		if opts.blankNonStartMerges && hasCtx &&
			((cellCtx.Merge.Vertical.Present && !cellCtx.Merge.Vertical.Start) ||
				(cellCtx.Merge.Hierarchical.Present && !cellCtx.Merge.Hierarchical.Start)) {
			content = tw.Empty
			if logger != nil {
				logger.Debugf("%s: Blanked data for col %d (non-start V/Hierarchical)", logPrefix, colIdx)
			}
		}

		formattedCell := tw.Empty
		if opts.callbacks.format != nil {
			formattedCell = opts.callbacks.format(colIdx, cellCtx, content, visualWidth, cellPadding, align)
		}
		if len(formattedCell) > 0 {
			output.WriteString(formattedCell)
			cellWidth := twwidth.Width(formattedCell)
			totalLineWidth += cellWidth
			if logger != nil {
				logger.Call(func(l *ll.Logger) {
					l.Debugf("%s: Rendered col %d, formattedCell='%s' (f.width %d), totalLineWidth=%d", logPrefix, colIdx, formattedCell, cellWidth, totalLineWidth)
				})
			}
		}
		if logger != nil {
			logger.Call(func(l *ll.Logger) {
				if isHMergeStart {
					l.Debugf("%s: Rendered HMerge START col %d (span %d, visualWidth %d, align %v): '%s'",
						logPrefix, colIdx, span, visualWidth, align, formattedCell)
				} else {
					l.Debugf("%s: Rendered regular col %d (visualWidth %d, align %v): '%s'",
						logPrefix, colIdx, visualWidth, align, formattedCell)
				}
			})
		}

		advance := max(span, 1)
		if opts.columns == nil {
			i += advance
		} else {
			mergeEnd := colIdx + advance
			for i < rowLen && colAt(i) < mergeEnd {
				i++
			}
		}
	}

	output.WriteString(opts.suffix)
	totalLineWidth += twwidth.Width(opts.suffix)
	if logger != nil {
		logger.Call(func(l *ll.Logger) {
			l.Debugf("%s: Suffix='%s' (f.width %d)", logPrefix, opts.suffix, twwidth.Width(opts.suffix))
		})
	}
	output.WriteString(opts.newline)
	_, _ = w.Write([]byte(output.String()))
	if logger != nil {
		logger.Call(func(l *ll.Logger) {
			l.Debugf("%s: Final rendered line: '%s' (total width %d)", logPrefix, strings.TrimSuffix(output.String(), opts.newline), totalLineWidth)
		})
	}
}

// renderHorizontalLine renders a horizontal separator line through the shared
// segment and junction loop.
func renderHorizontalLine(spec horizontalLineSpec) string {
	var line strings.Builder
	line.WriteString(spec.prefix)
	for i, colIdx := range spec.keys {
		if spec.jr != nil {
			spec.jr.colIdx = colIdx
		}
		line.WriteString(spec.segment(i, colIdx, spec.widths.Get(colIdx)))
		if spec.separatorsEnabled && i < len(spec.keys)-1 && spec.junction != nil {
			line.WriteString(spec.junction(i, colIdx, spec.keys[i+1]))
		}
	}
	line.WriteString(spec.suffix)
	line.WriteString(spec.newline)
	return line.String()
}

// fillLineSegment draws the part of a horizontal line that spans one column:
// the row symbol repeated to exactly width cells. A symbol wider than one cell,
// or made of several characters, is cut where it does not fit and the rest is
// padded, so the line is as wide as the rows. An empty symbol draws spaces.
func fillLineSegment(symbol string, width int) string {
	if width <= 0 {
		return tw.Empty
	}
	if symbol == tw.Empty {
		return strings.Repeat(tw.Space, width)
	}
	symbolWidth := twwidth.Width(symbol)
	if symbolWidth <= 0 {
		symbolWidth = 1
	}
	segment := strings.Repeat(symbol, max(width/symbolWidth, 1))
	if twwidth.Width(segment) > width {
		segment = twwidth.Truncate(segment, width)
	}
	return tw.PadRight(segment, tw.Space, width)
}

// fitLineJunction returns a junction as wide as the column symbol the rows
// draw in the same place: the junction itself when it fits, else the center
// symbol, else the column symbol.
func fitLineJunction(symbols tw.Symbols, junction string) string {
	columnWidth := twwidth.Width(symbols.Column())
	if twwidth.Width(junction) == columnWidth {
		return junction
	}
	if center := symbols.Center(); twwidth.Width(center) == columnWidth {
		return center
	}
	return symbols.Column()
}
