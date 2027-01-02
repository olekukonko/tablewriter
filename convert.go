package tablewriter

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/olekukonko/errors"
	"github.com/olekukonko/ll"

	"github.com/olekukonko/tablewriter/tw"
)

func (t *Table) applyCellFilters(cells []string, filter tw.CellFilter) []string {
	if cells == nil {
		return cells
	}
	if filter.Global != nil {
		t.logger.Debugf("convertCellsToStrings: Applying global filter to cells: %v", cells)
		cells = filter.Global(cells)
	}
	if len(filter.PerColumn) > 0 {
		t.logger.Debugf("convertCellsToStrings: Applying per-column filters to %d cells", len(cells))
		for i := 0; i < len(filter.PerColumn); i++ {
			if i < len(cells) && filter.PerColumn[i] != nil {
				originalCell := cells[i]
				cells[i] = filter.PerColumn[i](cells[i])
				if cells[i] != originalCell {
					t.logger.Debugf("  convertCellsToStrings: Col %d filter applied: '%s' -> '%s'", i, originalCell, cells[i])
				}
			} else if i >= len(cells) && filter.PerColumn[i] != nil {
				t.logger.Warnf("  convertCellsToStrings: Per-column filter defined for col %d, but item only produced %d cells. Filter for this column skipped.", i, len(cells))
			}
		}
	}
	return cells
}

// convertCellsToStrings converts a row to its raw string representation using specified cell config for filters.
// 'rowInput' can be []string, []any, or a custom type if t.stringer is set.
func (t *Table) convertCellsToStrings(rowInput any, cellCfg tw.CellConfig) ([]string, error) {
	t.logger.Debugf("convertCellsToStrings: Converting row: %v (type: %T)", rowInput, rowInput)

	if cells, ok := t.convertSliceToStrings(rowInput); ok {
		cells = t.applyCellFilters(cells, cellCfg.Filter)
		t.logger.Call(func(l *ll.Logger) {
			l.Debugf("convertCellsToStrings: Conversion and filtering completed, raw cells: %v", cells)
		})
		return cells, nil
	}

	var cells []string
	var err error
	// A struct row renders as one cell per field, even when the struct
	// also implements fmt.Stringer or tw.Formatter (its own String method,
	// or one promoted from an embedded field such as time.Time). Matching
	// Stringer first collapsed such rows to a single cell and dropped the
	// other fields. Structs with no exported fields (time.Time itself,
	// big.Int) still fall through to Stringer below, as does a table with
	// a custom stringer, which takes precedence in convertItemToCells.
	if t.stringer == nil && !isNilValue(rowInput) {
		if rv := reflect.ValueOf(rowInput); rv.Kind() == reflect.Struct ||
			(rv.Kind() == reflect.Ptr && rv.Elem().Kind() == reflect.Struct) {
			if _, values := t.extractFieldsAndValuesFromStruct(rowInput); len(values) > 0 {
				cells = values
			}
		}
	}
	if cells == nil {
		switch v := rowInput.(type) {
		case tw.Formatter:
			t.logger.Debugf("convertCellsToStrings: Input is a single tw.Formatter. Using Format().")
			cells = []string{""}
			if !isNilValue(v) {
				cells[0] = v.Format()
			}
		case fmt.Stringer:
			t.logger.Debugf("convertCellsToStrings: Input is a single fmt.Stringer. Using String().")
			cells = []string{""}
			if !isNilValue(v) {
				cells[0] = v.String()
			}
		default:
			t.logger.Debugf("convertCellsToStrings: Default case for type %T. Dispatching to convertItemToCells.", rowInput)
			cells, err = t.convertItemToCells(rowInput)
			if err != nil {
				t.logger.Errorf("convertCellsToStrings: Error from convertItemToCells for type %T: %v", rowInput, err)
				return nil, err
			}
		}
	}

	cells = t.applyCellFilters(cells, cellCfg.Filter)
	t.logger.Call(func(l *ll.Logger) {
		l.Debugf("convertCellsToStrings: Conversion and filtering completed, raw cells: %v", cells)
	})
	return cells, nil
}

// convertItemToCells is responsible for converting a single input item (which could be
// a struct, a basic type, or an item implementing Stringer/Formatter) into a slice
// of strings, where each string represents a cell for the table row.
func (t *Table) convertItemToCells(item any) ([]string, error) {
	t.logger.Debugf("convertItemToCells: Converting item of type %T", item)

	// User-defined table-wide stringer (t.stringer) takes highest precedence.
	if t.stringer != nil {
		res, err := t.convertToStringer(item)
		if err == nil {
			t.logger.Debugf("convertItemToCells: Used custom table stringer for type %T. Produced %d cells: %v", item, len(res), res)
			// A stringer may reuse its buffer on the next call. Keep a
			// separate row before filters edit it or Append stores it.
			return slices.Clone(res), nil
		}
		t.logger.Warnf("convertItemToCells: Custom table stringer was set but incompatible for type %T: %v. Will attempt other methods.", item, err)
	}

	// Handle untyped nil directly.
	if item == nil {
		t.logger.Debugf("convertItemToCells: Item is untyped nil. Returning single empty cell.")
		return []string{""}, nil
	}

	// Use the new unified struct parser. It handles pointers and embedding.
	// We only care about the values it returns.
	_, values := t.extractFieldsAndValuesFromStruct(item)
	if values != nil {
		t.logger.Debugf("convertItemToCells: Structs %T reflected into %d cells: %v", item, len(values), values)
		return values, nil
	}

	// Fallback for any other single item (e.g., basic types, or types that implement Stringer/Formatter).
	// This code path is now for non-struct types.
	if formatter, ok := item.(tw.Formatter); ok {
		t.logger.Debugf("convertItemToCells: Item (non-struct, type %T) is tw.Formatter. Using Format().", item)
		return []string{formatter.Format()}, nil
	}
	if stringer, ok := item.(fmt.Stringer); ok {
		t.logger.Debugf("convertItemToCells: Item (non-struct, type %T) is fmt.Stringer. Using String().", item)
		return []string{stringer.String()}, nil
	}

	// A slice or array that convertSliceToStrings does not list by type, such as
	// a named slice type, an array or a slice of another element type, is still
	// a row: one cell per element, like []string and []any.
	if rv := reflect.ValueOf(item); rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		cells := make([]string, rv.Len())
		for i := range cells {
			cells[i] = t.convertToString(rv.Index(i).Interface())
		}
		t.logger.Debugf("convertItemToCells: Item (type %T) is a slice or array. Expanded into %d cells.", item, len(cells))
		return cells, nil
	}

	t.logger.Debugf("convertItemToCells: Item (type %T) is a basic type. Treating as single cell via convertToString.", item)
	return []string{t.convertToString(item)}, nil
}

func (t *Table) convertSliceToStrings(rowInput any) ([]string, bool) {
	var cells []string
	switch v := rowInput.(type) {
	// Directly supported slice types
	case []string:
		cells = slices.Clone(v) // Callers may reuse v, and filters write into cells
	case []interface{}: // Catches variadic simple types grouped by Append
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = t.convertToString(val)
		}
	case []int:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.Itoa(val)
		}
	case []int8:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatInt(int64(val), 10)
		}
	case []int16:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatInt(int64(val), 10)
		}
	case []int32: // Also rune
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = t.convertToString(val)
		} // Use convertToString for potential rune
	case []int64:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatInt(val, 10)
		}
	case []uint:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatUint(uint64(val), 10)
		}
	case []uint8: // Also byte
		cells = make([]string, len(v))
		// If it's truly []byte, convertToString will handle it as a string.
		// If it's a slice of small numbers, convertToString will handle them individually.
		for i, val := range v {
			cells[i] = t.convertToString(val)
		}
	case []uint16:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatUint(uint64(val), 10)
		}
	case []uint32:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatUint(uint64(val), 10)
		}
	case []uint64:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatUint(val, 10)
		}
	case []float32:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatFloat(float64(val), 'f', -1, 32)
		}
	case []float64:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatFloat(val, 'f', -1, 64)
		}
	case []bool:
		cells = make([]string, len(v))
		for i, val := range v {
			cells[i] = strconv.FormatBool(val)
		}
	case []tw.Formatter:
		cells = make([]string, len(v))
		for i, val := range v {
			if !isNilValue(val) {
				cells[i] = val.Format()
			}
		}
	case []fmt.Stringer:
		cells = make([]string, len(v))
		for i, val := range v {
			if !isNilValue(val) {
				cells[i] = val.String()
			}
		}
	default:
		return nil, false
	}
	return cells, true
}

// convertToString converts a value to its string representation.
func (t *Table) convertToString(value any) string {
	if value == nil {
		return ""
	}
	// A nil pointer is empty like nil; calling its String method can panic (e.g. nil *time.Time).
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return ""
	}
	if s, ok := t.convertSQLNull(rv); ok {
		return s
	}
	switch v := value.(type) {
	case tw.Formatter:
		return v.Format()
	case io.Reader:
		const maxReadSize = 512
		var buf strings.Builder
		_, err := io.CopyN(&buf, v, maxReadSize)
		if err != nil && err != io.EOF {
			return fmt.Sprintf("[reader error: %v]", err) // Keep fmt.Sprintf for rare error case
		}
		if buf.Len() == maxReadSize {
			// A further Read may block on a stream or consume another byte.
			// Only concrete, finite in-memory readers can tell us whether
			// the preview exhausted their contents without reading again.
			switch r := v.(type) {
			case *strings.Reader:
				if r.Len() == 0 {
					return buf.String()
				}
			case *bytes.Reader:
				if r.Len() == 0 {
					return buf.String()
				}
			case *bytes.Buffer:
				if r.Len() == 0 {
					return buf.String()
				}
			}
			// The cut may fall inside a multi-byte character; drop the
			// partial bytes so the cell stays valid UTF-8.
			return trimIncompleteRune(buf.String()) + tw.CharEllipsis
		}
		return buf.String()
	case sql.NullString:
		if v.Valid {
			return v.String
		}
		return ""
	case sql.NullInt64:
		if v.Valid {
			return strconv.FormatInt(v.Int64, 10)
		}
		return ""
	case sql.NullInt32:
		if v.Valid {
			return strconv.FormatInt(int64(v.Int32), 10)
		}
		return ""
	case sql.NullInt16:
		if v.Valid {
			return strconv.FormatInt(int64(v.Int16), 10)
		}
		return ""
	case sql.NullByte:
		if v.Valid {
			return strconv.FormatUint(uint64(v.Byte), 10)
		}
		return ""
	case sql.NullFloat64:
		if v.Valid {
			return strconv.FormatFloat(v.Float64, 'f', -1, 64)
		}
		return ""
	case sql.NullBool:
		if v.Valid {
			return strconv.FormatBool(v.Bool)
		}
		return ""
	case sql.NullTime:
		if v.Valid {
			return v.Time.String()
		}
		return ""
	case []byte:
		return string(v)
	// Since Go 1.27 json.RawMessage has a String method that reports a nil
	// value as "null", so match it before fmt.Stringer to keep the cell empty.
	case json.RawMessage:
		return string(v)
	case *json.RawMessage:
		return string(*v)
	case error:
		return v.Error()
	case fmt.Stringer:
		return v.String()
	case string:
		return v
	case int:
		return strconv.FormatInt(int64(v), 10)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		if rv.Kind() == reflect.Ptr {
			return t.convertToString(rv.Elem().Interface())
		}
		// The []byte case does not match named types such as json.RawMessage
		// and sql.RawBytes, but they hold text just the same.
		if rv.Kind() == reflect.Slice && rv.Type().Elem() == reflect.TypeFor[byte]() {
			return string(rv.Bytes())
		}
		t.logger.Debugf("convertToString: Falling back to fmt.Sprintf for type %T", value)
		return fmt.Sprintf("%v", value) // Fallback for rare types
	}
}

// trimIncompleteRune removes a multi-byte character that was cut short at the
// end of s. Text that ends on a complete character, or that is not UTF-8 to
// begin with, is returned as it is.
func trimIncompleteRune(s string) string {
	for i := 1; i <= utf8.UTFMax && i <= len(s); i++ {
		if !utf8.RuneStart(s[len(s)-i]) {
			continue
		}
		if !utf8.FullRuneInString(s[len(s)-i:]) {
			return s[:len(s)-i]
		}
		break
	}
	return s
}

// convertSQLNull renders the generic sql.Null[T] like the concrete sql.Null*
// types handled in convertToString: the wrapped value when Valid, empty
// otherwise. Without this the struct falls through to fmt and cells show
// e.g. "{alice true}" instead of "alice".
func (t *Table) convertSQLNull(rv reflect.Value) (string, bool) {
	rt := rv.Type()
	if rt.Kind() != reflect.Struct || rt.PkgPath() != "database/sql" || !strings.HasPrefix(rt.Name(), "Null[") {
		return "", false
	}
	valid := rv.FieldByName("Valid")
	value := rv.FieldByName("V")
	if !valid.IsValid() || valid.Kind() != reflect.Bool || !value.IsValid() {
		return "", false
	}
	if !valid.Bool() {
		return "", true
	}
	return t.convertToString(value.Interface()), true
}

// convertToStringer invokes the table's stringer function with optional caching.
func (t *Table) convertToStringer(input any) ([]string, error) {
	// This function is now only called if t.stringer is non-nil.
	if t.stringer == nil {
		return nil, errors.New("internal error: convertToStringer called with nil t.stringer")
	}

	t.logger.Debugf("convertToString attempt %v using %v", input, t.stringer)

	inputType := reflect.TypeOf(input)

	// Cache lookup using twcache.LRU
	// This assumes t.stringerCache is *twcache.LRU[reflect.Type, reflect.Value]
	if t.stringerCache != nil {
		if cachedFunc, ok := t.stringerCache.Get(inputType); ok {
			t.logger.Debugf("convertToStringer: Cache hit for type %v", inputType)
			// We can proceed to call it immediately because it's already been validated/cached
			results := callStringer(cachedFunc, []reflect.Value{reflect.ValueOf(input)})
			if len(results) == 1 && results[0].Type() == reflect.TypeOf([]string{}) {
				return results[0].Interface().([]string), nil
			}
		}
	}

	stringerFuncVal := reflect.ValueOf(t.stringer)
	stringerFuncType := stringerFuncVal.Type()

	// Robust type checking for the stringer function
	validSignature := stringerFuncVal.Kind() == reflect.Func &&
		!stringerFuncVal.IsNil() &&
		stringerFuncType.NumIn() == 1 &&
		stringerFuncType.NumOut() == 1 &&
		stringerFuncType.Out(0) == reflect.TypeOf([]string{})

	if !validSignature {
		return nil, errors.Newf("table stringer (type %T) does not have signature func(SomeType) []string", t.stringer)
	}

	// Check if input is assignable to stringer's parameter type
	paramType := stringerFuncType.In(0)
	assignable := false
	if inputType != nil { // input is not untyped nil
		if inputType.AssignableTo(paramType) {
			assignable = true
		} else if paramType.Kind() == reflect.Interface && inputType.Implements(paramType) {
			assignable = true
		} else if paramType.Kind() == reflect.Interface && paramType.NumMethod() == 0 { // stringer expects interface{}
			assignable = true
		}
	} else if paramType.Kind() == reflect.Interface || (paramType.Kind() == reflect.Ptr && paramType.Elem().Kind() != reflect.Interface) {
		// If input is nil, it can be assigned if stringer expects an interface or a pointer type
		assignable = true
	}

	if !assignable {
		return nil, errors.Newf("input type %T cannot be passed to table stringer expecting %s", input, paramType)
	}

	var callArgs []reflect.Value
	if input == nil {
		// If input is nil, we must pass a zero value of the stringer's parameter type
		// if that type is a pointer or interface.
		callArgs = []reflect.Value{reflect.Zero(paramType)}
	} else {
		callArgs = []reflect.Value{reflect.ValueOf(input)}
	}

	resultValues := callStringer(stringerFuncVal, callArgs)

	// Add to cache if enabled (not nil) and input type is valid
	if t.stringerCache != nil && inputType != nil {
		t.stringerCache.Add(inputType, stringerFuncVal)
	}

	return resultValues[0].Interface().([]string), nil
}

func callStringer(fn reflect.Value, args []reflect.Value) []reflect.Value {
	if fn.Type().IsVariadic() {
		return fn.CallSlice(args)
	}
	return fn.Call(args)
}

// isNilValue reports whether v is nil or a nil pointer. Calling Format or
// String on a nil pointer can panic (e.g. a nil *time.Time), so such cells are
// rendered empty, as convertToString does.
func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Ptr && rv.IsNil()
}
