package command

import "github.com/olekukonko/tablewriter/tw"

// HeaderCellConfig builds the header cell configuration shared by the command
// line and WASM front ends.
func HeaderCellConfig(alignFlag, wrapFlag string) tw.CellConfig {
	align := tw.AlignCenter
	if parsed, ok := tw.ParseAlign(alignFlag); ok && parsed != tw.AlignNone {
		align = parsed
	}
	cfgFmt := tw.CellFormatting{AutoFormat: tw.On}
	if wrap, ok := tw.ParseAutoWrap(wrapFlag); ok {
		cfgFmt.AutoWrap = wrap
	} else {
		cfgFmt.AutoWrap = tw.WrapTruncate
	}
	return tw.CellConfig{
		Formatting: cfgFmt,
		Alignment:  tw.CellAlignment{Global: align},
		Padding:    tw.CellPadding{Global: tw.Padding{Left: " ", Right: " "}},
	}
}

// RowCellConfig builds the body cell configuration shared by the command line
// and WASM front ends.
func RowCellConfig(alignFlag, wrapFlag string) tw.CellConfig {
	align := tw.AlignLeft
	if parsed, ok := tw.ParseAlign(alignFlag); ok && parsed != tw.AlignNone {
		align = parsed
	}
	cfgFmt := tw.CellFormatting{}
	if wrap, ok := tw.ParseAutoWrap(wrapFlag); ok {
		cfgFmt.AutoWrap = wrap
	} else {
		cfgFmt.AutoWrap = tw.WrapNormal
	}
	return tw.CellConfig{
		Formatting: cfgFmt,
		Alignment:  tw.CellAlignment{Global: align},
		Padding:    tw.CellPadding{Global: tw.Padding{Left: " ", Right: " "}},
	}
}

// WarnUnknownCellFlags reports an alignment or wrap mode that is not one of
// the known names. HeaderCellConfig and RowCellConfig fall back to their
// defaults for such a value; without a warning a typo goes unnoticed.
func WarnUnknownCellFlags(alignFlag, wrapFlag string, warnf func(format string, args ...any)) {
	if warnf == nil {
		return
	}
	if _, ok := tw.ParseAlign(alignFlag); !ok {
		warnf("Unknown alignment '%s', using the defaults (none|left|right|center).", alignFlag)
	}
	if _, ok := tw.ParseAutoWrap(wrapFlag); !ok {
		warnf("Unknown wrap mode '%s', using the defaults (normal|truncate|break|none).", wrapFlag)
	}
}
