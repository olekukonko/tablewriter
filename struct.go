package tablewriter

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/olekukonko/tablewriter/tw"
)

// Recognized keys for the `tw` struct tag. Centralizing them here means the
// parser switch, and anything that documents or tests the tag vocabulary,
// all refer back to one definition instead of duplicating string literals.
//
// Note: Go struct tags are raw string literals, so a tag written on a field
// (e.g. `tw:"align=left"`) can never reference these constants directly -
// that part of the duplication is a language limitation, not a design
// choice. What these constants buy us is refactor-safety on the parsing
// side: renaming a key is a one-line change instead of a grep-and-pray.
const (
	twKeyAlign = "align"

	twKeyAutoFormat  = "auto_format"
	twKeyHeaderAlign = "header_align"
	twKeyMaxWidth    = "max_width"
	twKeyName        = "name"
	twKeyPadLeft     = "pad_left"
	twKeyPadRight    = "pad_right"
	twKeyTrimSpace   = "trim_space"
	twKeyTrimTab     = "trim_tab"
	twKeyWrap        = "wrap"
	twTagSkip        = "-" // valid as the entire tag, or as a bare key/part
)

// Options read from legacy tags (json, db, ...) that blank a field's cell.
const (
	legacyOptOmitEmpty = "omitempty"
	legacyOptOmitZero  = "omitzero"
)

// extractFieldsAndValuesFromStruct is the single source of truth for struct
// reflection. It initiates recursive extraction starting at column offset 0.
func (t *Table) extractFieldsAndValuesFromStruct(sample interface{}) ([]string, []string) {
	return t.extractFieldsAndValuesFromStructWithOffset(sample, 0)
}

// extractFieldsAndValuesFromStructWithOffset recursively processes a struct,
// handling pointers and embedded structs, and natively parses the readable
// 'tw' struct tag. colOffset is the absolute column index of this struct's
// first field, used to keep embedded structs' per-column config (alignment,
// width, padding) addressed correctly within the parent's column layout.
func (t *Table) extractFieldsAndValuesFromStructWithOffset(sample interface{}, colOffset int) ([]string, []string) {
	return t.extractStructFields(reflect.ValueOf(sample), colOffset, make(map[reflect.Type]bool), true)
}

// extractHeadersFromStruct is a thin wrapper around the unified extraction
// function below. It only cares about the header names.
func (t *Table) extractHeadersFromStruct(sample interface{}) []string {
	// Converting an io.Reader field here would consume it before Append.
	headers, _ := t.extractStructFields(reflect.ValueOf(sample), 0, make(map[reflect.Type]bool), false)
	return headers
}

// nilTypes prevents recursive embedded pointer types from expanding forever
// when their missing values are replaced with zero structs for the schema.
// It works on reflect.Value rather than interface{} so that an unexported
// embedded struct can be walked: its exported fields are promoted and can be
// read, even though the embedded value itself cannot be turned into an
// interface.
func (t *Table) extractStructFields(v reflect.Value, colOffset int, nilTypes map[reflect.Type]bool, readValues bool) ([]string, []string) {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, nil
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, nil
	}

	typ := v.Type()
	headers := make([]string, 0, typ.NumField())
	values := make([]string, 0, typ.NumField())

	// Apply structural table configuration (alignment, width, padding, ...)
	// only on the first row, to avoid redundant work on every appended row
	// in Bulk(). Field tags are identical across rows of the same struct
	// type, so re-applying them on every row would be wasted reflection and
	// map writes, not a behavior change. Nil rows have no tags to read, so
	// they do not count as the first row.
	isFirstPass := len(t.rows) == t.nilRows

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := v.Field(i)

		// Both T and *T promote exported fields even when T is unexported.
		// Walk the embedded value without calling Interface on it.
		fieldType := field.Type
		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}
		embeddedStruct := field.Anonymous && fieldType.Kind() == reflect.Struct
		if field.PkgPath != "" && !embeddedStruct {
			continue
		}

		var legacyTagName string
		skipField := false
		twTag := field.Tag.Get("tw")

		// Check legacy priority tags (e.g., json, db) for fallback headers
		for _, tagKey := range t.config.Behavior.Structs.Tags {
			tagValue := field.Tag.Get(tagKey)
			if tagValue != "" {
				if tagValue == "-" {
					skipField = true
					break
				}
				legacyTagName = tagValue
				break
			}
		}

		// Resolve skip tags before recursing or changing column configuration.
		for _, p := range strings.Split(twTag, ",") {
			kv := strings.SplitN(p, "=", 2)
			if strings.TrimSpace(kv[0]) == twTagSkip {
				skipField = true
				break
			}
		}
		if skipField {
			continue
		}

		// Handle embedded structs recursively, tracking absolute column offset.
		if embeddedStruct {
			embedded := fieldValue
			nilEmbedded := fieldValue.Kind() == reflect.Ptr && fieldValue.IsNil()
			if nilEmbedded {
				if nilTypes[fieldValue.Type()] {
					continue
				}
				nilTypes[fieldValue.Type()] = true
				embedded = reflect.Zero(fieldType)
			}
			h, val := t.extractStructFields(embedded, colOffset+len(headers), nilTypes, readValues)
			if nilEmbedded {
				delete(nilTypes, fieldValue.Type())
				for j := range val {
					val[j] = ""
				}
			}
			if h != nil {
				headers = append(headers, h...)
				values = append(values, val...)
			}
			continue
		}

		// Determine base header name (Fallback: legacy tag -> field name).
		// Title-case it now, before any 'tw' name= override is applied below.
		// This matters for multi-word Go field names like "KeepMe": titling
		// it here turns it into "KEEPME" (one word, already uppercase), so
		// the render-time AutoFormat pass (which splits camelCase on case
		// transitions to insert spaces) has no lowercase-to-uppercase
		// transition left to find and won't turn it into "KEEP ME". An
		// explicit tw:"name=..." value is taken verbatim instead, after
		// this point, and intentionally skips this step to preserve casing.
		headerName := field.Name
		if name := strings.Split(legacyTagName, ",")[0]; name != "" {
			headerName = name
		}
		headerName = tw.Title(headerName)

		// Absolute column index this field will occupy in the rendered table
		colIdx := colOffset + len(headers)

		// Parse the 'tw' struct tag schema
		if twTag != "" {
			parts := strings.Split(twTag, ",")
			for _, p := range parts {
				kv := strings.SplitN(p, "=", 2)
				key := strings.TrimSpace(kv[0])

				if len(kv) != 2 {
					continue
				}

				val := kv[1] // Do not TrimSpace val yet, to preserve padding spaces
				valTrimmed := strings.TrimSpace(val)

				switch key {
				case twKeyName:
					headerName = val // Use exact string, preserve casing

				// Per-Column Configurations
				case twKeyAlign:
					if isFirstPass {
						align := t.parseTwAlign(valTrimmed)
						t.setTwColumnAlignment(tw.Row, colIdx, align)
						t.setTwColumnAlignment(tw.Footer, colIdx, align)
					}
				case twKeyHeaderAlign:
					if isFirstPass {
						t.setTwColumnAlignment(tw.Header, colIdx, t.parseTwAlign(valTrimmed))
					}
				case twKeyMaxWidth:
					if isFirstPass {
						if mw, err := strconv.Atoi(valTrimmed); err == nil && mw > 0 {
							t.setTwColumnMaxWidth(colIdx, mw)
						}
					}
				case twKeyPadLeft:
					if isFirstPass {
						t.setTwColumnPadding(colIdx, val, true)
					}
				case twKeyPadRight:
					if isFirstPass {
						t.setTwColumnPadding(colIdx, val, false)
					}

				// Table-wide configurations. These cannot be scoped to a
				// single column: TrimSpace/TrimTab are a single flag on
				// t.config.Behavior used for every cell in the table
				// (header, row and footer alike), and Header.Formatting
				// .AutoFormat is one flag per section, not a per-column
				// array like Alignment.PerColumn is. Setting one of
				// these on a field changes that behavior for every
				// other column too, including ones processed earlier.
				// Whichever field sets a given key last "wins" for the
				// whole table. If genuinely independent per-column
				// control is needed, these settings don't belong in a
				// per-field tag - that would require making
				// CellFormatting per-column-aware first.
				case twKeyTrimSpace:
					if isFirstPass {
						t.config.Behavior.TrimSpace = t.parseTwState(valTrimmed)
					}
				case twKeyTrimTab:
					if isFirstPass {
						t.config.Behavior.TrimTab = t.parseTwState(valTrimmed)
					}
				case twKeyAutoFormat:
					if isFirstPass {
						t.config.Header.Formatting.AutoFormat = t.parseTwState(valTrimmed)
					}
				case twKeyWrap:
					if isFirstPass {
						if wrap, ok := tw.ParseAutoWrap(valTrimmed); ok {
							t.config.Row.Formatting.AutoWrap = wrap
						}
					}
				}
			}
		}

		headers = append(headers, headerName)
		if !readValues {
			continue
		}

		// Extract value
		value := ""
		if !omitField(legacyTagName, fieldValue) {
			value = t.convertToString(fieldValue.Interface())
		}
		values = append(values, value)
	}

	return headers, values
}

// omitField reports whether a field's cell should be left blank because its
// legacy tag (json, db, ...) carries the omitempty or omitzero option.
//
// omitempty blanks zero values and, as encoding/json does, empty slices and
// maps. omitzero blanks zero values, using the type's IsZero method when it
// has one, so a time.Time with a location but no instant counts as zero too.
func omitField(tag string, v reflect.Value) bool {
	opts := strings.Split(tag, ",")[1:]
	if slices.Contains(opts, legacyOptOmitEmpty) {
		if v.IsZero() {
			return true
		}
		switch v.Kind() {
		case reflect.Slice, reflect.Map:
			if v.Len() == 0 {
				return true
			}
		}
	}
	if slices.Contains(opts, legacyOptOmitZero) {
		return isZeroValue(v)
	}
	return false
}

// isZeroValue reports whether v is zero, preferring an IsZero() bool method,
// on the value or its address, over reflect's field-by-field comparison.
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if v.IsNil() {
			return true
		}
	}
	if z, ok := v.Interface().(interface{ IsZero() bool }); ok {
		return z.IsZero()
	}
	if v.CanAddr() {
		if z, ok := v.Addr().Interface().(interface{ IsZero() bool }); ok {
			return z.IsZero()
		}
	}
	return v.IsZero()
}

// Configuration Helper Methods

func (t *Table) parseTwAlign(val string) tw.Align {
	if align, ok := tw.ParseAlign(val); ok {
		return align
	}
	return tw.AlignDefault
}

func (t *Table) parseTwState(val string) tw.State {
	if strings.ToLower(val) == "true" {
		return tw.On
	}
	return tw.Off
}

func (t *Table) setTwColumnAlignment(pos tw.Position, colIdx int, align tw.Align) {
	var alignConfig *[]tw.Align
	switch pos {
	case tw.Header:
		alignConfig = &t.config.Header.Alignment.PerColumn
	case tw.Row:
		alignConfig = &t.config.Row.Alignment.PerColumn
	case tw.Footer:
		alignConfig = &t.config.Footer.Alignment.PerColumn
	}

	if alignConfig != nil {
		if *alignConfig == nil {
			*alignConfig = make([]tw.Align, colIdx+1)
		}
		for len(*alignConfig) <= colIdx {
			*alignConfig = append(*alignConfig, tw.Skip)
		}
		(*alignConfig)[colIdx] = align
	}
}

// setTwColumnMaxWidth records a per-column max width for the header, row,
// and footer sections. This must operate on pointers to the actual config
// fields, not copies: tw.CellWidth.PerColumn is a map, and on a table that
// has never had a per-column width set before, that map is nil. Ranging
// over a []tw.CellWidth of *values* would initialize the map only on a
// local copy of the struct, which is discarded at the end of the loop body
// - the real t.config.*.ColMaxWidths.PerColumn would stay nil and the tag
// would silently do nothing. See setTwColumnPadding below for the same
// pattern done correctly, which this mirrors.
func (t *Table) setTwColumnMaxWidth(colIdx, mw int) {
	configs := []*tw.CellWidth{
		&t.config.Header.ColMaxWidths,
		&t.config.Row.ColMaxWidths,
		&t.config.Footer.ColMaxWidths,
	}
	for _, cfg := range configs {
		if cfg.PerColumn == nil {
			cfg.PerColumn = tw.NewMapper[int, int]()
		}
		cfg.PerColumn.Set(colIdx, mw)
	}
}

func (t *Table) setTwColumnPadding(colIdx int, padStr string, isLeft bool) {
	configs := []*tw.CellPadding{&t.config.Header.Padding, &t.config.Row.Padding, &t.config.Footer.Padding}

	for _, p := range configs {
		if p.PerColumn == nil {
			p.PerColumn = make([]tw.Padding, colIdx+1)
		}
		for len(p.PerColumn) <= colIdx {
			p.PerColumn = append(p.PerColumn, tw.Padding{})
		}

		// Overwrite below makes empty sides literal, so a column without
		// its own padding must start from the section default.
		if !p.PerColumn[colIdx].Paddable() {
			p.PerColumn[colIdx] = p.Global
		}

		if isLeft {
			p.PerColumn[colIdx].Left = padStr
		} else {
			p.PerColumn[colIdx].Right = padStr
		}
		p.PerColumn[colIdx].Overwrite = true
	}
}
