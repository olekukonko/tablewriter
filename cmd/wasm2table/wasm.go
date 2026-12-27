//go:build js && wasm

package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/internal/command"
	"github.com/olekukonko/tablewriter/tw"
)

func main() {
	js.Global().Get("console").Call("log", "Go WASM Initialized: CSV/JSON to Table")
	js.Global().Set("goProcessCSV", js.FuncOf(processCSV))
	select {}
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
	mergeMode := tw.ParseMergeMode(mergeModeStr)
	maxWidth := 0
	if raw := strings.TrimSpace(maxWidthStr); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			maxWidth = n
		} else {
			js.Global().Get("console").Call("warn", fmt.Sprintf("Invalid max width %q; using automatic width.", maxWidthStr))
		}
	}

	var outputBuffer bytes.Buffer

	warn := func(format string, args ...any) {
		js.Global().Get("console").Call("warn", fmt.Sprintf(format, args...))
	}
	selectedRenderer := command.NewRenderer(command.RendererConfig{
		Type:        rendererTypeStr,
		SymbolStyle: symbolStyleStr,
		Border:      useBorder,
		Warnf:       warn,
	})

	command.WarnUnknownCellFlags(alignStr, rowAutoWrapStr, warn)

	tableOpts := []tablewriter.Option{
		tablewriter.WithDebug(false),
		tablewriter.WithHeaderConfig(command.HeaderCellConfig(alignStr, rowAutoWrapStr)),
		tablewriter.WithRowConfig(command.RowCellConfig(alignStr, rowAutoWrapStr)),
		tablewriter.WithRenderer(selectedRenderer),
	}
	if mergeMode != tw.MergeNone {
		tableOpts = append(tableOpts, tablewriter.WithConfig(tablewriter.Config{
			Header: tw.CellConfig{Merging: tw.CellMerging{Mode: mergeMode}},
			Row:    tw.CellConfig{Merging: tw.CellMerging{Mode: mergeMode}},
			Footer: tw.CellConfig{Merging: tw.CellMerging{Mode: mergeMode}},
		}))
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
	inputResult, err := command.ParseInput(csvDataStr, command.InputConfig{
		Format:       inputFormatStr,
		Delimiter:    delimiterStr,
		HasHeader:    useHeader,
		InferColumns: inferColumns,
		Warnf:        warn,
	})
	if err != nil {
		if inputResult.Format == "json" {
			return fmt.Sprintf("JSON parsing error: %v", err)
		}
		return fmt.Sprintf("CSV parsing error during column count scan: %v", err)
	}
	data := inputResult.Data
	maxCols := data.MaxColumns()

	js.Global().Get("console").Call("log", fmt.Sprintf("Input format: %s. Max columns detected: %d", inputResult.Format, maxCols))

	if table.Config().Stream.Enable {
		js.Global().Get("console").Call("log", "Processing in STREAMING mode with pre-normalized records.")
	} else {
		js.Global().Get("console").Call("log", "Processing in BATCH mode with pre-normalized records.")
	}
	if err := command.RenderTable(table, data); err != nil {
		return fmt.Sprintf("Error %v", err)
	}

	return outputBuffer.String()
}

func wasmArg(args []js.Value, index int, fallback string) string {
	if index < len(args) {
		return args[index].String()
	}
	return fallback
}
