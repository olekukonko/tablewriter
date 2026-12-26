package tw

import (
	"slices"
	"testing"
)

type (
	column   int
	column8  uint8
	ratio    float64
	label    string
	priority int64
)

func TestMapperSortedKeysDefinedTypes(t *testing.T) {
	ints := Mapper[column, string]{10: "ten", 2: "two", 3: "three"}
	if got := ints.SortedKeys(); !slices.Equal(got, []column{2, 3, 10}) {
		t.Errorf("SortedKeys() with defined int keys = %v, want [2 3 10]", got)
	}

	small := Mapper[column8, string]{10: "ten", 2: "two"}
	if got := small.SortedKeys(); !slices.Equal(got, []column8{2, 10}) {
		t.Errorf("SortedKeys() with defined uint8 keys = %v, want [2 10]", got)
	}

	wide := Mapper[priority, string]{-1: "neg", 100: "hundred", 20: "twenty"}
	if got := wide.SortedKeys(); !slices.Equal(got, []priority{-1, 20, 100}) {
		t.Errorf("SortedKeys() with defined int64 keys = %v, want [-1 20 100]", got)
	}

	floats := Mapper[ratio, string]{10.5: "a", 2.5: "b", -3: "c"}
	if got := floats.SortedKeys(); !slices.Equal(got, []ratio{-3, 2.5, 10.5}) {
		t.Errorf("SortedKeys() with defined float keys = %v, want [-3 2.5 10.5]", got)
	}

	labels := Mapper[label, string]{"b": "b", "a": "a", "c": "c"}
	if got := labels.SortedKeys(); !slices.Equal(got, []label{"a", "b", "c"}) {
		t.Errorf("SortedKeys() with defined string keys = %v, want [a b c]", got)
	}
}

func TestMapperSortedKeysBuiltinsUnchanged(t *testing.T) {
	ints := Mapper[int, string]{10: "ten", 2: "two", -5: "neg"}
	if got := ints.SortedKeys(); !slices.Equal(got, []int{-5, 2, 10}) {
		t.Errorf("SortedKeys() with int keys = %v, want [-5 2 10]", got)
	}

	strs := Mapper[string, int]{"b": 1, "a": 2}
	if got := strs.SortedKeys(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("SortedKeys() with string keys = %v, want [a b]", got)
	}
}
