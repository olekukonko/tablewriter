package command

import (
	"reflect"
	"testing"
)

func TestParseJSONTableRepeatedKey(t *testing.T) {
	for _, input := range []string{
		`{"id":1,"name":"Jane","id":2}`,
		`[{"id":1,"name":"Jane","id":2}]`,
		`{"rows":[],"rows":[{"id":2,"name":"Jane"}]}`,
	} {
		headers, rows, _, err := ParseJSONTable(input, false)
		if err != nil || !reflect.DeepEqual(headers, []string{"id", "name"}) || !reflect.DeepEqual(rows, [][]string{{"2", "Jane"}}) {
			t.Errorf("%s gave %v, %v, %v", input, headers, rows, err)
		}
	}
}
