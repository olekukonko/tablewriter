package renderer

import (
	"fmt"
	"html"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/pkg/twwidth"
	"github.com/olekukonko/tablewriter/tw"
)

const (
	sectionTypeFooter = 2
	sectionTypeHeader = 0
	sectionTypeRow    = 1
)

var svgANSI = twwidth.Filter()

// SVGConfig holds configuration for the SVG renderer.
// Fields include font, colors, padding, and merge rendering options.
// Used to customize SVG output appearance and behavior.
type SVGConfig struct {
	FontFamily              string  // e.g., "Arial, sans-serif"
	FontSize                float64 // Base font size in SVG units
	LineHeightFactor        float64 // Factor for line height (e.g., 1.2)
	Padding                 float64 // Padding inside cells
	StrokeWidth             float64 // Line width for borders
	StrokeColor             string  // Color for strokes (e.g., "black")
	HeaderBG                string  // Background color for header
	RowBG                   string  // Background color for rows
	RowAltBG                string  // Alternating row background color
	FooterBG                string  // Background color for footer
	HeaderColor             string  // Text color for header
	RowColor                string  // Text color for rows
	FooterColor             string  // Text color for footer
	ApproxCharWidthFactor   float64 // Char width relative to FontSize
	MinColWidth             float64 // Minimum column width
	RenderTWConfigOverrides bool    // Override SVG alignments with tablewriter
	Debug                   bool    // Enable debug logging
	ScaleFactor             float64 // Scaling factor for SVG
}

// SVG implements tw.Renderer for SVG output.
// Manages SVG element generation and merge tracking.
type SVG struct {
	config SVGConfig
	trace  []string

	allVisualLineData [][][]string      // [section][line][cell]
	allVisualLineCtx  [][]tw.Formatting // [section][line]Formatting

	autoHidden          []bool
	caption             tw.Caption
	maxCols             int
	calculatedColWidths []float64
	svgElements         strings.Builder
	currentY            float64
	dataRowCounter      int
	vMergeTrack         map[int]int // Tracks vertical merge spans
	numVisualRowsDrawn  int
	logger              *ll.Logger
	w                   io.Writer

	// Border segments covered by a merged cell, which Close must not draw.
	// hGaps keys are {row boundary, column}; vGaps keys are {column boundary, row}.
	hGaps map[[2]int]bool
	vGaps map[[2]int]bool
}

// NewSVG creates a new SVG renderer with configuration.
// Parameter configs provides optional SVGConfig; defaults used if empty.
// Returns a configured SVG instance.
func NewSVG(configs ...SVGConfig) *SVG {
	cfg := SVGConfig{
		FontFamily:              "sans-serif",
		FontSize:                12.0,
		LineHeightFactor:        1.4,
		Padding:                 5.0,
		StrokeWidth:             1.0,
		StrokeColor:             "black",
		HeaderBG:                "#F0F0F0",
		RowBG:                   "white",
		RowAltBG:                "#F9F9F9",
		FooterBG:                "#F0F0F0",
		HeaderColor:             "black",
		RowColor:                "black",
		FooterColor:             "black",
		ApproxCharWidthFactor:   0.6,
		MinColWidth:             30.0,
		ScaleFactor:             1.0,
		RenderTWConfigOverrides: true,
		Debug:                   false,
	}
	if len(configs) > 0 {
		userCfg := configs[0]
		if userCfg.FontFamily != tw.Empty {
			cfg.FontFamily = userCfg.FontFamily
		}
		if userCfg.FontSize > 0 {
			cfg.FontSize = userCfg.FontSize
		}
		if userCfg.LineHeightFactor > 0 {
			cfg.LineHeightFactor = userCfg.LineHeightFactor
		}
		if userCfg.Padding > 0 {
			cfg.Padding = userCfg.Padding
		}
		if userCfg.StrokeWidth > 0 {
			cfg.StrokeWidth = userCfg.StrokeWidth
		}
		if userCfg.StrokeColor != tw.Empty {
			cfg.StrokeColor = userCfg.StrokeColor
		}
		if userCfg.HeaderBG != tw.Empty {
			cfg.HeaderBG = userCfg.HeaderBG
		}
		if userCfg.RowBG != tw.Empty {
			cfg.RowBG = userCfg.RowBG
		}
		if userCfg.RowAltBG != tw.Empty {
			cfg.RowAltBG = userCfg.RowAltBG
		}
		if userCfg.FooterBG != tw.Empty {
			cfg.FooterBG = userCfg.FooterBG
		}
		if userCfg.HeaderColor != tw.Empty {
			cfg.HeaderColor = userCfg.HeaderColor
		}
		if userCfg.RowColor != tw.Empty {
			cfg.RowColor = userCfg.RowColor
		}
		if userCfg.FooterColor != tw.Empty {
			cfg.FooterColor = userCfg.FooterColor
		}
		if userCfg.ApproxCharWidthFactor > 0 {
			cfg.ApproxCharWidthFactor = userCfg.ApproxCharWidthFactor
		}
		if userCfg.MinColWidth > 0 {
			cfg.MinColWidth = userCfg.MinColWidth
		}
		if userCfg.ScaleFactor > 0 {
			cfg.ScaleFactor = userCfg.ScaleFactor
		}
		cfg.RenderTWConfigOverrides = userCfg.RenderTWConfigOverrides
		cfg.Debug = userCfg.Debug
	}
	r := &SVG{
		config:            cfg,
		trace:             make([]string, 0, 50),
		allVisualLineData: make([][][]string, 3),
		allVisualLineCtx:  make([][]tw.Formatting, 3),
		vMergeTrack:       make(map[int]int),
		logger:            ll.New("svg").Disable(),
	}
	for i := 0; i < 3; i++ {
		r.allVisualLineData[i] = make([][]string, 0)
		r.allVisualLineCtx[i] = make([]tw.Formatting, 0)
	}
	return r
}

// Close finalizes SVG rendering and writes output.
// Parameter w is the output w.
// Returns an error if writing fails.
func (s *SVG) Close() error {
	s.debug("Finalizing SVG output")
	s.calculateAllColumnWidths()
	s.renderBufferedData()
	empty := (s.numVisualRowsDrawn == 0 && s.maxCols == 0) || (s.maxCols > 0 && s.visibleColumnCount() == 0)
	if empty && s.caption.Text == "" {
		fmt.Fprintf(s.w, `<svg xmlns="http://www.w3.org/2000/svg" width="%.2f" height="%.2f"></svg>`, s.config.StrokeWidth*2, s.config.StrokeWidth*2)
		return nil
	}
	totalWidth := s.config.StrokeWidth
	if len(s.calculatedColWidths) > 0 {
		for i, cw := range s.calculatedColWidths {
			if s.isAutoHidden(i) {
				continue
			}
			colWidth := cw
			if colWidth <= 0 {
				colWidth = s.config.MinColWidth
			}
			totalWidth += colWidth + s.config.StrokeWidth
		}
	} else if s.maxCols > 0 {
		for i := 0; i < s.maxCols; i++ {
			totalWidth += s.config.MinColWidth + s.config.StrokeWidth
		}
	} else {
		totalWidth = s.config.StrokeWidth * 2
	}
	totalHeight := s.currentY
	singleVisualRowHeight := s.config.FontSize*s.config.LineHeightFactor + (2 * s.config.Padding)
	if s.numVisualRowsDrawn == 0 {
		if s.maxCols > 0 {
			totalHeight = s.config.StrokeWidth + singleVisualRowHeight + s.config.StrokeWidth
		} else {
			totalHeight = s.config.StrokeWidth * 2
		}
	}
	if empty { // only the caption is left to draw
		totalWidth, totalHeight = 0, 0
	}

	// The caption goes inside the <svg> element, above or below the table,
	// which is as wide as the wider of the two.
	svgWidth, svgHeight := totalWidth, totalHeight
	var captionLines []string
	captionLineHeight := s.config.FontSize * s.config.LineHeightFactor
	captionHeight := 0.0
	captionTop := s.caption.Spot >= tw.SpotTopLeft && s.caption.Spot <= tw.SpotTopRight
	if s.caption.Text != "" {
		text := svgValidText(svgANSI.ReplaceAllLiteralString(s.caption.Text, tw.Empty))
		captionLines = strings.Split(text, tw.NewLine)
		captionHeight = float64(len(captionLines))*captionLineHeight + 2*s.config.Padding
		for _, line := range captionLines {
			svgWidth = max(svgWidth, s.estimateTextWidth(line)+2*s.config.Padding)
		}
		svgHeight += captionHeight
	}

	fmt.Fprintf(s.w, `<svg xmlns="http://www.w3.org/2000/svg" width="%.2f" height="%.2f" font-family="%s" font-size="%.2f">`,
		svgWidth, svgHeight, html.EscapeString(s.config.FontFamily), s.config.FontSize)
	fmt.Fprintln(s.w)
	fmt.Fprintln(s.w, "<style>text { stroke: none; }</style>")
	if captionTop && captionHeight > 0 {
		fmt.Fprintf(s.w, `  <g transform="translate(0,%.2f)">%s`, captionHeight, "\n")
	}
	if _, err := io.WriteString(s.w, s.svgElements.String()); err != nil {
		fmt.Fprintln(s.w, `</svg>`)
		return fmt.Errorf("failed to write SVG elements: %w", err)
	}
	if !empty && (s.maxCols > 0 || s.numVisualRowsDrawn > 0) {
		fmt.Fprintf(s.w, `  <g class="table-borders" stroke="%s" stroke-width="%.2f" stroke-linecap="square">`,
			html.EscapeString(s.config.StrokeColor), s.config.StrokeWidth)
		fmt.Fprintln(s.w)
		yPos := s.config.StrokeWidth / 2.0
		borderRowsToDraw := s.numVisualRowsDrawn
		if borderRowsToDraw == 0 && s.maxCols > 0 {
			borderRowsToDraw = 1
		}
		var visibleOrig []int
		var visibleWidths []float64
		for i, width := range s.calculatedColWidths {
			if s.isAutoHidden(i) {
				continue
			}
			visibleOrig = append(visibleOrig, i)
			visibleWidths = append(visibleWidths, width)
		}
		colX := make([]float64, len(visibleWidths)+1)
		colX[0] = s.config.StrokeWidth / 2.0
		for i, width := range visibleWidths {
			colX[i+1] = colX[i] + width + s.config.StrokeWidth
		}
		for i := 0; i <= borderRowsToDraw; i++ {
			// Leave out the segments that would cross a vertically merged cell.
			// The outer border is always drawn in full.
			outer := i == 0 || i == borderRowsToDraw
			for start := 0; start < len(visibleWidths); {
				if !outer && s.hGaps[[2]int{i, visibleOrig[start]}] {
					start++
					continue
				}
				end := start
				for end < len(visibleWidths) && (outer || !s.hGaps[[2]int{i, visibleOrig[end]}]) {
					end++
				}
				fmt.Fprintf(s.w, `    <line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" />%s`,
					colX[start], yPos, colX[end], yPos, "\n")
				start = end
			}
			if i < borderRowsToDraw {
				yPos += singleVisualRowHeight + s.config.StrokeWidth
			}
		}
		xPos := s.config.StrokeWidth / 2.0
		borderLineStartY := s.config.StrokeWidth / 2.0
		borderLineEndY := totalHeight - (s.config.StrokeWidth / 2.0)
		rowStep := singleVisualRowHeight + s.config.StrokeWidth
		for visualColIdx := 0; visualColIdx <= len(visibleWidths); visualColIdx++ {
			// Leave out the segments that would cross a horizontally merged cell.
			outer := visualColIdx == 0 || visualColIdx == len(visibleWidths)
			for start := 0; start < borderRowsToDraw; {
				if !outer && s.vGaps[[2]int{visibleOrig[visualColIdx], start}] {
					start++
					continue
				}
				end := start
				for end < borderRowsToDraw && (outer || !s.vGaps[[2]int{visibleOrig[visualColIdx], end}]) {
					end++
				}
				y1 := borderLineStartY + float64(start)*rowStep
				y2 := borderLineStartY + float64(end)*rowStep
				if end == borderRowsToDraw {
					y2 = borderLineEndY
				}
				fmt.Fprintf(s.w, `    <line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" />%s`,
					xPos, y1, xPos, y2, "\n")
				start = end
			}
			if visualColIdx < len(visibleWidths) {
				xPos += visibleWidths[visualColIdx] + s.config.StrokeWidth
			}
		}
		fmt.Fprintln(s.w, "  </g>")
	}
	if captionTop && captionHeight > 0 {
		fmt.Fprintln(s.w, "  </g>")
	}
	if len(captionLines) > 0 {
		x, anchor := svgWidth/2, "middle"
		switch s.caption.Align {
		case tw.AlignLeft:
			x, anchor = s.config.Padding, "start"
		case tw.AlignRight:
			x, anchor = svgWidth-s.config.Padding, "end"
		}
		y := s.config.Padding + captionLineHeight/2
		if !captionTop {
			y += totalHeight
		}
		for _, line := range captionLines {
			fmt.Fprintf(s.w, `  <text x="%.2f" y="%.2f" fill="%s" text-anchor="%s" dominant-baseline="middle">%s</text>%s`,
				x, y, html.EscapeString(s.config.RowColor), anchor, html.EscapeString(line), "\n")
			y += captionLineHeight
		}
	}
	fmt.Fprintln(s.w, `</svg>`)
	return nil
}

// WriteCaption keeps the caption for Close to draw inside the <svg> element,
// as text printed around it leaves a file that is not well formed XML.
func (s *SVG) WriteCaption(caption tw.Caption) error {
	s.caption = caption
	return nil
}

// Config returns the renderer's configuration.
// No parameters are required.
// Returns a Rendition with border and debug settings.
func (s *SVG) Config() tw.Rendition {
	return tw.Rendition{
		Borders:   tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On},
		Symbols:   tw.NewSymbols(tw.StyleNone),
		Settings:  tw.Settings{},
		Streaming: false,
	}
}

// Debug returns the renderer's debug trace.
// No parameters are required.
// Returns a slice of debug messages.
func (s *SVG) Debug() []string {
	return s.trace
}

// Footer buffers footer lines for SVG rendering.
// Parameters include w (w), footers (lines), and ctx (formatting).
// No return value; stores data for later rendering.
func (s *SVG) Footer(footers [][]string, ctx tw.Formatting) {
	s.debug("Buffering %d footer lines", len(footers))
	for i, line := range footers {
		currentCtx := ctx
		currentCtx.IsSubRow = (i > 0)
		s.storeVisualLine(sectionTypeFooter, line, currentCtx)
	}
}

// Header buffers header lines for SVG rendering.
// Parameters include w (w), headers (lines), and ctx (formatting).
// No return value; stores data for later rendering.
func (s *SVG) Header(headers [][]string, ctx tw.Formatting) {
	s.debug("Buffering %d header lines", len(headers))
	for i, line := range headers {
		currentCtx := ctx
		currentCtx.IsSubRow = i > 0
		s.storeVisualLine(sectionTypeHeader, line, currentCtx)
	}
}

// Line handles border rendering (ignored in SVG renderer).
// Parameters include w (w) and ctx (formatting).
// No return value; SVG borders are drawn in Close.
func (s *SVG) Line(ctx tw.Formatting) {
	s.debug("Line rendering ignored")
}

func (s *SVG) Logger(logger *ll.Logger) {
	s.logger = logger.Namespace("svg")
}

// Reset clears the renderer's internal state.
// No parameters are required.
// No return value; prepares for new rendering.
func (s *SVG) Reset() {
	s.debug("Resetting state")
	s.trace = make([]string, 0, 50)
	for i := 0; i < 3; i++ {
		s.allVisualLineData[i] = s.allVisualLineData[i][:0]
		s.allVisualLineCtx[i] = s.allVisualLineCtx[i][:0]
	}
	s.autoHidden = nil
	s.caption = tw.Caption{}
	s.maxCols = 0
	s.calculatedColWidths = nil
	s.svgElements.Reset()
	s.currentY = 0
	s.dataRowCounter = 0
	s.vMergeTrack = make(map[int]int)
	s.numVisualRowsDrawn = 0
}

// Row buffers a row line for SVG rendering.
// Parameters include w (w), rowLine (cells), and ctx (formatting).
// No return value; stores data for later rendering.
func (s *SVG) Row(rowLine []string, ctx tw.Formatting) {
	s.debug("Buffering row line, IsSubRow: %v", ctx.IsSubRow)
	s.storeVisualLine(sectionTypeRow, rowLine, ctx)
}

// Start initializes SVG rendering.
// Parameter w is the output w.
// Returns nil; prepares internal state.
func (s *SVG) Start(w io.Writer) error {
	s.w = w
	s.debug("Starting SVG rendering")
	s.Reset()
	return nil
}

// SetAutoHiddenColumns receives the batch AutoHide mask after Start.
// Hidden columns are not drawn. Wrappers must forward this method to support
// AutoHide. Explicit zero widths alone do not hide columns.
func (s *SVG) SetAutoHiddenColumns(hidden []bool) {
	s.autoHidden = append([]bool(nil), hidden...)
}

func (s *SVG) isAutoHidden(col int) bool {
	return col >= 0 && col < len(s.autoHidden) && s.autoHidden[col]
}

func (s *SVG) visibleColumnCount() int {
	count := 0
	for i := 0; i < s.maxCols; i++ {
		if !s.isAutoHidden(i) {
			count++
		}
	}
	return count
}

// calculateAllColumnWidths computes column widths based on content and merges.
// Uses content length and merge spans; handles horizontal merges by distributing width.
func (s *SVG) calculateAllColumnWidths() {
	s.debug("Calculating column widths")
	tempMaxCols := 0
	for sectionIdx := 0; sectionIdx < 3; sectionIdx++ {
		for lineIdx, lineCtx := range s.allVisualLineCtx[sectionIdx] {
			fallback := 0
			if lineIdx < len(s.allVisualLineData[sectionIdx]) {
				fallback = len(s.allVisualLineData[sectionIdx][lineIdx])
			}
			colCount := columnCountFromCells(lineCtx.Row.Current, fallback)
			s.debug("Section %d, line %d: Columns = %d", sectionIdx, lineIdx, colCount)
			if colCount > tempMaxCols {
				tempMaxCols = colCount
			}
		}
	}
	s.maxCols = tempMaxCols
	s.debug("Max columns: %d", s.maxCols)
	if s.maxCols == 0 {
		s.calculatedColWidths = []float64{}
		return
	}
	s.calculatedColWidths = make([]float64, s.maxCols)
	for i := range s.calculatedColWidths {
		if s.isAutoHidden(i) {
			s.calculatedColWidths[i] = 0
		} else {
			s.calculatedColWidths[i] = s.config.MinColWidth
		}
	}

	visibleCountInSpan := func(start, span int) int {
		count := 0
		for i := start; i < start+span && i < len(s.calculatedColWidths); i++ {
			if !s.isAutoHidden(i) {
				count++
			}
		}
		return count
	}

	// Structure to track max width for each merge group
	type mergeKey struct {
		startCol int
		span     int
	}
	maxMergeWidths := make(map[mergeKey]float64)

	processSectionForWidth := func(sectionIdx int) {
		for lineIdx, visualLineData := range s.allVisualLineData[sectionIdx] {
			if lineIdx >= len(s.allVisualLineCtx[sectionIdx]) {
				s.debug("Warning: Missing context for section %d line %d", sectionIdx, lineIdx)
				continue
			}
			lineCtx := s.allVisualLineCtx[sectionIdx][lineIdx]
			currentTableCol := 0
			for currentTableCol < len(visualLineData) && currentTableCol < s.maxCols {
				cellContent := visualLineData[currentTableCol]
				cellCtx := tw.CellContext{}
				if lineCtx.Row.Current != nil {
					if c, ok := lineCtx.Row.Current[currentTableCol]; ok {
						cellCtx = c
					}
				}
				hSpan := 1
				if cellCtx.Merge.Horizontal.Present {
					if cellCtx.Merge.Horizontal.Start {
						hSpan = cellCtx.Merge.Horizontal.Span
						if hSpan <= 0 {
							hSpan = 1
						}
					} else {
						currentTableCol++
						continue
					}
				}
				textPixelWidth := s.estimateTextWidth(cellContent)
				contentAndPaddingWidth := textPixelWidth + (2 * s.config.Padding)
				if hSpan == 1 {
					if !s.isAutoHidden(currentTableCol) && currentTableCol < len(s.calculatedColWidths) && contentAndPaddingWidth > s.calculatedColWidths[currentTableCol] {
						s.calculatedColWidths[currentTableCol] = contentAndPaddingWidth
					}
				} else if visibleCount := visibleCountInSpan(currentTableCol, hSpan); visibleCount > 0 {
					totalMergedWidth := contentAndPaddingWidth + (float64(visibleCount-1) * s.config.Padding * 2)
					if totalMergedWidth < s.config.MinColWidth*float64(visibleCount) {
						totalMergedWidth = s.config.MinColWidth * float64(visibleCount)
					}
					if currentTableCol < len(s.calculatedColWidths) {
						key := mergeKey{currentTableCol, hSpan}
						if currentWidth, ok := maxMergeWidths[key]; ok {
							if totalMergedWidth > currentWidth {
								maxMergeWidths[key] = totalMergedWidth
							}
						} else {
							maxMergeWidths[key] = totalMergedWidth
						}
						s.debug("Horizontal merge at col %d, span %d: Total width %.2f", currentTableCol, hSpan, totalMergedWidth)
					}
				}
				currentTableCol += hSpan
			}
		}
	}
	processSectionForWidth(sectionTypeHeader)
	processSectionForWidth(sectionTypeRow)
	processSectionForWidth(sectionTypeFooter)

	// Spanned columns keep the widths their own cells need. A merge only widens
	// them, evenly, when its content needs more than they already add up to.
	mergeKeys := make([]mergeKey, 0, len(maxMergeWidths))
	for key := range maxMergeWidths {
		mergeKeys = append(mergeKeys, key)
	}
	// Apply inner constraints before enclosing ones, with a stable order for
	// overlaps of the same size.
	slices.SortFunc(mergeKeys, func(a, b mergeKey) int {
		if a.span != b.span {
			return a.span - b.span
		}
		return a.startCol - b.startCol
	})

	for _, key := range mergeKeys {
		need := maxMergeWidths[key]
		end := min(key.startCol+key.span, len(s.calculatedColWidths))
		spannedSum := 0.0
		visibleCount := 0
		for i := key.startCol; i < end; i++ {
			if s.isAutoHidden(i) {
				continue
			}
			visibleCount++
			spannedSum += s.calculatedColWidths[i]
		}
		if visibleCount > 0 && need > spannedSum {
			extra := (need - spannedSum) / float64(visibleCount)
			for i := key.startCol; i < end; i++ {
				if !s.isAutoHidden(i) {
					s.calculatedColWidths[i] += extra
				}
			}
		}
	}

	for i := range s.calculatedColWidths {
		if s.calculatedColWidths[i] < s.config.MinColWidth && s.calculatedColWidths[i] != 0 {
			s.calculatedColWidths[i] = s.config.MinColWidth
		}
	}
	s.debug("Column widths: %v", s.calculatedColWidths)
}

// debug logs a message if debugging is enabled.
// Parameters include format string and variadic arguments.
// No return value; appends to trace.
func (s *SVG) debug(format string, a ...interface{}) {
	if s.config.Debug {
		msg := fmt.Sprintf(format, a...)
		s.trace = append(s.trace, "[SVG] "+msg)
	}
}

// estimateTextWidth estimates text width in SVG units.
// Parameter text is the input string to measure.
// Returns the estimated width based on the text's display width, font size,
// and char factor. Display width is used (instead of the rune count) so that
// wide runes such as CJK characters, which occupy two cells, are sized as two
// columns rather than one.
func (s *SVG) estimateTextWidth(text string) float64 {
	displayWidth := float64(twwidth.Width(text))
	return displayWidth * s.config.FontSize * s.config.ApproxCharWidthFactor
}

// getSVGAnchorFromTW maps tablewriter alignment to SVG text-anchor.
// Parameter align is the tablewriter alignment setting.
// Returns the corresponding SVG text-anchor value or empty string.
func (s *SVG) getSVGAnchorFromTW(align tw.Align) string {
	switch align {
	case tw.AlignLeft:
		return "start"
	case tw.AlignCenter:
		return "middle"
	case tw.AlignRight:
		return "end"
	case tw.AlignNone, tw.Skip:
		return tw.Empty
	}
	return tw.Empty
}

// renderBufferedData renders all buffered lines to SVG elements.
// No parameters are required.
// No return value; populates svgElements buffer.
func (s *SVG) renderBufferedData() {
	s.debug("Rendering buffered data")
	s.currentY = s.config.StrokeWidth
	s.dataRowCounter = 0
	s.vMergeTrack = make(map[int]int)
	s.numVisualRowsDrawn = 0
	s.hGaps = make(map[[2]int]bool)
	s.vGaps = make(map[[2]int]bool)
	renderSection := func(sectionIdx int, position tw.Position) {
		for visualLineIdx, visualLineData := range s.allVisualLineData[sectionIdx] {
			if visualLineIdx >= len(s.allVisualLineCtx[sectionIdx]) {
				s.debug("Error: Missing context for section %d line %d", sectionIdx, visualLineIdx)
				continue
			}
			s.renderVisualLine(visualLineData, s.allVisualLineCtx[sectionIdx][visualLineIdx], position)
		}
	}
	renderSection(sectionTypeHeader, tw.Header)
	renderSection(sectionTypeRow, tw.Row)
	renderSection(sectionTypeFooter, tw.Footer)
}

// renderVisualLine renders a single visual line as SVG elements.
// Parameters include lineData (cell content), ctx (formatting), and position (section type).
// No return value; handles horizontal and vertical merges.
func (s *SVG) renderVisualLine(visualLineData []string, ctx tw.Formatting, position tw.Position) {
	if s.maxCols == 0 || len(s.calculatedColWidths) == 0 {
		s.debug("Skipping line rendering: maxCols=%d, widths=%d", s.maxCols, len(s.calculatedColWidths))
		return
	}
	s.numVisualRowsDrawn++
	s.debug("Rendering visual row %d", s.numVisualRowsDrawn)
	singleVisualRowHeight := s.config.FontSize*s.config.LineHeightFactor + (2 * s.config.Padding)
	bgColor := tw.Empty
	textColor := tw.Empty
	defaultTextAnchor := "start"
	switch position {
	case tw.Header:
		bgColor = s.config.HeaderBG
		textColor = s.config.HeaderColor
		defaultTextAnchor = "middle"
	case tw.Footer:
		bgColor = s.config.FooterBG
		textColor = s.config.FooterColor
		defaultTextAnchor = "end"
	default:
		textColor = s.config.RowColor
		if !ctx.IsSubRow {
			if s.config.RowAltBG != tw.Empty && s.dataRowCounter%2 != 0 {
				bgColor = s.config.RowAltBG
			} else {
				bgColor = s.config.RowBG
			}
			s.dataRowCounter++
		} else {
			parentDataRowStripeIndex := max(s.dataRowCounter-1, 0)
			if s.config.RowAltBG != tw.Empty && parentDataRowStripeIndex%2 != 0 {
				bgColor = s.config.RowAltBG
			} else {
				bgColor = s.config.RowBG
			}
		}
	}
	currentX := s.config.StrokeWidth
	for tableColIdx := 0; tableColIdx < s.maxCols; {
		if tableColIdx >= len(s.calculatedColWidths) {
			s.debug("Table Col %d out of bounds for widths", tableColIdx)
			tableColIdx++
			continue
		}
		if remainingVSpan, isMerging := s.vMergeTrack[tableColIdx]; isMerging && remainingVSpan > 1 {
			s.vMergeTrack[tableColIdx]--
			if s.vMergeTrack[tableColIdx] <= 1 {
				delete(s.vMergeTrack, tableColIdx)
			}
			currentX += s.calculatedColWidths[tableColIdx]
			if !s.isAutoHidden(tableColIdx) {
				currentX += s.config.StrokeWidth
			}
			tableColIdx++
			continue
		}
		cellContentFromVisualLine := tw.Empty
		if tableColIdx < len(visualLineData) {
			cellContentFromVisualLine = visualLineData[tableColIdx]
		}
		cellCtx := tw.CellContext{}
		if ctx.Row.Current != nil {
			if c, ok := ctx.Row.Current[tableColIdx]; ok {
				cellCtx = c
			}
		}
		textToRender := cellContentFromVisualLine
		if cellCtx.Data != tw.Empty {
			if !((cellCtx.Merge.Vertical.Present && !cellCtx.Merge.Vertical.Start) || (cellCtx.Merge.Hierarchical.Present && !cellCtx.Merge.Hierarchical.Start)) {
				textToRender = cellCtx.Data
			} else {
				textToRender = tw.Empty
			}
		} else if (cellCtx.Merge.Vertical.Present && !cellCtx.Merge.Vertical.Start) || (cellCtx.Merge.Hierarchical.Present && !cellCtx.Merge.Hierarchical.Start) {
			textToRender = tw.Empty
		}
		hSpan := 1
		if cellCtx.Merge.Horizontal.Present {
			if cellCtx.Merge.Horizontal.Start {
				hSpan = cellCtx.Merge.Horizontal.Span
				if hSpan <= 0 {
					hSpan = 1
				}
			} else {
				currentX += s.calculatedColWidths[tableColIdx]
				if !s.isAutoHidden(tableColIdx) {
					currentX += s.config.StrokeWidth
				}
				tableColIdx++
				continue
			}
		}
		vSpan := 1
		isVSpanStart := false
		if cellCtx.Merge.Vertical.Present && cellCtx.Merge.Vertical.Start {
			vSpan = cellCtx.Merge.Vertical.Span
			isVSpanStart = true
		} else if cellCtx.Merge.Hierarchical.Present && cellCtx.Merge.Hierarchical.Start {
			vSpan = cellCtx.Merge.Hierarchical.Span
			isVSpanStart = true
		}
		if vSpan <= 0 {
			vSpan = 1
		}
		rectWidth := 0.0
		visibleCount := 0
		for hs := 0; hs < hSpan && (tableColIdx+hs) < s.maxCols; hs++ {
			if s.isAutoHidden(tableColIdx + hs) {
				continue
			}
			if (tableColIdx + hs) < len(s.calculatedColWidths) {
				rectWidth += s.calculatedColWidths[tableColIdx+hs]
			} else {
				rectWidth += s.config.MinColWidth
			}
			visibleCount++
		}
		if visibleCount > 1 {
			rectWidth += float64(visibleCount-1) * s.config.StrokeWidth
		}
		if rectWidth <= 0 {
			tableColIdx += hSpan
			continue
		}
		row := s.numVisualRowsDrawn - 1
		rowSpan := 1
		if isVSpanStart {
			rowSpan = vSpan
		}
		for r := 0; r < rowSpan; r++ {
			// Only a boundary with a visible column of this cell on its left is
			// interior. A merge starting on a hidden column keeps its left border.
			visibleBefore := false
			for hs := 0; hs < hSpan; hs++ {
				if r > 0 {
					s.hGaps[[2]int{row + r, tableColIdx + hs}] = true
				}
				if visibleBefore {
					s.vGaps[[2]int{tableColIdx + hs, row + r}] = true
				}
				visibleBefore = visibleBefore || !s.isAutoHidden(tableColIdx+hs)
			}
		}
		rectHeight := singleVisualRowHeight
		if isVSpanStart && vSpan > 1 {
			rectHeight = float64(vSpan)*singleVisualRowHeight + float64(vSpan-1)*s.config.StrokeWidth
			for hs := 0; hs < hSpan && (tableColIdx+hs) < s.maxCols; hs++ {
				s.vMergeTrack[tableColIdx+hs] = vSpan
			}
			s.debug("Vertical merge at col %d, span %d, height %.2f", tableColIdx, vSpan, rectHeight)
		} else if remainingVSpan, isMerging := s.vMergeTrack[tableColIdx]; isMerging && remainingVSpan > 1 {
			rectHeight = singleVisualRowHeight
			textToRender = tw.Empty
		}
		fmt.Fprintf(&s.svgElements, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s"/>%s`,
			currentX, s.currentY, rectWidth, rectHeight, html.EscapeString(bgColor), "\n")
		cellTextAnchor := defaultTextAnchor
		if s.config.RenderTWConfigOverrides {
			if al := s.getSVGAnchorFromTW(cellCtx.Align); al != tw.Empty {
				cellTextAnchor = al
			}
		}
		textX := currentX + s.config.Padding
		switch cellTextAnchor {
		case "middle":
			textX = currentX + s.config.Padding + (rectWidth-2*s.config.Padding)/2.0
		case "end":
			textX = currentX + rectWidth - s.config.Padding
		}
		textY := s.currentY + rectHeight/2.0
		// Terminal escapes take no display width and contain control bytes
		// that are invalid in XML. Keep only the visible cell text.
		if strings.ContainsRune(textToRender, '\x1b') {
			textToRender = svgANSI.ReplaceAllLiteralString(textToRender, "")
		}
		escapedCell := html.EscapeString(svgValidText(textToRender))
		fmt.Fprintf(&s.svgElements, `  <text x="%.2f" y="%.2f" fill="%s" text-anchor="%s" dominant-baseline="middle">%s</text>%s`,
			textX, textY, html.EscapeString(textColor), cellTextAnchor, escapedCell, "\n")
		currentX += rectWidth + s.config.StrokeWidth
		tableColIdx += hSpan
	}
	s.currentY += singleVisualRowHeight + s.config.StrokeWidth
}

// storeVisualLine stores a visual line for rendering.
// Parameters include sectionIdx, lineData (cells), and ctx (formatting).
// No return value; buffers data and context.
func (s *SVG) storeVisualLine(sectionIdx int, lineData []string, ctx tw.Formatting) {
	copiedLineData := make([]string, len(lineData))
	copy(copiedLineData, lineData)
	s.allVisualLineData[sectionIdx] = append(s.allVisualLineData[sectionIdx], copiedLineData)
	s.allVisualLineCtx[sectionIdx] = append(s.allVisualLineCtx[sectionIdx], ctx)
	hasCurrent := ctx.Row.Current != nil
	s.debug("Stored line in section %d, has context: %v", sectionIdx, hasCurrent)
}

// svgValidText removes the characters XML 1.0 does not allow in a document,
// even when escaped: C0 controls other than tab, line feed and carriage
// return, U+FFFE, U+FFFF and invalid UTF-8. A single one makes the whole SVG
// unreadable for XML parsers.
func svgValidText(s string) string {
	valid := func(r rune) bool {
		switch {
		case r == '\t', r == '\n', r == '\r':
			return true
		case r < 0x20, r == 0xFFFE, r == 0xFFFF:
			return false
		}
		return true
	}
	clean := true
	for i, r := range s {
		if !valid(r) {
			clean = false
			break
		}
		if r == utf8.RuneError {
			if _, size := utf8.DecodeRuneInString(s[i:]); size == 1 {
				clean = false
				break
			}
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i, r := range s {
		if !valid(r) {
			continue
		}
		if r == utf8.RuneError {
			if _, size := utf8.DecodeRuneInString(s[i:]); size == 1 {
				continue
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}
