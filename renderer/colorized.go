package renderer

import (
	"io"
	"strings"

	"github.com/olekukonko/ll"
	"github.com/olekukonko/ll/lh"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// Ensure Colorized implements tw.Renditioning
var _ tw.Renditioning = (*Colorized)(nil)

// ColorizedConfig holds configuration for the Colorized table renderer.
type ColorizedConfig struct {
	Borders   tw.Border   // Border visibility settings
	Settings  tw.Settings // Rendering behavior settings (e.g., separators, whitespace)
	Header    Tint        // Colors for header cells
	Column    Tint        // Colors for row cells
	Footer    Tint        // Colors for footer cells
	Border    Tint        // Colors for borders and lines
	Separator Tint        // Colors for column separators
	Symbols   tw.Symbols  // Symbols for table drawing (e.g., corners, lines)
}

// Colorized renders colored ASCII tables with customizable borders, colors, and alignments.
type Colorized struct {
	config  ColorizedConfig // Renderer configuration
	trace   []string        // Debug trace messages
	newLine string          // Newline character
	logger  *ll.Logger      // Logger for debug messages
	w       io.Writer
}

// NewColorized creates a Colorized renderer with the specified configuration, falling back to defaults if none provided.
// Only the first config is used if multiple are passed.
func NewColorized(configs ...ColorizedConfig) *Colorized {
	// Initialize with default configuration
	baseCfg := defaultColorized()

	if len(configs) > 0 {
		userCfg := configs[0]
		rendition := mergeRendition(
			tw.Rendition{Borders: baseCfg.Borders, Settings: baseCfg.Settings, Symbols: baseCfg.Symbols},
			tw.Rendition{Borders: userCfg.Borders, Settings: userCfg.Settings, Symbols: userCfg.Symbols},
		)
		baseCfg.Borders = rendition.Borders
		baseCfg.Settings = rendition.Settings
		baseCfg.Symbols = rendition.Symbols

		// Override color settings for various table elements
		if len(userCfg.Header.FG) > 0 || len(userCfg.Header.BG) > 0 || userCfg.Header.Columns != nil {
			baseCfg.Header = userCfg.Header
		}
		if len(userCfg.Column.FG) > 0 || len(userCfg.Column.BG) > 0 || userCfg.Column.Columns != nil {
			baseCfg.Column = userCfg.Column
		}
		if len(userCfg.Footer.FG) > 0 || len(userCfg.Footer.BG) > 0 || userCfg.Footer.Columns != nil {
			baseCfg.Footer = userCfg.Footer
		}
		if len(userCfg.Border.FG) > 0 || len(userCfg.Border.BG) > 0 || userCfg.Border.Columns != nil {
			baseCfg.Border = userCfg.Border
		}
		if len(userCfg.Separator.FG) > 0 || len(userCfg.Separator.BG) > 0 || userCfg.Separator.Columns != nil {
			baseCfg.Separator = userCfg.Separator
		}

	}

	cfg := baseCfg
	// Ensure symbols are initialized
	if cfg.Symbols == nil {
		cfg.Symbols = tw.NewSymbols(tw.StyleLight)
	}

	// Initialize the Colorized renderer
	f := &Colorized{
		config:  cfg,
		newLine: tw.NewLine,
		logger:  ll.New("colorized", ll.WithHandler(lh.NewMemoryHandler())).Disable(),
	}
	// Log initialization details
	f.logger.Debugf("Initialized Colorized renderer with symbols: Center=%q, Row=%q, Column=%q", f.config.Symbols.Center(), f.config.Symbols.Row(), f.config.Symbols.Column())
	f.logger.Debugf("Final ColorizedConfig.Settings.Lines: %+v", f.config.Settings.Lines)
	f.logger.Debugf("Final ColorizedConfig.Borders: %+v", f.config.Borders)
	return f
}

// Close performs cleanup (no-op in this implementation).
func (c *Colorized) Close() error {
	c.logger.Debug("Colorized.Close() called (no-op).")
	return nil
}

// Config returns the renderer's configuration as a Rendition.
func (c *Colorized) Config() tw.Rendition {
	return tw.Rendition{
		Borders:   c.config.Borders,
		Settings:  c.config.Settings,
		Symbols:   c.config.Symbols,
		Streaming: true,
	}
}

// Debug returns the accumulated debug trace messages.
func (c *Colorized) Debug() []string {
	return c.trace
}

// Footer renders the table footer with configured colors and formatting.
func (c *Colorized) Footer(footers [][]string, ctx tw.Formatting) {
	c.logger.Debugf("Starting Footer render: IsSubRow=%v, Location=%v, Pos=%s",
		ctx.IsSubRow, ctx.Row.Location, ctx.Row.Position)

	// Check if there are footers to render
	if len(footers) == 0 || len(footers[0]) == 0 {
		c.logger.Debug("Footer: No footers to render")
		return
	}

	// Render the footer line
	c.renderLine(ctx, footers[0], c.config.Footer)
	c.logger.Debug("Completed Footer render")
}

// Header renders the table header with configured colors and formatting.
func (c *Colorized) Header(headers [][]string, ctx tw.Formatting) {
	c.logger.Debugf("Starting Header render: IsSubRow=%v, Location=%v, Pos=%s, lines=%d, widths=%v",
		ctx.IsSubRow, ctx.Row.Location, ctx.Row.Position, len(headers), ctx.Row.Widths)

	// Check if there are headers to render
	if len(headers) == 0 || len(headers[0]) == 0 {
		c.logger.Debug("Header: No headers to render")
		return
	}

	// Render the header line
	c.renderLine(ctx, headers[0], c.config.Header)
	c.logger.Debug("Completed Header render")
}

// Line renders a horizontal row line with colored junctions and segments, skipping zero-width columns.
func (c *Colorized) Line(ctx tw.Formatting) {
	c.logger.Debugf("Line: Starting with Level=%v, Location=%v, IsSubRow=%v, Widths=%v", ctx.Level, ctx.Row.Location, ctx.IsSubRow, ctx.Row.Widths)

	// Initialize junction renderer
	jr := NewJunction(JunctionContext{
		Symbols:       c.config.Symbols,
		Ctx:           ctx,
		ColIdx:        0,
		BorderTint:    c.config.Border,
		SeparatorTint: c.config.Separator,
		Logger:        c.logger,
	})

	// Get sorted column indices and filter out zero-width columns
	allSortedKeys := ctx.Row.Widths.SortedKeys()
	effectiveKeys := []int{}
	for _, k := range allSortedKeys {
		if ctx.Row.Widths.Get(k) > 0 {
			effectiveKeys = append(effectiveKeys, k)
		}
	}
	c.logger.Debugf("Line: All keys=%v, Effective keys (width>0)=%v", allSortedKeys, effectiveKeys)

	// Handle case with no effective columns
	if len(effectiveKeys) == 0 {
		prefix := tw.Empty
		suffix := tw.Empty
		if c.config.Borders.Left.Enabled() {
			prefix = jr.RenderLeft()
		}
		if c.config.Borders.Right.Enabled() {
			originalLastColIdx := -1
			if len(allSortedKeys) > 0 {
				originalLastColIdx = allSortedKeys[len(allSortedKeys)-1]
			}
			suffix = jr.RenderRight(originalLastColIdx)
		}
		if prefix != tw.Empty || suffix != tw.Empty {
			c.w.Write([]byte(prefix + suffix + c.newLine))
		}
		c.logger.Debug("Line: Handled empty row/widths case (no effective keys)")
		return
	}

	prefix := tw.Empty
	if c.config.Borders.Left.Enabled() {
		prefix = jr.RenderLeft()
	}
	suffix := tw.Empty
	if c.config.Borders.Right.Enabled() {
		originalLastColIdx := allSortedKeys[len(allSortedKeys)-1]
		jr.colIdx = originalLastColIdx
		suffix = jr.RenderRight(originalLastColIdx)
	}

	columnWidth := twwidth.Width(c.config.Symbols.Column())
	line := renderHorizontalLine(horizontalLineSpec{
		jr:                jr,
		keys:              effectiveKeys,
		widths:            ctx.Row.Widths,
		prefix:            prefix,
		suffix:            suffix,
		separatorsEnabled: c.config.Settings.Separators.BetweenColumns.Enabled(),
		newline:           c.newLine,
		segment: func(keyIndex, currentColIdx, colWidth int) string {
			jr.colIdx = currentColIdx
			segment := jr.GetSegment()
			// A corner wider than the column symbol takes its extra cells
			// from the segment beside it, so the line stays as wide as the rows.
			if keyIndex == 0 && c.config.Borders.Left.Enabled() {
				colWidth -= twwidth.Width(prefix) - columnWidth
			}
			if keyIndex == len(effectiveKeys)-1 && c.config.Borders.Right.Enabled() {
				colWidth -= twwidth.Width(suffix) - columnWidth
			}
			if colWidth < 0 {
				colWidth = 0
			}
			c.logger.Debugf("Line: Drawing segment for Effective colIdx=%d, segment='%s', width=%d", currentColIdx, segment, colWidth)

			if segment == tw.Empty {
				return strings.Repeat(tw.Space, colWidth)
			}

			segmentWidth := twwidth.Width(segment)
			if segmentWidth <= 0 {
				segmentWidth = 1
			}
			repeat := 0
			if colWidth > 0 && segmentWidth > 0 {
				repeat = colWidth / segmentWidth
			}
			drawnSegment := strings.Repeat(segment, repeat)

			actualDrawnWidth := twwidth.Width(drawnSegment)
			if actualDrawnWidth < colWidth {
				missingWidth := colWidth - actualDrawnWidth
				spaces := strings.Repeat(tw.Space, missingWidth)
				if len(c.config.Border.BG) > 0 {
					spaces = Tint{BG: c.config.Border.BG}.Apply(spaces)
				}
				c.logger.Debugf("Line: colIdx=%d corrected segment width, added %d spaces", currentColIdx, missingWidth)
				return drawnSegment + spaces
			}
			if actualDrawnWidth > colWidth {
				c.logger.Debugf("Line: WARNING colIdx=%d segment draw width %d > target %d", currentColIdx, actualDrawnWidth, colWidth)
			}
			return drawnSegment
		},
		junction: func(_ int, currentColIdx, nextVisibleColIdx int) string {
			originalPrecedingCol := -1
			foundCurrent := false
			for _, k := range allSortedKeys {
				if k == currentColIdx {
					foundCurrent = true
				}
				if foundCurrent && k < nextVisibleColIdx {
					originalPrecedingCol = k
				}
				if k >= nextVisibleColIdx {
					break
				}
			}

			if originalPrecedingCol != -1 {
				jr.colIdx = originalPrecedingCol
				junction := jr.RenderJunction(originalPrecedingCol, nextVisibleColIdx)
				c.logger.Debugf("Line: Junction between visible %d (orig preceding %d) and next visible %d: '%s'", currentColIdx, originalPrecedingCol, nextVisibleColIdx, junction)
				// The rows draw the column symbol here: a junction of another
				// width gives way to the center symbol, or to the column symbol.
				if twwidth.Width(junction) != columnWidth {
					junction = c.config.Symbols.Center()
					if twwidth.Width(junction) != columnWidth {
						junction = c.config.Symbols.Column()
					}
					junction = c.config.Border.Apply(junction)
				}
				return junction
			}
			c.logger.Debugf("Line: Could not determine original preceding column for junction before visible %d", nextVisibleColIdx)
			return c.config.Separator.Apply(jr.sym.Center())
		},
	})

	c.w.Write([]byte(line))
	c.logger.Debugf("Line rendered: %s", strings.TrimSuffix(line, c.newLine))
}

// Logger sets the logger for the Colorized instance.
func (c *Colorized) Logger(logger *ll.Logger) {
	c.logger = logger.Namespace("colorized")
}

// Rendition updates the parts of ColorizedConfig that correspond to tw.Rendition
// by merging the provided newRendition. Color-specific Tints are not modified.
func (c *Colorized) Rendition(newRendition tw.Rendition) { // Method name matches interface
	c.logger.Debug("Colorized.Rendition called. Current B/Sym/Set: B:%+v, Sym:%T, S:%+v. Override: %+v", c.config.Borders, c.config.Symbols, c.config.Settings, newRendition)

	currentRenditionPart := tw.Rendition{
		Borders:  c.config.Borders,
		Symbols:  c.config.Symbols,
		Settings: c.config.Settings,
	}

	mergedRenditionPart := mergeRendition(currentRenditionPart, newRendition)

	c.config.Borders = mergedRenditionPart.Borders
	c.config.Symbols = mergedRenditionPart.Symbols
	if c.config.Symbols == nil {
		c.config.Symbols = tw.NewSymbols(tw.StyleLight)
	}
	c.config.Settings = mergedRenditionPart.Settings

	c.logger.Debugf("Colorized.Rendition updated. New B/Sym/Set: B:%+v, Sym:%T, S:%+v",
		c.config.Borders, c.config.Symbols, c.config.Settings)
}

// Reset clears the renderer's internal state, including debug traces.
func (c *Colorized) Reset() {
	c.trace = nil
	c.logger.Debugf("Reset: Cleared debug trace")
}

// Row renders a table data row with configured colors and formatting.
func (c *Colorized) Row(row []string, ctx tw.Formatting) {
	c.logger.Debugf("Starting Row render: IsSubRow=%v, Location=%v, Pos=%s, hasFooter=%v",
		ctx.IsSubRow, ctx.Row.Location, ctx.Row.Position, ctx.HasFooter)

	// Check if there is data to render
	if len(row) == 0 {
		c.logger.Debugf("Row: No data to render")
		return
	}

	// Render the row line
	c.renderLine(ctx, row, c.config.Column)
	c.logger.Debugf("Completed Row render")
}

// Start initializes the rendering process (no-op in this implementation).
func (c *Colorized) Start(w io.Writer) error {
	c.w = w
	c.logger.Debugf("Colorized.Start() called (no-op).")
	return nil
}

// formatCell formats a cell's content with color, width, padding, and alignment, handling whitespace trimming and truncation.
func (c *Colorized) formatCell(content string, width int, padding tw.Padding, align tw.Align, tint Tint) string {
	c.logger.Call(func(l *ll.Logger) {
		l.Debugf("Formatting cell: content='%s', width=%d, align=%s, paddingL='%s', paddingR='%s', tintFG=%v, tintBG=%v",
			content, width, align, padding.Left, padding.Right, tint.FG, tint.BG)
	})

	if width <= 0 {
		c.logger.Debugf("formatCell: width %d <= 0, returning empty string", width)
		return tw.Empty
	}

	parts := formatCellParts(content, width, padding, align, cellFormatOptions{})

	padLeftCharStr := parts.leftPadChar
	padRightCharStr := parts.rightPadChar
	leftAlignmentPadSpaces := parts.leftFill
	rightAlignmentPadSpaces := parts.rightFill

	coloredContent := tint.Apply(parts.content)
	coloredPadLeft := padLeftCharStr
	coloredPadRight := padRightCharStr
	coloredAlignPadLeft := leftAlignmentPadSpaces
	coloredAlignPadRight := rightAlignmentPadSpaces

	if len(tint.BG) > 0 {
		bgTint := Tint{BG: tint.BG}
		if len(tint.FG) > 0 && padLeftCharStr != tw.Space {
			coloredPadLeft = tint.Apply(padLeftCharStr)
		} else {
			coloredPadLeft = bgTint.Apply(padLeftCharStr)
		}
		if len(tint.FG) > 0 && padRightCharStr != tw.Space {
			coloredPadRight = tint.Apply(padRightCharStr)
		} else {
			coloredPadRight = bgTint.Apply(padRightCharStr)
		}
		if leftAlignmentPadSpaces != tw.Empty {
			coloredAlignPadLeft = bgTint.Apply(leftAlignmentPadSpaces)
		}
		if rightAlignmentPadSpaces != tw.Empty {
			coloredAlignPadRight = bgTint.Apply(rightAlignmentPadSpaces)
		}
	} else if len(tint.FG) > 0 {
		if padLeftCharStr != tw.Space {
			coloredPadLeft = tint.Apply(padLeftCharStr)
		}
		if padRightCharStr != tw.Space {
			coloredPadRight = tint.Apply(padRightCharStr)
		}
	}

	var sb strings.Builder
	sb.WriteString(coloredPadLeft)
	sb.WriteString(coloredAlignPadLeft)
	sb.WriteString(coloredContent)
	sb.WriteString(coloredAlignPadRight)
	sb.WriteString(coloredPadRight)
	output := sb.String()

	currentVisualWidth := twwidth.Width(output)
	if currentVisualWidth != width {
		c.logger.Debugf("formatCell MISMATCH: content='%s', target_w=%d. Calculated parts width = %d. String: '%s'",
			content, width, currentVisualWidth, output)
		output = fitCellWidth(output, width, align, false, func(spaces string) string {
			if len(tint.BG) > 0 {
				return Tint{BG: tint.BG}.Apply(spaces)
			}
			return spaces
		})
		c.logger.Debugf("formatCell Post-Correction: Target %d, New Visual width %d. Output: '%s'", width, twwidth.Width(output), output)
	}

	c.logger.Call(func(l *ll.Logger) {
		l.Debugf("Formatted cell final result: '%s' (target width %d, display width %d)", output, width, twwidth.Width(output))
	})
	return output
}

// renderLine renders a single line (header, row, or footer) with colors, handling merges and separators.
func (c *Colorized) renderLine(ctx tw.Formatting, _ []string, tint Tint) {
	numCols := maxColumnCount(ctx.Row.Current)
	if len(ctx.Row.Current) == 0 {
		numCols = maxColumnCount(ctx.Row.Widths)
	}

	prefix := tw.Empty
	if c.config.Borders.Left.Enabled() {
		prefix = c.config.Border.Apply(c.config.Symbols.Column())
	}
	suffix := tw.Empty
	if c.config.Borders.Right.Enabled() {
		suffix = c.config.Border.Apply(c.config.Symbols.Column())
	}
	separator := tw.Empty
	if c.config.Settings.Separators.BetweenColumns.Enabled() {
		separator = c.config.Separator.Apply(c.config.Symbols.Column())
	}
	separatorWidth := columnSeparatorWidth(c.config.Settings, c.config.Symbols)

	renderContentLine(c.w, contentLineOptions{
		logger:    c.logger,
		logPrefix: "renderLine",
		ctx:       ctx,
		numCols:   numCols,
		widths:    ctx.Row.Widths,

		prefix:            prefix,
		suffix:            suffix,
		separator:         separator,
		separatorsEnabled: c.config.Settings.Separators.BetweenColumns.Enabled(),
		separatorWidth:    separatorWidth,
		newline:           c.newLine,

		skipZeroWidthColumns: true,
		rawMissingCells:      true,
		blankNonStartMerges:  true,
		callbacks: contentLineCallbacks{
			resolveWidth: func(colIdx, span int, _ tw.CellContext, _ bool) int {
				return horizontalMergeWidth(ctx.NormalizedWidths, colIdx, span, horizontalMergeWidthOptions{
					columnLimit:             numCols,
					separatorWidth:          separatorWidth,
					separatorAfterZeroWidth: true,
					clampNegative:           true,
				})
			},
			padding: func(cell tw.CellContext, _ bool) tw.Padding {
				return cell.Padding
			},
			format: func(colIdx int, _ tw.CellContext, content string, width int, padding tw.Padding, align tw.Align) string {
				cellTint := tint
				if colIdx < len(tint.Columns) {
					columnTint := tint.Columns[colIdx]
					if len(columnTint.FG) > 0 || len(columnTint.BG) > 0 {
						cellTint = columnTint
					}
				}
				return c.formatCell(content, width, padding, align, cellTint)
			},
			missing: func(width int) string {
				spaces := strings.Repeat(tw.Space, width)
				if len(tint.BG) > 0 {
					return Tint{BG: tint.BG}.Apply(spaces)
				}
				return spaces
			},
		},
	})
}
