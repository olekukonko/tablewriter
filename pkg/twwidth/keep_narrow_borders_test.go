package twwidth

import "testing"

func TestSetEastAsianPreservesNarrowBorders(t *testing.T) {
	orig := globalOptions
	t.Cleanup(func() { SetOptions(orig) })
	SetForceNarrow(true)
	SetEastAsian(true)
	if !globalOptions.ForceNarrowBorders {
		t.Fatal("SetEastAsian cleared ForceNarrowBorders")
	}
}
