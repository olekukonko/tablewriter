package command

import (
	"encoding/csv"
	"io"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter/internal/csvinput"
)

// CSVConfig controls how CSV input is decoded and normalized.
type CSVConfig struct {
	Delimiter    string
	HasHeader    bool
	InferColumns bool
	Warnf        func(format string, args ...any)
}

func (cfg CSVConfig) warnf(format string, args ...any) {
	if cfg.Warnf != nil {
		cfg.Warnf(format, args...)
	}
}

// TableData is the parsed input shared between the CSV and JSON pipelines.
type TableData struct {
	Header    []string
	Rows      [][]string
	HasHeader bool
}

// Empty reports whether the input contained no header and no data rows.
func (d TableData) Empty() bool {
	return len(d.Header) == 0 && len(d.Rows) == 0
}

// MaxColumns returns the widest header or row in the data.
func (d TableData) MaxColumns() int {
	maxCols := len(d.Header)
	for _, row := range d.Rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	return maxCols
}

// Normalize pads the header and every row to the widest record with empty
// strings.
func (d *TableData) Normalize() {
	maxCols := d.MaxColumns()
	if len(d.Header) > 0 && len(d.Header) < maxCols {
		header := make([]string, maxCols)
		copy(header, d.Header)
		d.Header = header
	}
	for i, row := range d.Rows {
		if len(row) >= maxCols {
			continue
		}
		normalized := make([]string, maxCols)
		copy(normalized, row)
		d.Rows[i] = normalized
	}
}

// NewCSVReader builds a csv.Reader configured with the shared delimiter and
// ragged-row behavior. It is used directly by the command line streaming path.
func NewCSVReader(r io.Reader, cfg CSVConfig) *csv.Reader {
	reader := csvinput.NewReader(r)
	if cfg.Delimiter != "" {
		delimiter, ok := parseDelimiter(cfg.Delimiter)
		if !ok {
			cfg.warnf("Invalid or empty delimiter specified, using default comma ','.")
			delimiter = ','
		}
		reader.Comma = delimiter
	}
	if cfg.InferColumns {
		reader.FieldsPerRecord = -1
	} else {
		reader.FieldsPerRecord = 0
	}
	return reader
}

// ReadCSV reads all CSV records and splits them into header and rows. When
// InferColumns is enabled, records are normalized to the widest row; otherwise
// ragged input is reported as an error by encoding/csv.
func ReadCSV(r io.Reader, cfg CSVConfig) (TableData, error) {
	reader := NewCSVReader(r, cfg)
	records, err := reader.ReadAll()
	if err != nil {
		return TableData{HasHeader: cfg.HasHeader}, err
	}
	data := TableData{HasHeader: cfg.HasHeader}
	if len(records) == 0 {
		return data, nil
	}
	if cfg.HasHeader {
		data.Header = records[0]
		data.Rows = records[1:]
	} else {
		data.Rows = records
	}
	if cfg.InferColumns {
		data.Normalize()
	}
	return data, nil
}

func parseDelimiter(delimiter string) (rune, bool) {
	value := delimiter
	if value == "\\t" {
		value = "\t"
	}
	runeValue, _ := utf8.DecodeRuneInString(value)
	// Reject separators that encoding/csv would refuse on the first read.
	switch runeValue {
	case 0, '"', '\r', '\n', utf8.RuneError:
		return ',', false
	}
	return runeValue, true
}
