package renderer

import (
	"io"
	"strings"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

// Ensure Blueprint implements tw.Renditioning
var _ tw.Renditioning = (*Ocean)(nil)

// OceanConfig defines configuration specific to the Ocean renderer.
type OceanConfig struct{}

// Ocean is a streaming table renderer that writes ASCII tables.
type Ocean struct {
	config                tw.Rendition
	oceanConfig           OceanConfig
	fixedWidths           tw.Mapper[int, int]
	widthsFinalized       bool
	tableOutputStarted    bool
	headerContentRendered bool // True if actual header *content* has been rendered by Ocean.Header
	logger                *ll.Logger
	w                     io.Writer
}

func NewOcean(oceanConfig ...OceanConfig) *Ocean {
	cfg := defaultOceanRendererConfig()
	oCfg := OceanConfig{}
	if len(oceanConfig) > 0 {
		// Apply user-provided OceanConfig if necessary
	}
	r := &Ocean{
		config:      cfg,
		oceanConfig: oCfg,
		fixedWidths: tw.NewMapper[int, int](),
		logger:      ll.New("ocean").Disable(),
	}
	r.resetState()
	return r
}

func (o *Ocean) Close() error {
	o.logger.Debug("Ocean.Close() called.")
	o.resetState()
	return nil
}

func (o *Ocean) Config() tw.Rendition {
	return o.config
}

func (o *Ocean) Footer(footers [][]string, ctx tw.Formatting) {
	o.logger.Debugf("Ocean.Footer called: IsSubRow=%v, Location=%v, NumLines=%d", ctx.IsSubRow, ctx.Row.Location, len(footers))

	if !o.widthsFinalized {
		o.tryFinalizeWidths(ctx)
		o.logger.Warn("Ocean.Footer: Widths finalized at Footer stage (unusual).")
	}
	if !o.widthsFinalized {
		o.logger.Error("Ocean.Footer: Cannot render content, widths are not finalized.")
		return
	}

	if len(footers) > 0 && len(footers[0]) > 0 {
		for i, footerLineData := range footers {
			currentLineCtx := ctx
			currentLineCtx.Row.Widths = o.fixedWidths
			if i > 0 {
				currentLineCtx.IsSubRow = true
			}
			o.renderContentLine(currentLineCtx, footerLineData)
			o.tableOutputStarted = true
		}
	} else {
		o.logger.Debug("Ocean.Footer: No actual footer content lines to render.")
	}
}

func (o *Ocean) Header(headers [][]string, ctx tw.Formatting) {
	o.logger.Debugf("Ocean.Header called: IsSubRow=%v, Location=%v, NumLines=%d", ctx.IsSubRow, ctx.Row.Location, len(headers))

	if !o.widthsFinalized {
		o.tryFinalizeWidths(ctx)
	}

	if !o.widthsFinalized {
		o.logger.Error("Ocean.Header: Cannot render content, widths are not finalized.")
		return
	}

	if len(headers) > 0 && len(headers[0]) > 0 {
		for i, headerLineData := range headers {
			currentLineCtx := ctx
			currentLineCtx.Row.Widths = o.fixedWidths
			if i > 0 {
				currentLineCtx.IsSubRow = true
			}
			o.renderContentLine(currentLineCtx, headerLineData)
			o.tableOutputStarted = true // Content was written
		}
		o.headerContentRendered = true
	} else {
		o.logger.Debug("Ocean.Header: No actual header content lines to render.")
	}
}

func (o *Ocean) Line(ctx tw.Formatting) {
	if !o.widthsFinalized {
		o.tryFinalizeWidths(ctx)
		if !o.widthsFinalized {
			o.logger.Error("Ocean.Line: Called but widths could not be finalized. Skipping line rendering.")
			return
		}
	}

	// Ensure Line uses the consistent fixedWidths for drawing
	ctx.Row.Widths = o.fixedWidths
	o.logger.Debugf("Ocean.Line DRAWING: Level=%v, Loc=%s, Pos=%s, IsSubRow=%t, WidthsLen=%d", ctx.Level, ctx.Row.Location, ctx.Row.Position, ctx.IsSubRow, ctx.Row.Widths.Len())

	jr := NewJunction(JunctionContext{
		Symbols:       o.config.Symbols,
		Ctx:           ctx,
		ColIdx:        0,
		Logger:        o.logger,
		BorderTint:    Tint{},
		SeparatorTint: Tint{},
	})

	// A zero-width column is hidden: it draws no segment, and must not leave
	// a junction of its own behind either.
	sortedColIndices := o.visibleColumns()

	if len(sortedColIndices) == 0 {
		drewEmptyBorders := false
		line := tw.Empty
		if o.config.Borders.Left.Enabled() {
			line += jr.RenderLeft()
			drewEmptyBorders = true
		}
		if o.config.Borders.Right.Enabled() {
			line += jr.RenderRight(-1)
			drewEmptyBorders = true
		}
		if drewEmptyBorders {
			line += tw.NewLine
			o.w.Write([]byte(line))
			o.logger.Debug("Line: Drew empty table borders based on Line call.")
		} else {
			o.logger.Debug("Line: Handled empty table case (no columns, no borders).")
		}
		o.tableOutputStarted = drewEmptyBorders // A line counts as output
		return
	}

	prefix := tw.Empty
	if o.config.Borders.Left.Enabled() {
		prefix = jr.RenderLeft()
	}
	suffix := tw.Empty
	if o.config.Borders.Right.Enabled() {
		lastColIdx := sortedColIndices[len(sortedColIndices)-1]
		suffix = jr.RenderRight(lastColIdx)
	}

	columnWidth := twwidth.Width(o.config.Symbols.Column())
	line := renderHorizontalLine(horizontalLineSpec{
		jr:                jr,
		keys:              sortedColIndices,
		widths:            o.fixedWidths,
		prefix:            prefix,
		suffix:            suffix,
		separatorsEnabled: o.config.Settings.Separators.BetweenColumns.Enabled(),
		newline:           tw.NewLine,
		segment: func(keyIndex, colIdx, colVisualWidth int) string {
			jr.colIdx = colIdx
			if colVisualWidth <= 0 {
				// Still need to consider separators after zero-width columns
				return tw.Empty
			}
			// A corner wider than the column symbol takes its extra cells
			// from the segment beside it, so the line stays as wide as the rows.
			if keyIndex == 0 && o.config.Borders.Left.Enabled() {
				colVisualWidth -= twwidth.Width(prefix) - columnWidth
			}
			if keyIndex == len(sortedColIndices)-1 && o.config.Borders.Right.Enabled() {
				colVisualWidth -= twwidth.Width(suffix) - columnWidth
			}
			// An empty segment leaves vertically merged cells open across
			// the separator line.
			return fillLineSegment(jr.GetSegment(), colVisualWidth)
		},
		junction: func(_ int, colIdx, nextColIdx int) string {
			jr.colIdx = colIdx
			return fitLineJunction(o.config.Symbols, jr.RenderJunction(colIdx, nextColIdx))
		},
	})

	o.w.Write([]byte(line))
	o.tableOutputStarted = true
	o.logger.Debugf("Line rendered by explicit call: %s", strings.TrimSuffix(line, tw.NewLine))
}

func (o *Ocean) Logger(logger *ll.Logger) {
	o.logger = logger.Namespace("ocean")
}

func (o *Ocean) Rendition(config tw.Rendition) {
	o.config = mergeRendition(o.config, config)
	o.logger.Debugf("Ocean.Rendition updated. New internal config: %+v", o.config)
}

func (o *Ocean) Row(row []string, ctx tw.Formatting) {
	o.logger.Debugf("Ocean.Row called: IsSubRow=%v, Location=%v, DataItems=%d", ctx.IsSubRow, ctx.Row.Location, len(row))

	if !o.widthsFinalized {
		o.tryFinalizeWidths(ctx)
	}
	if !o.widthsFinalized {
		o.logger.Error("Ocean.Row: Cannot render content, widths are not finalized.")
		return
	}

	ctx.Row.Widths = o.fixedWidths
	o.renderContentLine(ctx, row)
	o.tableOutputStarted = true
}

func (o *Ocean) Start(w io.Writer) error {
	o.w = w
	o.logger.Debug("Start() called.")
	o.resetState()
	// Top border is drawn by the first component (Header or Row) that has widths
	// OR by an explicit Line() call from table.go's batch renderer.
	return nil
}

func (o *Ocean) formatCellContent(content string, cellVisualWidth int, padding tw.Padding, align tw.Align) string {
	if cellVisualWidth <= 0 {
		return tw.Empty
	}

	// The column widths count the padding as it is configured, so an empty
	// padding takes no cell. Drawing it as a space would take that cell from
	// the content and cut the text short.
	parts := formatCellParts(content, cellVisualWidth, padding, align, cellFormatOptions{
		fillAlignmentWithSpace: true,
	})
	raw := parts.String()
	if currentFormattedWidth := twwidth.Width(raw); currentFormattedWidth > cellVisualWidth {
		o.logger.Warnf("formatCellContent: Final string '%s' (width %d) exceeded target %d. Force truncated.", raw, currentFormattedWidth, cellVisualWidth)
	}
	return fitCellWidth(raw, cellVisualWidth, align, true, nil)
}

func (o *Ocean) renderContentLine(ctx tw.Formatting, lineData []string) {
	if !o.widthsFinalized || o.fixedWidths.Len() == 0 {
		o.logger.Error("renderContentLine: Cannot render, fixedWidths not set or empty.")
		return
	}

	prefix := tw.Empty
	if o.config.Borders.Left.Enabled() {
		prefix = o.config.Symbols.Column()
	}
	suffix := tw.Empty
	if o.config.Borders.Right.Enabled() {
		suffix = o.config.Symbols.Column()
	}
	separator := tw.Empty
	if o.config.Settings.Separators.BetweenColumns.Enabled() {
		separator = o.config.Symbols.Column()
	}
	separatorWidth := columnSeparatorWidth(o.config.Settings, o.config.Symbols)

	renderContentLine(o.w, contentLineOptions{
		logger:    o.logger,
		logPrefix: "renderContentLine",
		ctx:       ctx,
		columns:   o.fixedWidths.SortedKeys(),
		widths:    o.fixedWidths,
		lineData:  lineData,

		prefix:            prefix,
		suffix:            suffix,
		separator:         separator,
		separatorsEnabled: o.config.Settings.Separators.BetweenColumns.Enabled(),
		separatorWidth:    separatorWidth,
		newline:           tw.NewLine,

		skipZeroWidthColumns:    true,
		mergeWidthEveryPosition: true,
		callbacks: contentLineCallbacks{
			resolveWidth: func(colIdx, span int, _ tw.CellContext, _ bool) int {
				return horizontalMergeWidth(o.fixedWidths, colIdx, span, horizontalMergeWidthOptions{
					separatorWidth: separatorWidth,
				})
			},
			padding: func(cell tw.CellContext, hasCell bool) tw.Padding {
				// A cell brings the padding its width was measured with,
				// also when that padding is empty.
				if hasCell {
					return cell.Padding
				}
				return tw.Padding{Left: tw.Space, Right: tw.Space}
			},
			format: func(_ int, _ tw.CellContext, content string, width int, padding tw.Padding, align tw.Align) string {
				return o.formatCellContent(content, width, padding, align)
			},
		},
	})
}

// visibleColumns returns the column indices that have a width, in order.
func (o *Ocean) visibleColumns() []int {
	keys := o.fixedWidths.SortedKeys()
	visible := make([]int, 0, len(keys))
	for _, k := range keys {
		if o.fixedWidths.Get(k) > 0 {
			visible = append(visible, k)
		}
	}
	return visible
}

func (o *Ocean) resetState() {
	o.fixedWidths = tw.NewMapper[int, int]()
	o.widthsFinalized = false
	o.tableOutputStarted = false
	o.headerContentRendered = false
	o.logger.Debug("State reset.")
}

func (o *Ocean) tryFinalizeWidths(ctx tw.Formatting) {
	if o.widthsFinalized {
		return
	}
	// Row.Widths folds merged columns into one, and these widths serve every row.
	widths := ctx.NormalizedWidths
	if widths.Len() == 0 {
		widths = ctx.Row.Widths
	}
	if widths.Len() > 0 {
		o.fixedWidths = widths.Clone()
		o.widthsFinalized = true
		o.logger.Debugf("Widths finalized from context: %v", o.fixedWidths)
	} else {
		o.logger.Warn("Attempted to finalize widths, but no width data in context.")
	}
}
