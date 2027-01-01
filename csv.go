package tablewriter

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter/internal/csvinput"
)

const utf8BOM = "\ufeff"

// NewCSV Start A new table by importing from a CSV file
// Takes io.Writer and a CSV file name. An initial UTF-8 byte order mark is ignored.
func NewCSV(writer io.Writer, fileName string, hasHeader bool, opts ...Option) (*Table, error) {
	// Open the CSV file
	file, err := os.Open(fileName)
	if err != nil {
		// Log implicitly handled by NewTable if logger is configured via opts
		return nil, err // Return nil *Table on error
	}
	defer file.Close() // Ensure file is closed

	// csvinput handles the signature before CSV decoding. A leading U+FEFF
	// in the decoded first field is part of the cell, even on line one.
	return readCSV(writer, csvinput.NewReader(file), hasHeader, false, opts...)
}

// NewCSVReader Start a New Table Writer with csv.Reader
// This enables customisation such as reader.Comma = ';'
// See http://golang.org/src/pkg/encoding/csv/reader.go?s=3213:3671#L94
// A UTF-8 byte order mark at the start of the input is not part of the first
// field and is removed, as NewCSV does.
func NewCSVReader(writer io.Writer, csvReader *csv.Reader, hasHeader bool, opts ...Option) (*Table, error) {
	return readCSV(writer, csvReader, hasHeader, true, opts...)
}

func readCSV(writer io.Writer, csvReader *csv.Reader, hasHeader, stripFieldBOM bool, opts ...Option) (*Table, error) {
	if csvReader == nil {
		return nil, errors.New("csvReader cannot be nil")
	}

	// Create a new table instance using the modern API and provided options.
	// Options configure the table's appearance and behavior (renderer, borders, etc.).
	t := NewTable(writer, opts...) // Logger setup happens here if WithLogger/WithDebug is passed

	// encoding/csv keeps a byte order mark as the start of the first field.
	// Read may skip comments and blank lines before returning the first record.
	stripBOM := func(record []string) {
		if !stripFieldBOM || len(record) == 0 || !strings.HasPrefix(record[0], utf8BOM) {
			return
		}
		if line, column := csvReader.FieldPos(0); line == 1 && column == 1 {
			record[0] = strings.TrimPrefix(record[0], utf8BOM)
		}
	}

	// Process header row if specified
	if hasHeader {
		headers, err := csvReader.Read()
		if err != nil {
			// Handle EOF specifically: means the CSV was empty or contained only an empty header line.
			if err == io.EOF {
				t.logger.Debug("NewCSVReader: CSV empty or only header found (EOF after header read attempt).")
				// Return the table configured by opts, but without data/header.
				// It's ready for Render() which will likely output nothing or just borders if configured.
				return t, nil
			}
			// Log other read errors
			t.logger.Errorf("NewCSVReader: Error reading CSV header: %v", err)
			return nil, err // Return nil *Table on critical read error
		}
		stripBOM(headers)

		// Check if the read header is genuinely empty (e.g., a blank line in the CSV)
		isEmptyHeader := true
		for _, h := range headers {
			if h != "" {
				isEmptyHeader = false
				break
			}
		}

		if !isEmptyHeader {
			t.Header(headers) // Use the Table method to set the header data
			t.logger.Debugf("NewCSVReader: Header set from CSV: %v", headers)
		} else {
			t.logger.Debug("NewCSVReader: Read an empty header line, skipping setting table header.")
		}
	}

	// Process data rows
	rowCount := 0
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break // Reached the end of the CSV data
		}
		if err != nil {
			// Log other read errors during data processing
			t.logger.Errorf("NewCSVReader: Error reading CSV record: %v", err)
			return nil, err // Return nil *Table on critical read error
		}
		stripBOM(record)

		// Append the record to the table's internal buffer (for batch rendering).
		// The Table.Append method handles conversion and storage.
		if appendErr := t.Append(record); appendErr != nil {
			t.logger.Errorf("NewCSVReader: Error appending record #%d: %v", rowCount+1, appendErr)
			// Decide if append error is fatal. For now, let's treat it as fatal.
			return nil, appendErr
		}
		rowCount++
	}
	t.logger.Debugf("NewCSVReader: Finished reading CSV. Appended %d data rows.", rowCount)

	// Return the configured and populated table instance, ready for Render() call.
	return t, nil
}
