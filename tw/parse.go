package tw

import "strings"

// ParseAlign resolves an alignment name.
func ParseAlign(value string) (Align, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "left":
		return AlignLeft, true
	case "right":
		return AlignRight, true
	case "center":
		return AlignCenter, true
	case "none":
		return AlignNone, true
	default:
		return AlignNone, false
	}
}

// ParseAutoWrap resolves a wrap mode name.
func ParseAutoWrap(value string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "truncate":
		return WrapTruncate, true
	case "break":
		return WrapBreak, true
	case "none":
		return WrapNone, true
	case "normal":
		return WrapNormal, true
	default:
		return WrapNormal, false
	}
}

// ParseMergeMode resolves a merge mode name.
func ParseMergeMode(value string) int {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "horizontal":
		return MergeHorizontal
	case "vertical":
		return MergeVertical
	case "both":
		return MergeBoth
	case "hierarchical":
		return MergeHierarchical
	default:
		return MergeNone
	}
}

// ParseSymbols resolves a symbol style name to its Symbols implementation.
func ParseSymbols(name string) (Symbols, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	switch key {
	case "", "default", "light":
		return NewSymbols(StyleLight), true
	case "none", "nothing":
		return NewSymbols(StyleNone), true
	case "tech":
		return NewSymbols(StyleCircuit), true
	case "8-bit":
		return NewSymbols(Style8Bit), true
	}
	for style, styleName := range Styles {
		if string(styleName) == key {
			return NewSymbols(style), true
		}
	}
	return nil, false
}
