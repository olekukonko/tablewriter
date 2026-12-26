package renderer

import (
	"io"
	"strings"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// Ensure Blueprint implements tw.Renditioning
var _ tw.Renditioning = (*Blueprint)(nil)

// Blueprint implements a primary table rendering engine with customizable borders and alignments.
type Blueprint struct {
	config tw.Rendition // Rendering configuration for table borders and symbols
	logger *ll.Logger   // Logger for debug trace messages
	w      io.Writer
}

// NewBlueprint creates a new Blueprint instance with optional custom configurations.
func NewBlueprint(configs ...tw.Rendition) *Blueprint {
	cfg := defaultBlueprint()
	if len(configs) > 0 {
		cfg = mergeRendition(cfg, configs[0])
	}
	return &Blueprint{config: cfg, logger: ll.New("blueprint").Disable()}
}

// Close performs cleanup (no-op in this implementation).
func (f *Blueprint) Close() error {
	f.logger.Debug("Blueprint.Close() called (no-op).")
	return nil
}

// Config returns the renderer's current configuration.
func (f *Blueprint) Config() tw.Rendition {
	return f.config
}

// Footer renders the table footer section with configured formatting.
func (f *Blueprint) Footer(footers [][]string, ctx tw.Formatting) {
	f.logger.Debugf("Starting Footer render: IsSubRow=%v, Location=%v, Pos=%s", ctx.IsSubRow, ctx.Row.Location, ctx.Row.Position)
	// Render the footer line
	f.renderLine(ctx)
	f.logger.Debug("Completed Footer render")
}

// Header renders the table header section with configured formatting.
func (f *Blueprint) Header(headers [][]string, ctx tw.Formatting) {
	f.logger.Debugf("Starting Header render: IsSubRow=%v, Location=%v, Pos=%s, lines=%d, widths=%v",
		ctx.IsSubRow, ctx.Row.Location, ctx.Row.Position, len(ctx.Row.Current), ctx.Row.Widths)
	// Render the header line
	f.renderLine(ctx)
	f.logger.Debug("Completed Header render")
}

// Line renders a full horizontal row line with junctions and segments.
func (f *Blueprint) Line(ctx tw.Formatting) {
	// Initialize junction renderer
	jr := NewJunction(JunctionContext{
		Symbols:       f.config.Symbols,
		Ctx:           ctx,
		ColIdx:        0,
		Logger:        f.logger,
		BorderTint:    Tint{},
		SeparatorTint: Tint{},
	})

	// Get sorted column indices
	sortedKeys := ctx.Row.Widths.SortedKeys()
	numCols := 0
	if len(sortedKeys) > 0 {
		numCols = sortedKeys[len(sortedKeys)-1] + 1
	}

	// Handle empty row case
	if numCols == 0 {
		prefix := tw.Empty
		suffix := tw.Empty
		if f.config.Borders.Left.Enabled() {
			prefix = jr.RenderLeft()
		}
		if f.config.Borders.Right.Enabled() {
			suffix = jr.RenderRight(-1)
		}
		if prefix != tw.Empty || suffix != tw.Empty {
			line := prefix + suffix + tw.NewLine
			f.w.Write([]byte(line))
			f.logger.Debugf("Line: Handled empty row/widths case (total width %d)", twwidth.Width(prefix)+twwidth.Width(suffix))
		}
		return
	}

	// Calculate target total width based on data rows
	targetTotalWidth := 0
	for _, colIdx := range sortedKeys {
		targetTotalWidth += ctx.Row.Widths.Get(colIdx)
	}
	if f.config.Borders.Left.Enabled() {
		targetTotalWidth += twwidth.Width(f.config.Symbols.Column())
	}
	if f.config.Borders.Right.Enabled() {
		targetTotalWidth += twwidth.Width(f.config.Symbols.Column())
	}
	if f.config.Settings.Separators.BetweenColumns.Enabled() && len(sortedKeys) > 1 {
		targetTotalWidth += twwidth.Width(f.config.Symbols.Column()) * (len(sortedKeys) - 1)
	}

	visibleColIndices := make([]int, 0)
	for _, colIdx := range sortedKeys {
		if ctx.Row.Widths.Get(colIdx) > 0 {
			visibleColIndices = append(visibleColIndices, colIdx)
		}
	}

	leftBorder := tw.Empty
	leftBorderWidth := 0
	if f.config.Borders.Left.Enabled() {
		leftBorder = jr.RenderLeft()
		leftBorderWidth = twwidth.Width(leftBorder)
		f.logger.Debugf("Line: Left border='%s' (f.width %d)", leftBorder, leftBorderWidth)
	}

	if len(visibleColIndices) == 0 {
		// Every column is hidden. Close the line with the right corner, as the
		// content lines still draw both borders.
		rightBorder := tw.Empty
		if f.config.Borders.Right.Enabled() {
			lastIdx := -1
			if len(sortedKeys) > 0 {
				lastIdx = sortedKeys[len(sortedKeys)-1]
			}
			rightBorder = jr.RenderRight(lastIdx)
		}
		f.w.Write([]byte(leftBorder + rightBorder + tw.NewLine))
		f.logger.Debugf("Line: Rendered line with no visible columns")
		return
	}

	suffix := tw.Empty
	if f.config.Borders.Right.Enabled() {
		lastIdx := visibleColIndices[len(visibleColIndices)-1]
		suffix = jr.RenderRight(lastIdx)
	}

	line := renderHorizontalLine(horizontalLineSpec{
		jr:                jr,
		keys:              visibleColIndices,
		widths:            ctx.Row.Widths,
		prefix:            leftBorder,
		suffix:            suffix,
		separatorsEnabled: f.config.Settings.Separators.BetweenColumns.Enabled(),
		newline:           tw.NewLine,
		segment: func(keyIndex, currentColIdx, colWidth int) string {
			jr.colIdx = currentColIdx
			segment := jr.GetSegment()
			// Adjust colWidth to account for wider borders
			adjustedColWidth := colWidth
			if f.config.Borders.Left.Enabled() && keyIndex == 0 {
				adjustedColWidth -= leftBorderWidth - twwidth.Width(f.config.Symbols.Column())
			}
			if f.config.Borders.Right.Enabled() && keyIndex == len(visibleColIndices)-1 {
				rightBorderWidth := twwidth.Width(jr.RenderRight(currentColIdx))
				adjustedColWidth -= rightBorderWidth - twwidth.Width(f.config.Symbols.Column())
			}
			if adjustedColWidth < 0 {
				adjustedColWidth = 0
			}
			f.logger.Debugf("Line: colIdx=%d, segment='%s', adjusted colWidth=%d", currentColIdx, segment, adjustedColWidth)
			if segment == tw.Empty {
				spaces := strings.Repeat(tw.Space, adjustedColWidth)
				f.logger.Debugf("Line: Rendered spaces='%s' (f.width %d) for col %d", spaces, adjustedColWidth, currentColIdx)
				return spaces
			}
			segmentWidth := twwidth.Width(segment)
			if segmentWidth == 0 {
				segmentWidth = 1 // Avoid division by zero
				f.logger.Warnf("Line: Segment='%s' has zero width, using 1", segment)
			}
			// Calculate how many full segments fit
			repeat := adjustedColWidth / segmentWidth
			if repeat < 1 && adjustedColWidth > 0 {
				repeat = 1
			}
			repeatedSegment := strings.Repeat(segment, repeat)
			actualWidth := twwidth.Width(repeatedSegment)
			if actualWidth > adjustedColWidth {
				// Truncate if too long
				repeatedSegment = twwidth.Truncate(repeatedSegment, adjustedColWidth)
				actualWidth = twwidth.Width(repeatedSegment)
				f.logger.Debugf("Line: Truncated segment='%s' to width %d", repeatedSegment, actualWidth)
			} else if actualWidth < adjustedColWidth {
				// Pad with segment character to match adjustedColWidth
				remainingWidth := adjustedColWidth - actualWidth
				for i := 0; i < remainingWidth/segmentWidth; i++ {
					repeatedSegment += segment
				}
				actualWidth = twwidth.Width(repeatedSegment)
				if actualWidth < adjustedColWidth {
					repeatedSegment = tw.PadRight(repeatedSegment, tw.Space, adjustedColWidth)
					actualWidth = adjustedColWidth
					f.logger.Debugf("Line: Padded segment with spaces='%s' to width %d", repeatedSegment, actualWidth)
				}
				f.logger.Debugf("Line: Padded segment='%s' to width %d", repeatedSegment, actualWidth)
			}
			f.logger.Debugf("Line: Rendered segment='%s' (f.width %d) for col %d", repeatedSegment, actualWidth, currentColIdx)
			return repeatedSegment
		},
		junction: func(_ int, leftColIdx, rightColIdx int) string {
			jr.colIdx = leftColIdx
			junction := jr.RenderJunction(leftColIdx, rightColIdx)
			// Use center symbol (❀) or column separator (|) to match data rows
			if twwidth.Width(junction) != twwidth.Width(f.config.Symbols.Column()) {
				junction = f.config.Symbols.Center()
				if twwidth.Width(junction) != twwidth.Width(f.config.Symbols.Column()) {
					junction = f.config.Symbols.Column()
				}
			}
			f.logger.Debugf("Line: Junction between %d and %d: '%s' (f.width %d)", leftColIdx, rightColIdx, junction, twwidth.Width(junction))
			return junction
		},
	})

	f.w.Write([]byte(line))
	f.logger.Debugf("Line rendered: '%s' (target %d)", strings.TrimSuffix(line, tw.NewLine), targetTotalWidth)
}

// Logger sets the logger for the Blueprint instance.
func (f *Blueprint) Logger(logger *ll.Logger) {
	f.logger = logger.Namespace("blueprint")
}

// Rendition updates the Blueprint's configuration.
func (f *Blueprint) Rendition(config tw.Rendition) {
	f.config = mergeRendition(f.config, config)
	f.logger.Debugf("Blueprint.Rendition updated. New config: %+v", f.config)
}

// Row renders a table data row with configured formatting.
func (f *Blueprint) Row(row []string, ctx tw.Formatting) {
	f.logger.Debugf("Starting Row render: IsSubRow=%v, Location=%v, Pos=%s, hasFooter=%v",
		ctx.IsSubRow, ctx.Row.Location, ctx.Row.Position, ctx.HasFooter)

	// Render the row line
	f.renderLine(ctx)
	f.logger.Debug("Completed Row render")
}

// Start initializes the rendering process (no-op in this implementation).
func (f *Blueprint) Start(w io.Writer) error {
	f.w = w
	f.logger.Debug("Blueprint.Start() called (no-op).")
	return nil
}

// formatCell formats a cell's content with specified width, padding, and alignment, returning an empty string if width is non-positive.
func (f *Blueprint) formatCell(content string, width int, padding tw.Padding, align tw.Align) string {
	if width <= 0 {
		return tw.Empty
	}

	f.logger.Call(func(l *ll.Logger) {
		l.Debugf("Formatting cell: content='%s', width=%d, align=%s, padding={L:'%s' R:'%s'}",
			content, width, align, padding.Left, padding.Right)
	})

	parts := formatCellParts(content, width, padding, align, cellFormatOptions{
		mergePaddingIntoFill: true,
	})
	output := parts.String()

	if len(parts.rightFill) > 0 && align != tw.AlignCenter && align != tw.AlignRight {
		padChar := parts.rightPadChar
		if padChar == tw.Empty {
			padChar = tw.Space
		}
		f.logger.Call(func(l *ll.Logger) {
			l.Debugf("Applied right padding: '%s' for %d width", padChar, twwidth.Width(parts.rightFill))
		})
	}
	if len(parts.leftFill) > 0 && align == tw.AlignRight {
		padChar := parts.leftPadChar
		if padChar == tw.Empty {
			padChar = tw.Space
		}
		f.logger.Debugf("Applied left padding: '%s' for %d width", padChar, twwidth.Width(parts.leftFill))
	}

	output = fitCellWidth(output, width, align, false, nil)
	if f.logger.Enabled() && twwidth.Width(output) != width {
		f.logger.Debugf("formatCell Warning: Final width %d does not match target %d for result '%s'",
			twwidth.Width(output), width, output)
	}

	f.logger.Call(func(l *ll.Logger) {
		l.Debugf("Formatted cell final result: '%s' (target width %d)", output, width)
	})
	return output
}

// renderLine renders a single line (header, row, or footer) with borders, separators, and merge handling.
func (f *Blueprint) renderLine(ctx tw.Formatting) {
	numCols := maxColumnCount(ctx.Row.Widths)

	columnSeparator := f.config.Symbols.Column()
	prefix := tw.Empty
	if f.config.Borders.Left.Enabled() {
		prefix = columnSeparator
	}
	suffix := tw.Empty
	if f.config.Borders.Right.Enabled() {
		suffix = columnSeparator
	}
	separatorWidth := columnSeparatorWidth(f.config.Settings, f.config.Symbols)

	renderContentLine(f.w, contentLineOptions{
		logger:    f.logger,
		logPrefix: "renderLine",
		ctx:       ctx,
		numCols:   numCols,
		widths:    ctx.Row.Widths,

		prefix:            prefix,
		suffix:            suffix,
		separator:         columnSeparator,
		separatorsEnabled: f.config.Settings.Separators.BetweenColumns.Enabled(),
		separatorWidth:    separatorWidth,
		newline:           tw.NewLine,

		skipZeroWidthColumns:         true,
		separatorAfterHiddenMergeEnd: true,
		rawMissingCells:              true,
		blankNonStartMerges:          true,
		callbacks: contentLineCallbacks{
			resolveWidth: func(colIdx, span int, _ tw.CellContext, _ bool) int {
				return horizontalMergeWidth(ctx.NormalizedWidths, colIdx, span, horizontalMergeWidthOptions{
					columnLimit:    numCols,
					separatorWidth: separatorWidth,
					clampNegative:  true,
				})
			},
			padding: func(cell tw.CellContext, _ bool) tw.Padding {
				return cell.Padding
			},
			format: func(_ int, _ tw.CellContext, content string, width int, padding tw.Padding, align tw.Align) string {
				return f.formatCell(content, width, padding, align)
			},
			missing: func(width int) string {
				return strings.Repeat(tw.Space, width)
			},
		},
	})
}
