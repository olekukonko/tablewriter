package command

import "strings"

// InputConfig controls the shared CSV/JSON input pipeline used by the WASM
// front end.
type InputConfig struct {
	Format       string
	Delimiter    string
	HasHeader    bool
	InferColumns bool
	Warnf        func(format string, args ...any)
}

// InputResult is the parsed table plus the resolved input format.
type InputResult struct {
	Data   TableData
	Format string
}

// ParseInput parses CSV or JSON input and normalizes every record to the same
// column count. The resolved format is returned even when parsing fails.
func ParseInput(input string, cfg InputConfig) (InputResult, error) {
	format := ResolveInputFormat(cfg.Format, input)
	result := InputResult{Format: format}

	if format == "json" {
		header, rows, effectiveUseHeader, err := ParseJSONTable(input, cfg.HasHeader)
		if err != nil {
			return result, err
		}
		result.Data = TableData{
			Header:    header,
			Rows:      rows,
			HasHeader: effectiveUseHeader,
		}
		result.Data.Normalize()
		return result, nil
	}

	data, err := ReadCSV(strings.NewReader(input), CSVConfig{
		Delimiter:    cfg.Delimiter,
		HasHeader:    cfg.HasHeader,
		InferColumns: cfg.InferColumns,
		Warnf:        cfg.Warnf,
	})
	if err != nil {
		return result, err
	}
	data.Normalize()
	result.Data = data
	return result, nil
}

// utf8BOM is the UTF-8 signature some editors and tools write at the start of a file.
const utf8BOM = "\ufeff"

// ResolveInputFormat resolves "auto" by inspecting the first non-space byte of
// the input, after an optional UTF-8 signature. Invalid explicit formats fall
// back to auto-detection.
func ResolveInputFormat(requested, input string) string {
	format := strings.ToLower(strings.TrimSpace(requested))
	if format != "csv" && format != "json" {
		format = "auto"
	}
	if format == "auto" {
		trimmed := strings.TrimSpace(strings.TrimPrefix(input, utf8BOM))
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			return "json"
		}
		return "csv"
	}
	return format
}
