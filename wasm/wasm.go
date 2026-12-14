//go:build js && wasm

package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"syscall/js"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

func wasmArg(args []js.Value, index int, fallback string) string {
	if index < len(args) {
		return args[index].String()
	}
	return fallback
}

// processCSV function will be callable from JavaScript.
func processCSV(this js.Value, args []js.Value) interface{} {
	if len(args) < 5 {
		return fmt.Sprintf("Error: processCSV expects at least 5 arguments, got %d", len(args))
	}

	csvDataStr := args[0].String()
	delimiterStr := args[1].String()
	headerStr := args[2].String()
	borderStr := args[3].String()
	alignStr := args[4].String()
	symbolStyleStr := wasmArg(args, 5, "light")
	rendererTypeStr := wasmArg(args, 6, "blueprint")
	useStreamingStr := wasmArg(args, 7, "false")
	rowAutoWrapStr := wasmArg(args, 8, "normal")
	mergeModeStr := wasmArg(args, 9, "none")
	maxWidthStr := wasmArg(args, 10, "0")
	autoHideStr := wasmArg(args, 11, "false")
	inferColumnsStr := wasmArg(args, 12, "true")

	useHeader := strings.EqualFold(headerStr, "true")
	useBorder := strings.EqualFold(borderStr, "true")
	userWantsStreaming := strings.EqualFold(useStreamingStr, "true")
	useAutoHide := strings.EqualFold(autoHideStr, "true")
	inferColumns := !strings.EqualFold(inferColumnsStr, "false")
	mergeMode := parseMergeMode(mergeModeStr)
	maxWidth := 0
	if raw := strings.TrimSpace(maxWidthStr); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			maxWidth = n
		} else {
			js.Global().Get("console").Call("warn", fmt.Sprintf("Invalid max width %q; using automatic width.", maxWidthStr))
		}
	}

	var outputBuffer bytes.Buffer

	//Symbol Selection ---
	var selectedSymbols tw.Symbols
	// (Symbol selection switch statement - same as your correct version)
	switch strings.ToLower(symbolStyleStr) {
	case "ascii":
		selectedSymbols = tw.NewSymbols(tw.StyleASCII)
	case "light", "default":
		selectedSymbols = tw.NewSymbols(tw.StyleLight)
	case "heavy":
		selectedSymbols = tw.NewSymbols(tw.StyleHeavy)
	case "double":
		selectedSymbols = tw.NewSymbols(tw.StyleDouble)
	case "rounded":
		selectedSymbols = tw.NewSymbols(tw.StyleRounded)
	case "markdown":
		selectedSymbols = tw.NewSymbols(tw.StyleMarkdown)
	case "graphical":
		selectedSymbols = tw.NewSymbols(tw.StyleGraphical)
	case "dotted":
		selectedSymbols = tw.NewSymbolCustom("Dotted").WithRow("·").WithColumn(":").WithTopLeft(".").WithTopMid("·").WithTopRight(".").WithMidLeft(":").WithCenter("+").WithMidRight(":").WithBottomLeft("'").WithBottomMid("·").WithBottomRight("'")
	case "arrow":
		selectedSymbols = tw.NewSymbolCustom("Arrow").WithRow("→").WithColumn("↓").WithTopLeft("↗").WithTopMid("↑").WithTopRight("↖").WithMidLeft("→").WithCenter("↔").WithMidRight("←").WithBottomLeft("↘").WithBottomMid("↓").WithBottomRight("↙")
	case "starry":
		selectedSymbols = tw.NewSymbolCustom("Starry").WithRow("★").WithColumn("☆").WithTopLeft("✧").WithTopMid("✯").WithTopRight("✧").WithMidLeft("✦").WithCenter("✶").WithMidRight("✦").WithBottomLeft("✧").WithBottomMid("✯").WithBottomRight("✧")
	case "hearts":
		selectedSymbols = tw.NewSymbolCustom("Hearts").WithRow("♥").WithColumn("❤").WithTopLeft("❥").WithTopMid("♡").WithTopRight("❥").WithMidLeft("❣").WithCenter("✚").WithMidRight("❣").WithBottomLeft("❦").WithBottomMid("♡").WithBottomRight("❦")
	case "tech":
		selectedSymbols = tw.NewSymbolCustom("Tech").WithRow("=").WithColumn("||").WithTopLeft("/*").WithTopMid("##").WithTopRight("*/").WithMidLeft("//").WithCenter("<>").WithMidRight("\\").WithBottomLeft("\\*").WithBottomMid("##").WithBottomRight("*/")
	case "nature":
		selectedSymbols = tw.NewSymbolCustom("Nature").WithRow("~").WithColumn("|").WithTopLeft("🌱").WithTopMid("🌿").WithTopRight("🌱").WithMidLeft("🍃").WithCenter("❀").WithMidRight("🍃").WithBottomLeft("🌻").WithBottomMid("🌾").WithBottomRight("🌻")
	case "artistic":
		selectedSymbols = tw.NewSymbolCustom("Artistic").WithRow("▬").WithColumn("▐").WithTopLeft("◈").WithTopMid("◊").WithTopRight("◈").WithMidLeft("◀").WithCenter("⬔").WithMidRight("▶").WithBottomLeft("◭").WithBottomMid("▣").WithBottomRight("◮")
	case "8-bit":
		selectedSymbols = tw.NewSymbolCustom("8-Bit").WithRow("■").WithColumn("█").WithTopLeft("╔").WithTopMid("▲").WithTopRight("╗").WithMidLeft("◄").WithCenter("♦").WithMidRight("►").WithBottomLeft("╚").WithBottomMid("▼").WithBottomRight("╝")
	case "chaos":
		selectedSymbols = tw.NewSymbolCustom("Chaos").WithRow("≈").WithColumn("§").WithTopLeft("⌘").WithTopMid("∞").WithTopRight("⌥").WithMidLeft("⚡").WithCenter("☯").WithMidRight("♞").WithBottomLeft("⌂").WithBottomMid("∆").WithBottomRight("◊")
	case "dots":
		selectedSymbols = tw.NewSymbolCustom("Dots").WithRow("·").WithColumn(" ").WithTopLeft("·").WithTopMid("·").WithTopRight("·").WithMidLeft(" ").WithCenter("·").WithMidRight(" ").WithBottomLeft("·").WithBottomMid("·").WithBottomRight("·")
	case "blocks":
		selectedSymbols = tw.NewSymbolCustom("Blocks").WithRow("▀").WithColumn("█").WithTopLeft("▛").WithTopMid("▀").WithTopRight("▜").WithMidLeft("▌").WithCenter("█").WithMidRight("▐").WithBottomLeft("▙").WithBottomMid("▄").WithBottomRight("▟")
	case "zen":
		selectedSymbols = tw.NewSymbolCustom("Zen").WithRow("~").WithColumn(" ").WithTopLeft(" ").WithTopMid("♨").WithTopRight(" ").WithMidLeft(" ").WithCenter("☯").WithMidRight(" ").WithBottomLeft(" ").WithBottomMid("♨").WithBottomRight(" ")
	case "none":
		selectedSymbols = tw.NewSymbols(tw.StyleNone)
	default:
		js.Global().Get("console").Call("warn", fmt.Sprintf("Default symbol style '%s', using default (Light).", symbolStyleStr))
		selectedSymbols = tw.NewSymbols(tw.StyleLight)
	}

	borderCfg := tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off}
	linesCfg := tw.Lines{ShowTop: tw.Off, ShowBottom: tw.Off, ShowHeaderLine: tw.Off, ShowFooterLine: tw.Off}
	separatorsCfg := tw.Separators{BetweenColumns: tw.Off, ShowHeader: tw.Off, ShowFooter: tw.Off, BetweenRows: tw.Off}

	if useBorder {
		borderCfg = tw.Border{Left: tw.On, Right: tw.On, Top: tw.On, Bottom: tw.On}
		linesCfg = tw.Lines{ShowTop: tw.On, ShowBottom: tw.On, ShowHeaderLine: tw.On, ShowFooterLine: tw.On}
		separatorsCfg = tw.Separators{ShowHeader: tw.On, ShowFooter: tw.On, BetweenRows: tw.Off, BetweenColumns: tw.On}
	}

	rendererConfiguredSpecifically := false
	switch strings.ToLower(rendererTypeStr) {
	case "markdown":
		selectedSymbols = tw.NewSymbols(tw.StyleMarkdown)
		borderCfg = tw.Border{Left: tw.On, Right: tw.On, Top: tw.Off, Bottom: tw.Off}
		linesCfg = tw.Lines{ShowTop: tw.Off, ShowBottom: tw.Off, ShowHeaderLine: tw.On, ShowFooterLine: tw.Off}
		separatorsCfg = tw.Separators{BetweenColumns: tw.On, ShowHeader: tw.On, BetweenRows: tw.Off, ShowFooter: tw.Off}
		if !useBorder {
			borderCfg = tw.Border{Left: tw.Off, Right: tw.Off, Top: tw.Off, Bottom: tw.Off}
			linesCfg.ShowHeaderLine = tw.Off
			separatorsCfg.BetweenColumns = tw.Off
		}
		rendererConfiguredSpecifically = true
	case "html", "svg":
		borderCfg = tw.Border{}
		linesCfg = tw.Lines{}
		separatorsCfg = tw.Separators{}
		selectedSymbols = tw.NewSymbols(tw.StyleNone)
		rendererConfiguredSpecifically = true
	}

	baseRendition := tw.Rendition{
		Borders:  borderCfg,
		Settings: tw.Settings{Separators: separatorsCfg, Lines: linesCfg, CompactMode: tw.Off},
		Symbols:  selectedSymbols,
	}

	var selectedRenderer tw.Renderer
	switch strings.ToLower(rendererTypeStr) {
	case "markdown":
		selectedRenderer = renderer.NewMarkdown(baseRendition)
	case "html":
		selectedRenderer = renderer.NewHTML(renderer.HTMLConfig{EscapeContent: true})
	case "svg":
		selectedRenderer = renderer.NewSVG(renderer.SVGConfig{FontSize: 12, Padding: 5})
	case "colorized":
		selectedRenderer = renderer.NewColorized()
		if r, ok := selectedRenderer.(tw.Renditioning); ok && !rendererConfiguredSpecifically {
			r.Rendition(baseRendition)
		}
	case "ocean":
		selectedRenderer = renderer.NewOcean()
		if r, ok := selectedRenderer.(tw.Renditioning); ok && !rendererConfiguredSpecifically {
			r.Rendition(baseRendition)
		}
	case "blueprint":
		fallthrough
	default:
		if rendererTypeStr != "" && strings.ToLower(rendererTypeStr) != "blueprint" {
			js.Global().Get("console").Call("warn", fmt.Sprintf("Default renderer type '%s', using Blueprint.", rendererTypeStr))
		}
		selectedRenderer = renderer.NewBlueprint(baseRendition)
	}

	tableOpts := []tablewriter.Option{
		tablewriter.WithDebug(false),
		tablewriter.WithHeaderConfig(getHeaderConfigWASM(alignStr, rowAutoWrapStr)),
		tablewriter.WithRowConfig(getRowConfigWASM(alignStr, rowAutoWrapStr)),
		tablewriter.WithRenderer(selectedRenderer),
	}
	if mergeMode != tw.MergeNone {
		tableOpts = append(tableOpts,
			tablewriter.WithHeaderMergeMode(mergeMode),
			tablewriter.WithRowMergeMode(mergeMode),
			tablewriter.WithFooterMergeMode(mergeMode),
		)
	}
	if maxWidth > 0 {
		tableOpts = append(tableOpts, tablewriter.WithMaxWidth(maxWidth))
	}
	if useAutoHide {
		tableOpts = append(tableOpts, tablewriter.WithAutoHide(tw.On))
	}

	isStreamingMode := userWantsStreaming
	if isStreamingMode {
		tableOpts = append(tableOpts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
		js.Global().Get("console").Call("log", fmt.Sprintf("Streaming mode ENABLED by user (checkbox: %v).", userWantsStreaming))
	} else {
		js.Global().Get("console").Call("log", fmt.Sprintf("Streaming mode DISABLED by user (checkbox: %v). Batch mode will be used.", userWantsStreaming))
	}

	table := tablewriter.NewTable(&outputBuffer, tableOpts...)

	//Two-Pass CSV Processing for Normalization (if not streaming, or even for streaming if desired) ---
	// This normalization logic is particularly useful for batch mode.
	// For streaming, `tablewriter` already normalizes to `streamNumCols` once set.
	// However, the `csv.Reader` itself might error before `tablewriter` gets a chance
	// if `FieldsPerRecord` (even if initially 0) gets latched by an early row with few fields.
	// The two-pass approach ensures all data passed to tablewriter is pre-normalized.

	var finalRecordsToProcess [][]string
	var headerRecord []string

	// Pass 1: Determine max columns and read all valid records
	firstPassReader := csv.NewReader(strings.NewReader(csvDataStr))
	if delimiterStr != "" {
		runeVal, size := utf8.DecodeRuneInString(delimiterStr)
		if size == 0 {
			runeVal = ','
		}
		firstPassReader.Comma = runeVal
	}
	if inferColumns {
		firstPassReader.FieldsPerRecord = -1 // Allow variable number of fields per record.
	} else {
		firstPassReader.FieldsPerRecord = 0 // Standard CSV behavior: error on ragged rows.
	}

	maxCols := 0
	allReadRecords := [][]string{}
	firstLine := true
	for {
		record, err := firstPassReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// For WASM, instead of skipping, report this as a CSV format error
			// because the user might not know which line is bad.
			// Or, collect these errors and report them.
			// For now, let's return the error to make it visible.
			return fmt.Sprintf("CSV parsing error during column count scan: %v", err)
		}
		if useHeader && firstLine {
			headerRecord = record // Store header separately
			if len(record) > maxCols {
				maxCols = len(record)
			}
			firstLine = false
		} else {
			allReadRecords = append(allReadRecords, record)
			if len(record) > maxCols {
				maxCols = len(record)
			}
		}
	}
	if !useHeader && len(allReadRecords) > 0 && len(allReadRecords[0]) > maxCols { // If no header, first data row sets initial max
		maxCols = len(allReadRecords[0])
	}
	if maxCols == 0 && len(headerRecord) > 0 { // Case: header only, no data
		maxCols = len(headerRecord)
	}

	js.Global().Get("console").Call("log", fmt.Sprintf("Max columns detected: %d", maxCols))

	// Pass 2: Normalize records and populate finalRecordsToProcess
	// Header record normalization (if exists)
	if useHeader && len(headerRecord) > 0 {
		normHeader := make([]string, maxCols)
		copy(normHeader, headerRecord)
		for i := len(headerRecord); i < maxCols; i++ {
			normHeader[i] = "" // Pad with empty strings
		}
		table.Header(normHeader) // Set normalized header
	}

	// Data records normalization
	finalRecordsToProcess = make([][]string, len(allReadRecords))
	for i, record := range allReadRecords {
		normRecord := make([]string, maxCols)
		copy(normRecord, record)
		for j := len(record); j < maxCols; j++ {
			normRecord[j] = "" // Pad with empty strings
		}
		finalRecordsToProcess[i] = normRecord
	}

	//Data Processing using normalized records ---
	if table.Config().Stream.Enable { // Check the actual config of the table instance
		js.Global().Get("console").Call("log", "Processing in STREAMING mode with pre-normalized records.")
		if err := table.Start(); err != nil {
			return fmt.Sprintf("Error starting streaming table: %v", err)
		}
		// Header was already set if useHeader was true, using normalized header.
		// If no header, first append will set streamNumCols based on maxCols from data.

		for i, record := range finalRecordsToProcess {
			if errAppend := table.Append(record); errAppend != nil {
				table.Close()
				return fmt.Sprintf("Error appending stream record %d: %v", i, errAppend)
			}
		}
		if err := table.Close(); err != nil {
			return fmt.Sprintf("Error closing streaming table: %v", err)
		}
	} else { // Batch mode
		js.Global().Get("console").Call("log", "Processing in BATCH mode with pre-normalized records.")
		// Header was already set if useHeader was true.
		if err := table.Bulk(finalRecordsToProcess); err != nil {
			return fmt.Sprintf("Error appending batch records: %v", err)
		}
		if err := table.Render(); err != nil {
			return fmt.Sprintf("Error rendering batch table: %v", err)
		}
	}

	return outputBuffer.String()
}

func parseMergeMode(mode string) int {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "horizontal":
		return tw.MergeHorizontal
	case "vertical":
		return tw.MergeVertical
	case "both":
		return tw.MergeBoth
	case "hierarchical":
		return tw.MergeHierarchical
	default:
		return tw.MergeNone
	}
}

// getHeaderConfigWASM and getRowConfigWASM, main remain the same
func getHeaderConfigWASM(alignStr string, autoWrapStr string) tw.CellConfig {
	cfgFmt := tw.CellFormatting{
		Alignment:  tw.AlignCenter,
		AutoFormat: tw.On,
	}
	switch strings.ToLower(alignStr) {
	case "left":
		cfgFmt.Alignment = tw.AlignLeft
	case "right":
		cfgFmt.Alignment = tw.AlignRight
	case "center":
		cfgFmt.Alignment = tw.AlignCenter
	}
	switch strings.ToLower(autoWrapStr) {
	case "truncate":
		cfgFmt.AutoWrap = tw.WrapTruncate
	case "break":
		cfgFmt.AutoWrap = tw.WrapBreak
	case "none":
		cfgFmt.AutoWrap = tw.WrapNone
	case "normal":
		cfgFmt.AutoWrap = tw.WrapNormal
	default:
		cfgFmt.AutoWrap = tw.WrapTruncate
	}
	return tw.CellConfig{
		Formatting: cfgFmt,
		Padding:    tw.CellPadding{Global: tw.Padding{Left: " ", Right: " "}},
	}
}

func getRowConfigWASM(alignStr string, autoWrapStr string) tw.CellConfig {
	cfgFmt := tw.CellFormatting{}
	switch strings.ToLower(alignStr) {
	case "left":
		cfgFmt.Alignment = tw.AlignLeft
	case "right":
		cfgFmt.Alignment = tw.AlignRight
	case "center":
		cfgFmt.Alignment = tw.AlignCenter
	default:
		cfgFmt.Alignment = tw.AlignLeft
	}
	switch strings.ToLower(autoWrapStr) {
	case "truncate":
		cfgFmt.AutoWrap = tw.WrapTruncate
	case "break":
		cfgFmt.AutoWrap = tw.WrapBreak
	case "none":
		cfgFmt.AutoWrap = tw.WrapNone
	default:
		cfgFmt.AutoWrap = tw.WrapNormal
	}
	return tw.CellConfig{
		Formatting: cfgFmt,
		Padding:    tw.CellPadding{Global: tw.Padding{Left: " ", Right: " "}},
	}
}

func main() {
	js.Global().Get("console").Call("log", "Go WASM Initialized: CSV to Table (Normalized Two-Pass)")
	js.Global().Set("goProcessCSV", js.FuncOf(processCSV))
	select {}
}
