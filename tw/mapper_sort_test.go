package tw

import (
	"slices"
	"testing"
)

func TestMapperSortedKeysIntegerWidths(t *testing.T) {
	checkIntegerKeys[int8](t)
	checkIntegerKeys[int16](t)
	checkIntegerKeys[uint8](t)
	checkIntegerKeys[uint16](t)
	checkIntegerKeys[uint32](t)
	checkIntegerKeys[uintptr](t)
}

func checkIntegerKeys[K int8 | int16 | uint8 | uint16 | uint32 | uintptr](t *testing.T) {
	t.Helper()
	m := Mapper[K, string]{10: "ten", 2: "two"}
	if got := m.SortedKeys(); !slices.Equal(got, []K{2, 10}) {
		t.Errorf("%T.SortedKeys() = %v, want [2 10]", m, got)
	}
}
