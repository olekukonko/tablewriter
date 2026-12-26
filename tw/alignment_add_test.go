package tw

import (
	"slices"
	"testing"
)

// Add used to return only its arguments and drop the alignments already held.
func TestAlignmentAddKeepsExisting(t *testing.T) {
	base := Alignment{AlignLeft, AlignCenter}
	got := base.Add(AlignRight, AlignNone)

	want := Alignment{AlignLeft, AlignCenter, AlignRight, AlignNone}
	if !slices.Equal(got, want) {
		t.Errorf("Add() = %v, want %v", got, want)
	}
	if !slices.Equal(base, Alignment{AlignLeft, AlignCenter}) {
		t.Errorf("Add() changed the receiver: %v", base)
	}

	// The result must not share memory with the receiver.
	got[0] = AlignRight
	if base[0] != AlignLeft {
		t.Errorf("Add() result aliases the receiver: %v", base)
	}

	if got := (Alignment(nil)).Add(AlignLeft); !slices.Equal(got, Alignment{AlignLeft}) {
		t.Errorf("nil.Add() = %v, want [left]", got)
	}
	if got := base.Add(); !slices.Equal(got, base) {
		t.Errorf("Add() with no arguments = %v, want %v", got, base)
	}
}
