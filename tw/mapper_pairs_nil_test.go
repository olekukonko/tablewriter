package tw

import (
	"errors"
	"testing"
)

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
