package renderer

import "testing"

// A partial SVGConfig must keep the defaults for the fields it does not set,
// like the other fields already did. Padding and MinColWidth used to be
// overwritten by their zero values and RowAltBG by the empty string, so
// NewSVG(SVGConfig{FontSize: 14}) silently lost the default padding,
// minimum column width, and alternating row background.
func TestNewSVGPartialConfigKeepsDefaults(t *testing.T) {
	def := NewSVG().config
	got := NewSVG(SVGConfig{FontSize: 14}).config
	if got.FontSize != 14 {
		t.Errorf("FontSize = %v, want 14", got.FontSize)
	}
	if got.Padding != def.Padding {
		t.Errorf("Padding = %v, want default %v", got.Padding, def.Padding)
	}
	if got.MinColWidth != def.MinColWidth {
		t.Errorf("MinColWidth = %v, want default %v", got.MinColWidth, def.MinColWidth)
	}
	if got.RowAltBG != def.RowAltBG {
		t.Errorf("RowAltBG = %q, want default %q", got.RowAltBG, def.RowAltBG)
	}

	// Explicit values still win.
	got = NewSVG(SVGConfig{Padding: 9, MinColWidth: 42, RowAltBG: "red", ScaleFactor: 2}).config
	if got.Padding != 9 || got.MinColWidth != 42 || got.RowAltBG != "red" || got.ScaleFactor != 2 {
		t.Errorf("explicit config not applied: %+v", got)
	}
}
