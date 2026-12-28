package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/olekukonko/ll"
	"github.com/olekukonko/ll/lh"
	"github.com/olekukonko/ts" // For terminal size

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/internal/command"
	"github.com/olekukonko/tablewriter/tw"
)

var (
	align        = flag.String("a", "none", "Set global cell alignment (none|left|right|center). 'none' uses renderer defaults.")
	border       = flag.Bool("b", true, "Enable/disable table borders and lines (overall structure).")
	debug        = flag.Bool("debug", false, "Enable debug logging for tablewriter operations.")
	delimiter    = flag.String("d", ",", "Set CSV delimiter (e.g., \",\" \"|\" \"\\t\"). For tab, use actual tab or '\\t'.")
	fileName     = flag.String("f", "", "Set CSV file path (e.g., sample.csv). If empty and -p is not set, STDIN is used.")
	header       = flag.Bool("h", true, "Treat the first row as a header.")
	inferColumns = flag.Bool("infer", true, "Attempt to infer and normalize column counts if CSV rows are ragged. If false, CSV parsing errors on mismatched columns will halt.")
	// Log to stderr: stdout carries the table, which is often redirected to a file.
	logger       = ll.Namespace("csv2table").Handler(lh.NewColorizedHandler(os.Stderr))
	pipe         = flag.Bool("p", false, "Read CSV data from STDIN (standard input). Overrides -f if both are set.")
	rendererType = flag.String("renderer", "blueprint", "Set table renderer (blueprint|colorized|markdown|html|svg|ocean).")
	rowAutoWrap  = flag.String("wrap", "normal", "Set row auto-wrap mode (normal|truncate|break|none).")
	streaming    = flag.Bool("s", false, "Enable streaming mode (processes row-by-row). Might not support all features like AutoHide.")
	symbolStyle  = flag.String("symbols", "light", "Set border symbol style (light|ascii|heavy|double|rounded|markdown|graphical|dotted|arrow|starry|hearts|tech|nature|artistic|8-bit|chaos|dots|blocks|zen|none).")

	tableMaxWidth = flag.Int("maxwidth", 0, "Set maximum table width in characters (0 for auto based on 90% terminal width or content).")
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "csv2table:", err)
		os.Exit(1)
	}
}

func process(r io.Reader, outputTarget io.Writer) (err error) {
	csvConfig := command.CSVConfig{
		Delimiter:    *delimiter,
		HasHeader:    *header,
		InferColumns: *inferColumns,
		Warnf:        logger.Warnf,
	}
	// A non-inferring streaming run reads records incrementally from this reader.
	csvInputReader := command.NewCSVReader(r, csvConfig)

	selectedRenderer := command.NewRenderer(command.RendererConfig{
		Type:        *rendererType,
		SymbolStyle: *symbolStyle,
		Border:      *border,
		Debug:       *debug,
		Warnf:       logger.Warnf,
	})

	command.WarnUnknownCellFlags(*align, *rowAutoWrap, logger.Warnf)

	// Table Options & Creation
	calculatedMaxWidth := 0
	if *tableMaxWidth > 0 {
		calculatedMaxWidth = *tableMaxWidth
	} else {
		termSize, err := ts.GetSize()
		if err == nil && termSize.Col() > 0 {
			calculatedMaxWidth = int(math.Floor(float64(termSize.Col()) * 0.90))
		}
		// If termSize fails or is 0, calculatedMaxWidth remains 0 (content-based width)
	}
	if calculatedMaxWidth > 0 {
		logger.Infof("Calculated table max width: %d", calculatedMaxWidth)
	}

	tableOpts := []tablewriter.Option{
		tablewriter.WithDebug(*debug),
		tablewriter.WithHeaderConfig(command.HeaderCellConfig(*align, *rowAutoWrap)),
		tablewriter.WithRowConfig(command.RowCellConfig(*align, *rowAutoWrap)),
		tablewriter.WithRenderer(selectedRenderer),
		tablewriter.WithTableMax(calculatedMaxWidth), // Apply max width
	}

	if *streaming {
		tableOpts = append(tableOpts, tablewriter.WithStreaming(tw.StreamConfig{Enable: true}))
		logger.Info("Streaming mode ENABLED.")
	} else {
		logger.Info("Streaming mode DISABLED (batch mode).")
	}

	table := tablewriter.NewTable(outputTarget, tableOpts...)

	// Data Ingestion and Normalization (Two-Pass if inferring)
	var headerRecord []string
	var dataRecords [][]string

	if *inferColumns {
		logger.Info("Inferring columns (two-pass CSV read).")
		data, errRead := command.ReadCSV(r, csvConfig)
		if errRead != nil {
			return fmt.Errorf("error reading CSV during inference pass: %w", errRead)
		}
		if data.Empty() {
			fmt.Fprintln(os.Stderr, "No data to display (CSV empty or unreadable in inference pass).")
			return nil
		}
		logger.Infof("Inferred max columns: %d", data.MaxColumns())

		headerRecord = data.Header
		dataRecords = data.Rows
	} else {
		logger.Info("Not inferring columns (standard CSV parsing). Errors on inconsistent rows are fatal.")
		// Batch reads all records here; streaming consumes csvInputReader below.
		if !*streaming {
			data, errRead := command.ReadCSV(r, csvConfig)
			if errRead != nil {
				return fmt.Errorf("error reading CSV (ReadAll, no inference): %w.\nIf CSV has ragged rows, try enabling -infer flag", errRead)
			}
			if data.Empty() {
				fmt.Fprintln(os.Stderr, "No data to display.")
				return nil
			}
			headerRecord = data.Header
			dataRecords = data.Rows
		}
	}

	// Table Population and Rendering
	if table.Config().Stream.Enable {
		logger.Info("Populating table in STREAMING mode.")
		if err := table.Start(); err != nil {
			return fmt.Errorf("error starting streaming table: %w", err)
		}
		defer func() {
			if closeErr := table.Close(); closeErr != nil && err == nil {
				err = fmt.Errorf("error closing streaming table: %w", closeErr)
			}
		}()

		if *inferColumns { // We already have normalized headerRecord and dataRecords
			// A streaming table only renders a header that is set after Start.
			if len(headerRecord) > 0 {
				table.Header(headerRecord)
			}
			for i, record := range dataRecords {
				if err := table.Append(record); err != nil {
					return fmt.Errorf("error appending stream record %d (inferred): %w", i, err)
				}
			}
		} else { // Not inferring, read directly
			lineNum := 1
			if *header { // Header would be the first record read by csvInputReader
				headerRow, errH := csvInputReader.Read()
				if errH != nil && errH != io.EOF {
					return fmt.Errorf("error reading header for streaming (no inference): %w", errH)
				}
				if errH != io.EOF && len(headerRow) > 0 {
					table.Header(headerRow)
				}
				lineNum = 2
			}
			for {
				record, errL := csvInputReader.Read()
				if errL == io.EOF {
					break
				}
				if errL != nil {
					return fmt.Errorf("error reading CSV record for streaming on data line approx %d (no inference): %w", lineNum, errL)
				}
				if errA := table.Append(record); errA != nil {
					return fmt.Errorf("error appending stream record on data line approx %d (no inference): %w", lineNum, errA)
				}
				lineNum++
			}
		}
	} else { // Batch mode
		logger.Info("Populating table in BATCH mode.")
		// If inferring, headerRecord and dataRecords are already prepared and normalized.
		// If not inferring, they were populated from ReadAll().
		if len(headerRecord) > 0 {
			table.Header(headerRecord)
		}
		if err := table.Bulk(dataRecords); err != nil {
			return fmt.Errorf("error appending batch records: %w", err)
		}
		if err := table.Render(); err != nil {
			return fmt.Errorf("error rendering batch table: %w", err)
		}
	}
	return nil
}

func run() error {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [file]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Reads CSV data from a file or STDIN and renders it as a formatted table.\n\n")
		fmt.Fprintf(os.Stderr, "If [file] is provided, it overrides the -f flag.\n")
		fmt.Fprintf(os.Stderr, "If no [file] and no -f is provided, and -p is not set, STDIN is used.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	// Handle non-flag filename argument
	if flag.NArg() > 0 {
		*fileName = flag.Arg(0)
		logger.Infof("Using filename from argument: %s", *fileName)
	}

	// Determine input source
	var inputReader io.Reader
	var err error

	if *pipe {
		logger.Info("Reading CSV from STDIN (pipe mode).")
		inputReader = os.Stdin
	} else if *fileName != "" {
		logger.Infof("Reading CSV from file: %s", *fileName)
		file, errFile := os.Open(*fileName)
		if errFile != nil {
			return fmt.Errorf("failed to open file: %w", errFile)
		}
		defer file.Close()
		inputReader = file
	} else {
		logger.Info("No file specified and pipe mode not active. Reading CSV from STDIN.")
		inputReader = os.Stdin
	}

	// Leading newline for cleaner output, unless it's HTML/SVG etc.
	if !command.IsGraphicalRenderer(*rendererType) {
		fmt.Println()
	}

	err = process(inputReader, os.Stdout)
	if err != nil {
		return err
	}

	if !command.IsGraphicalRenderer(*rendererType) {
		fmt.Println() // Trailing newline
	}
	return nil
}
