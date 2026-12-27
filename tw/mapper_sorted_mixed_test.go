package tw

import (
	"slices"
	"testing"
)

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
