package command

import (
	"reflect"
	"testing"
)

func assertTableData(t *testing.T, label string, got, want TableData) {
	t.Helper()
	if got.HasHeader != want.HasHeader {
		t.Fatalf("%s: HasHeader=%v, want %v", label, got.HasHeader, want.HasHeader)
	}
	if !reflect.DeepEqual(got.Header, want.Header) {
		t.Fatalf("%s: Header=%#v, want %#v", label, got.Header, want.Header)
	}
	if len(got.Rows) != len(want.Rows) {
		t.Fatalf("%s: got %d rows, want %d; rows=%#v", label, len(got.Rows), len(want.Rows), got.Rows)
	}
	for i := range want.Rows {
		if !reflect.DeepEqual(got.Rows[i], want.Rows[i]) {
			t.Fatalf("%s: row %d=%#v, want %#v", label, i, got.Rows[i], want.Rows[i])
		}
	}
}
