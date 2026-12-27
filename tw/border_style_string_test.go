package tw

import (
	"fmt"
	"testing"
)

// String indexed a fixed list of names with the value itself, so a value
// outside the defined styles panicked instead of being named.
func TestBorderStyleStringOutOfRange(t *testing.T) {
	for style, want := range map[BorderStyle]string{
		-1:             "BorderStyle(-1)",
		StyleHypno + 1: "BorderStyle(45)",
		1000:           "BorderStyle(1000)",
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("BorderStyle(%d).String() panicked: %v", int(style), r)
				}
			}()
			if got := style.String(); got != want {
				t.Errorf("BorderStyle(%d).String() = %q, want %q", int(style), got, want)
			}
		}()
	}
	if got, want := fmt.Sprint(BorderStyle(99)), "BorderStyle(99)"; got != want {
		t.Errorf("fmt.Sprint = %q, want %q", got, want)
	}
}

// Every defined style has a name of its own, and the last one is still the
// last entry of the list.
func TestBorderStyleStringDefined(t *testing.T) {
	for style, want := range map[BorderStyle]string{
		StyleNone:    "None",
		StyleLight:   "Light",
		StyleDefault: "Default",
		StyleCircuit: "Circuit",
		StyleHypno:   "Hypno",
	} {
		if got := style.String(); got != want {
			t.Errorf("BorderStyle(%d).String() = %q, want %q", int(style), got, want)
		}
	}
	seen := map[string]BorderStyle{}
	for style := range Styles {
		name := style.String()
		if other, dup := seen[name]; dup {
			t.Errorf("styles %d and %d share the name %q", int(style), int(other), name)
		}
		seen[name] = style
	}
}
