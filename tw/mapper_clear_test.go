package tw

import (
	"math"
	"testing"
)

func TestMapperClearNaNKeys(t *testing.T) {
	m := Mapper[float64, string]{math.NaN(): "missing", 1: "one"}
	alias := m
	m.Clear()
	if len(alias) != 0 {
		t.Fatalf("Clear left %d entries", len(alias))
	}
}
