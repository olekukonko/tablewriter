package renderer

import (
	"sync"
	"testing"

	"github.com/fatih/color"
)

// Apply must leave the caller's FG slice alone, spare capacity included.
// Colors built with append, as the RGB documentation suggests, usually have
// some, and tints derived from one base slice share it.
func TestTintApplyDoesNotWriteIntoFG(t *testing.T) {
	base := make(Colors, 1, 8)
	base[0] = color.FgRed
	spare := base[:cap(base)]
	for i := 1; i < len(spare); i++ {
		spare[i] = color.Attribute(-1)
	}

	tint := Tint{FG: base, BG: Colors{color.BgBlue, color.Bold}}
	tint.Apply("x")

	for i := 1; i < len(spare); i++ {
		if spare[i] != color.Attribute(-1) {
			t.Fatalf("Apply wrote %d into the FG backing array at index %d", spare[i], i)
		}
	}
	if len(tint.FG) != 1 || tint.FG[0] != color.FgRed {
		t.Errorf("FG changed: %v", tint.FG)
	}
}

// Two tints that extend the same base slice keep their own colors.
func TestTintApplySharedBase(t *testing.T) {
	previous := color.NoColor
	color.NoColor = false
	defer func() { color.NoColor = previous }()

	base := make(Colors, 1, 8)
	base[0] = color.FgRed
	onBlue := Tint{FG: base, BG: Colors{color.BgBlue}}
	onGreen := Tint{FG: base, BG: Colors{color.BgGreen}}

	wantBlue := color.New(color.FgRed, color.BgBlue).Sprint("x")
	wantGreen := color.New(color.FgRed, color.BgGreen).Sprint("x")

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if got := onBlue.Apply("x"); got != wantBlue {
				t.Errorf("blue tint = %q, want %q", got, wantBlue)
			}
		}()
		go func() {
			defer wg.Done()
			if got := onGreen.Apply("x"); got != wantGreen {
				t.Errorf("green tint = %q, want %q", got, wantGreen)
			}
		}()
	}
	wg.Wait()
}

func TestTintApplyUnchangedResults(t *testing.T) {
	previous := color.NoColor
	color.NoColor = false
	defer func() { color.NoColor = previous }()

	if got := (Tint{}).Apply("x"); got != "x" {
		t.Errorf("empty tint = %q, want the text unchanged", got)
	}
	if got, want := (Tint{FG: Colors{color.FgRed}}).Apply("x"), color.New(color.FgRed).Sprint("x"); got != want {
		t.Errorf("FG only = %q, want %q", got, want)
	}
	if got, want := (Tint{BG: Colors{color.BgBlue}}).Apply("x"), color.New(color.BgBlue).Sprint("x"); got != want {
		t.Errorf("BG only = %q, want %q", got, want)
	}
	if got, want := (Tint{FG: Colors{color.FgRed, color.Bold}, BG: Colors{color.BgBlue}}).Apply("x"), color.New(color.FgRed, color.Bold, color.BgBlue).Sprint("x"); got != want {
		t.Errorf("FG and BG = %q, want %q", got, want)
	}
}
