package tw

import (
	"errors"
	"math"
	"slices"
	"testing"
)

type (
	column   int
	column8  uint8
	label    string
	priority int64
	ratio    float64
)

func checkIntegerKeys[K int8 | int16 | uint8 | uint16 | uint32 | uintptr](t *testing.T) {
	t.Helper()
	m := Mapper[K, string]{10: "ten", 2: "two"}
	if got := m.SortedKeys(); !slices.Equal(got, []K{2, 10}) {
		t.Errorf("%T.SortedKeys() = %v, want [2 10]", m, got)
	}
}

func TestMapperClearNaNKeys(t *testing.T) {
	m := Mapper[float64, string]{math.NaN(): "missing", 1: "one"}
	alias := m
	m.Clear()
	if len(alias) != 0 {
		t.Fatalf("Clear left %d entries", len(alias))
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

func TestMapperSortedKeysNaN(t *testing.T) {
	m := Mapper[float64, int]{
		3: 0, math.NaN(): 1, -1: 2, math.Inf(1): 3, math.NaN(): 4, math.Inf(-1): 5,
	}
	want := []float64{math.NaN(), math.NaN(), math.Inf(-1), -1, 3, math.Inf(1)}
	if got := m.SortedKeys(); slices.Compare(got, want) != 0 {
		t.Errorf("SortedKeys() = %v, want %v", got, want)
	}
}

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

func TestMapperSortedKeysIntegerWidths(t *testing.T) {
	checkIntegerKeys[int8](t)
	checkIntegerKeys[int16](t)
	checkIntegerKeys[uint8](t)
	checkIntegerKeys[uint16](t)
	checkIntegerKeys[uint32](t)
	checkIntegerKeys[uintptr](t)
}

// A Mapper keyed by an interface type can hold keys of different kinds.
// SortedKeys read the second key of a pair as the kind of the first, which
// panics in reflect when they differ.
func TestMapperSortedKeysMixedKinds(t *testing.T) {
	for name, tc := range map[string]struct {
		m    Mapper[any, int]
		want []any
	}{
		"int and string":   {Mapper[any, int]{"b": 0, 2: 0, "a": 0, 1: 0}, []any{1, 2, "a", "b"}},
		"int and uint":     {Mapper[any, int]{uint(1): 0, 2: 0, 1: 0}, []any{1, 2, uint(1)}},
		"int and float":    {Mapper[any, int]{2.5: 0, 3: 0, 1.5: 0}, []any{3, 1.5, 2.5}},
		"nil key":          {Mapper[any, int]{2: 0, nil: 0, 1: 0}, []any{nil, 1, 2}},
		"other kinds last": {Mapper[any, int]{true: 0, "a": 0, 1: 0}, []any{1, "a", true}},
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: SortedKeys panicked: %v", name, r)
				}
			}()
			if got := tc.m.SortedKeys(); !slices.Equal(got, tc.want) {
				t.Errorf("%s: SortedKeys() = %v, want %v", name, got, tc.want)
			}
		}()
	}
}

// Keys of one kind are ordered as before.
func TestMapperSortedKeysSingleKindInInterface(t *testing.T) {
	m := Mapper[any, int]{3: 0, 1: 0, 2: 0}
	if got, want := m.SortedKeys(), []any{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("SortedKeys() = %v, want %v", got, want)
	}
}

// An untyped nil carries no type, so the type assertion NewMapperFromPairs
// made on each item failed for it and the whole pair was left out, although
// nil is an ordinary value of an interface, pointer or slice type.
func TestNewMapperFromPairsKeepsNilValues(t *testing.T) {
	anyValues := NewMapperFromPairs[string, any]("a", nil, "b", 1)
	if !anyValues.Has("a") || anyValues.Get("a") != nil || anyValues.Len() != 2 {
		t.Errorf("any values = %v, want a:<nil> b:1", anyValues)
	}

	boom := errors.New("boom")
	errValues := NewMapperFromPairs[string, error]("ok", nil, "bad", boom)
	if !errValues.Has("ok") || errValues.Get("ok") != nil || errValues.Get("bad") != boom {
		t.Errorf("error values = %v, want ok:<nil> bad:boom", errValues)
	}

	pointers := NewMapperFromPairs[string, *int]("p", nil)
	if !pointers.Has("p") || pointers.Get("p") != nil {
		t.Errorf("pointer values = %v, want p:<nil>", pointers)
	}

	slices := NewMapperFromPairs[int, []string](0, nil, 1, []string{"x"})
	if !slices.Has(0) || slices.Get(0) != nil || len(slices.Get(1)) != 1 {
		t.Errorf("slice values = %v, want 0:[] 1:[x]", slices)
	}

	keys := NewMapperFromPairs[any, int](nil, 1, "k", 2)
	if !keys.Has(nil) || keys.Get(nil) != 1 || keys.Len() != 2 {
		t.Errorf("any keys = %v, want <nil>:1 k:2", keys)
	}
}

// nil is not a value of a type that cannot be nil, and a value of another
// type is still left out.
func TestNewMapperFromPairsSkipsMismatchedItems(t *testing.T) {
	m := NewMapperFromPairs[string, int]("a", nil, "b", "two", nil, 3, 4, 5, "c", 6, "odd")
	if m.Len() != 1 || m.Get("c") != 6 {
		t.Errorf("got %v, want only c:6", m)
	}
}
