package command

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type jsonObject []jsonField

type jsonField struct {
	key   string
	value any
}

// ParseJSONTable decodes JSON input into a header and rows. Supported shapes
// are arrays of objects, arrays of arrays, objects with "headers"/"columns"
// and "rows", objects with a "data" array, and plain objects. A UTF-8 signature
// at the start of the input is ignored.
func ParseJSONTable(input string, useHeader bool) ([]string, [][]string, bool, error) {
	input = strings.TrimPrefix(input, utf8BOM)
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	value, err := decodeJSONValue(decoder, 0)
	if err != nil {
		if errors.Is(err, io.EOF) && strings.TrimSpace(input) != "" {
			err = io.ErrUnexpectedEOF
		}
		return nil, nil, useHeader, normalizeJSONError(err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err != nil {
			return nil, nil, useHeader, normalizeJSONError(err)
		}
		return nil, nil, useHeader, fmt.Errorf("unexpected trailing JSON data")
	}
	return jsonValueToTable(value, useHeader)
}

// maxJSONDepth is how deeply arrays and objects may be nested, the limit
// encoding/json applies to its own decoding. Every level is a call on the
// stack, so input without a limit can exhaust it, which ends the process.
const maxJSONDepth = 10000

var errJSONDepth = fmt.Errorf("JSON input is nested more than %d levels deep", maxJSONDepth)

func decodeJSONValue(decoder *json.Decoder, depth int) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}
	if depth >= maxJSONDepth {
		return nil, errJSONDepth
	}
	switch delim {
	case '{':
		object := make(jsonObject, 0)
		positions := make(map[string]int)
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("invalid JSON object key")
			}
			value, err := decodeJSONValue(decoder, depth+1)
			if err != nil {
				return nil, err
			}
			if i, exists := positions[key]; exists {
				object[i].value = value
				continue
			}
			positions[key] = len(object)
			object = append(object, jsonField{key: key, value: value})
		}
		if _, err := decoder.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
		return object, nil
	case '[':
		array := make([]any, 0)
		for decoder.More() {
			value, err := decodeJSONValue(decoder, depth+1)
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		if _, err := decoder.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
		return array, nil
	default:
		return nil, fmt.Errorf("unexpected JSON delimiter %q", delim)
	}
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

func jsonObjectLookup(object jsonObject, key string) (any, bool) {
	for _, field := range object {
		if field.key == key {
			return field.value, true
		}
	}
	return nil, false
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
		var b strings.Builder
		writeJSONValue(&b, value)
		return b.String()
	}
}

// writeJSONValue writes a nested value as compact JSON. Object keys keep the
// order of the input, and <, > and & are written as they are: the text is
// shown in a cell, not embedded in HTML.
func writeJSONValue(b *strings.Builder, value any) {
	switch value := value.(type) {
	case nil:
		b.WriteString("null")
	case string:
		writeJSONString(b, value)
	case json.Number:
		b.WriteString(value.String())
	case bool:
		if value {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case jsonObject:
		b.WriteByte('{')
		for i, field := range value {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONString(b, field.key)
			b.WriteByte(':')
			writeJSONValue(b, field.value)
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, item := range value {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONValue(b, item)
		}
		b.WriteByte(']')
	default:
		fmt.Fprint(b, value)
	}
}

func writeJSONString(b *strings.Builder, s string) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(s); err != nil {
		b.WriteString(strconv.Quote(s))
		return
	}
	b.Write(bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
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

func normalizeJSONError(err error) error {
	if err == nil {
		return nil
	}
	// With jsonv2, Decoder.Token rejects the opening delimiter before
	// decodeJSONValue can report the limit. The decoder has no exported sentinel.
	if err.Error() == "exceeded max depth" {
		return errJSONDepth
	}
	if errors.Is(err, io.ErrUnexpectedEOF) || err.Error() == "unexpected EOF" {
		return errors.New("unexpected end of JSON input")
	}
	return err
}
