package tw

import (
	"slices"
	"testing"
)

func TestSlicerPrependPreservesPrefix(t *testing.T) {
	values := []string{"prefix", "keep", "also keep"}
	got := Slicer[string]{"a", "b"}.Prepend(values[:1]...)

	if want := []string{"prefix", "a", "b"}; !slices.Equal(got, want) {
		t.Fatalf("Prepend() = %v, want %v", got, want)
	}
	if want := []string{"prefix", "keep", "also keep"}; !slices.Equal(values, want) {
		t.Errorf("Prepend changed the input to %v, want %v", values, want)
	}
}
