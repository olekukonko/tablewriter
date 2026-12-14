//go:build js && wasm

package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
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
	inputFormatStr := wasmArg(args, 13, "auto")

	useHeader := strings.EqualFold(headerStr, "true")
	useBorder := strings.EqualFold(borderStr, "true")
	userWantsStreaming := strings.EqualFold(useStreamingStr, "true")
	useAutoHide := strings.EqualFold(autoHideStr, "true")
	inferColumns := !strings.EqualFold(inferColumnsStr, "false")
	mergeMode := parseMergeMode(mergeModeStr)
	inputFormat := strings.ToLower(strings.TrimSpace(inputFormatStr))
	if inputFormat != "csv" && inputFormat != "json" {
		inputFormat = "auto"
	}
	if inputFormat == "auto" {
		trimmed := strings.TrimSpace(csvDataStr)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			inputFormat = "json"
		} else {
			inputFormat = "csv"
		}
	}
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

	// Parse input data, then normalize every record to the same column count.
	var finalRecordsToProcess [][]string
	var headerRecord []string
	var allReadRecords [][]string

	if inputFormat == "json" {
		parsedHeader, parsedRows, effectiveUseHeader, err := parseJSONTable(csvDataStr, useHeader)
		if err != nil {
			return fmt.Sprintf("JSON parsing error: %v", err)
		}
		headerRecord = parsedHeader
		allReadRecords = parsedRows
		useHeader = effectiveUseHeader
	} else {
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

		firstLine := true
		for {
			record, err := firstPassReader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return fmt.Sprintf("CSV parsing error during column count scan: %v", err)
			}
			if useHeader && firstLine {
				headerRecord = record
				firstLine = false
			} else {
				allReadRecords = append(allReadRecords, record)
			}
		}
	}

	maxCols := 0
	for _, record := range allReadRecords {
		if len(record) > maxCols {
			maxCols = len(record)
		}
	}
	if len(headerRecord) > maxCols {
		maxCols = len(headerRecord)
	}

	js.Global().Get("console").Call("log", fmt.Sprintf("Input format: %s. Max columns detected: %d", inputFormat, maxCols))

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

type jsonField struct {
	key   string
	value any
}

type jsonObject []jsonField

func parseJSONTable(input string, useHeader bool) ([]string, [][]string, bool, error) {
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	value, err := decodeJSONValue(decoder)
	if err != nil {
		return nil, nil, useHeader, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err != nil {
			return nil, nil, useHeader, err
		}
		return nil, nil, useHeader, fmt.Errorf("unexpected trailing JSON data")
	}
	return jsonValueToTable(value, useHeader)
}

func decodeJSONValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}
	switch delim {
	case '{':
		object := make(jsonObject, 0)
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("invalid JSON object key")
			}
			value, err := decodeJSONValue(decoder)
			if err != nil {
				return nil, err
			}
			object = append(object, jsonField{key: key, value: value})
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return object, nil
	case '[':
		array := make([]any, 0)
		for decoder.More() {
			value, err := decodeJSONValue(decoder)
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return array, nil
	default:
		return nil, fmt.Errorf("unexpected JSON delimiter %q", delim)
	}
}

func jsonObjectLookup(object jsonObject, key string) (any, bool) {
	for _, field := range object {
		if field.key == key {
			return field.value, true
		}
	}
	return nil, false
}

func jsonValueToTable(value any, useHeader bool) ([]string, [][]string, bool, error) {
	switch value := value.(type) {
	case []any:
		return jsonArrayToTable(value, useHeader)
	case jsonObject:
		if rowsValue, ok := jsonObjectLookup(value, "rows"); ok {
			rowsArray, ok := rowsValue.([]any)
			if !ok {
				return nil, nil, true, fmt.Errorf("\"rows\" must be a JSON array")
			}
			headersValue, hasHeaders := jsonObjectLookup(value, "headers")
			if !hasHeaders {
				headersValue, hasHeaders = jsonObjectLookup(value, "columns")
			}
			if !hasHeaders {
				return jsonArrayToTable(rowsArray, useHeader)
			}
			headers, err := jsonArrayToCells(headersValue)
			if err != nil {
				return nil, nil, true, fmt.Errorf("headers: %w", err)
			}
			rows := make([][]string, 0, len(rowsArray))
			for i, rowValue := range rowsArray {
				switch row := rowValue.(type) {
				case []any:
					cells, err := jsonArrayToCells(row)
					if err != nil {
						return nil, nil, true, fmt.Errorf("row %d: %w", i+1, err)
					}
					rows = append(rows, cells)
				case jsonObject:
					lookup := make(map[string]any, len(row))
					for _, field := range row {
						lookup[field.key] = field.value
					}
					cells := make([]string, len(headers))
					for j, header := range headers {
						cells[j] = jsonValueToCell(lookup[header])
					}
					rows = append(rows, cells)
				default:
					return nil, nil, true, fmt.Errorf("row %d must be an array or object", i+1)
				}
			}
			return headers, rows, true, nil
		}
		if dataValue, ok := jsonObjectLookup(value, "data"); ok {
			if dataArray, ok := dataValue.([]any); ok {
				return jsonArrayToTable(dataArray, useHeader)
			}
		}
		headers := make([]string, 0, len(value))
		for _, field := range value {
			headers = append(headers, field.key)
		}
		row := make([]string, len(value))
		for i, field := range value {
			row[i] = jsonValueToCell(field.value)
		}
		return headers, [][]string{row}, true, nil
	default:
		return nil, nil, useHeader, fmt.Errorf("JSON input must be an object or array")
	}
}

func jsonArrayToTable(values []any, useHeader bool) ([]string, [][]string, bool, error) {
	if len(values) == 0 {
		return nil, nil, useHeader, nil
	}
	if _, ok := values[0].(jsonObject); ok {
		headers := make([]string, 0)
		seen := make(map[string]bool)
		for _, value := range values {
			object, ok := value.(jsonObject)
			if !ok {
				return nil, nil, true, fmt.Errorf("JSON array must contain only objects or only arrays")
			}
			for _, field := range object {
				if !seen[field.key] {
					seen[field.key] = true
					headers = append(headers, field.key)
				}
			}
		}
		rows := make([][]string, 0, len(values))
		for _, value := range values {
			object := value.(jsonObject)
			lookup := make(map[string]any, len(object))
			for _, field := range object {
				lookup[field.key] = field.value
			}
			row := make([]string, len(headers))
			for i, header := range headers {
				row[i] = jsonValueToCell(lookup[header])
			}
			rows = append(rows, row)
		}
		return headers, rows, true, nil
	}

	rows := make([][]string, 0, len(values))
	for i, value := range values {
		cells, err := jsonArrayToCells(value)
		if err != nil {
			return nil, nil, useHeader, fmt.Errorf("row %d: %w", i+1, err)
		}
		rows = append(rows, cells)
	}
	if useHeader && len(rows) > 0 {
		return rows[0], rows[1:], true, nil
	}
	return nil, rows, useHeader, nil
}

func jsonArrayToCells(value any) ([]string, error) {
	array, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("expected a JSON array")
	}
	cells := make([]string, len(array))
	for i, item := range array {
		cells[i] = jsonValueToCell(item)
	}
	return cells, nil
}

func jsonValueToCell(value any) string {
	switch value := value.(type) {
	case nil:
		return ""
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		if value {
			return "true"
		}
		return "false"
	default:
		encoded, err := json.Marshal(jsonValueToPlain(value))
		if err != nil {
			return fmt.Sprint(value)
		}
		return string(encoded)
	}
}

func jsonValueToPlain(value any) any {
	switch value := value.(type) {
	case jsonObject:
		object := make(map[string]any, len(value))
		for _, field := range value {
			object[field.key] = jsonValueToPlain(field.value)
		}
		return object
	case []any:
		array := make([]any, len(value))
		for i, item := range value {
			array[i] = jsonValueToPlain(item)
		}
		return array
	default:
		return value
	}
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
	js.Global().Get("console").Call("log", "Go WASM Initialized: CSV/JSON to Table")
	js.Global().Set("goProcessCSV", js.FuncOf(processCSV))
	select {}
}
