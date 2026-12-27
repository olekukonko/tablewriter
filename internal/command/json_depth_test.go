package command

import (
	"strings"
	"testing"
)

// Each level of nesting is a call on the stack. Input nested millions of
// levels deep used to exhaust it, which ends the process and cannot be
// recovered from.
func TestParseJSONTableRejectsExcessiveNesting(t *testing.T) {
	for _, tc := range []struct{ name, open, close string }{
		{"arrays", "[", "]"},
		{"objects", `{"a":`, "}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const depth = 5_000_000
			input := strings.Repeat(tc.open, depth) + "1" + strings.Repeat(tc.close, depth)
			_, _, _, err := ParseJSONTable(input, true)
			if err == nil {
				t.Fatal("expected an error for deeply nested input")
			}
			if !strings.Contains(err.Error(), "nested more than 10000 levels") {
				t.Errorf("error = %q, want it to name the nesting limit", err)
			}
		})
	}
}

func TestParseJSONTableAcceptsNestingUpToTheLimit(t *testing.T) {
	// The outer array and its row are two levels; the cell holds the rest.
	nested := strings.Repeat("[", maxJSONDepth-2) + strings.Repeat("]", maxJSONDepth-2)
	_, rows, _, err := ParseJSONTable("[["+nested+"]]", false)
	if err != nil {
		t.Fatalf("nesting of %d levels was rejected: %v", maxJSONDepth, err)
	}
	if len(rows) != 1 || len(rows[0]) != 1 || rows[0][0] != nested {
		t.Errorf("cell was not kept as written")
	}
	if _, _, _, err := ParseJSONTable("[[["+nested+"]]]", false); err == nil {
		t.Errorf("nesting of %d levels was accepted", maxJSONDepth+1)
	}
}
