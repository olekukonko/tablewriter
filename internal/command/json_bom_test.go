package command

import (
	"reflect"
	"testing"
)

// JSON saved with a UTF-8 signature used to be detected as CSV, and failed
// with "invalid character 'ï'" when the format was given as json.
func TestJSONInputWithBOM(t *testing.T) {
	const input = "\ufeff[{\"id\": 1, \"name\": \"alice\"}]"

	if got := ResolveInputFormat("auto", input); got != "json" {
		t.Errorf("ResolveInputFormat(auto) = %q, want json", got)
	}
	if got := ResolveInputFormat("auto", "\ufeff \n{\"a\": 1}"); got != "json" {
		t.Errorf("ResolveInputFormat(auto) with space after the signature = %q, want json", got)
	}
	if got := ResolveInputFormat("auto", "\ufeffa,b\n1,2\n"); got != "csv" {
		t.Errorf("ResolveInputFormat(auto) for CSV = %q, want csv", got)
	}

	for _, format := range []string{"auto", "json"} {
		result, err := ParseInput(input, InputConfig{Format: format, HasHeader: true})
		if err != nil {
			t.Fatalf("ParseInput(%s): %v", format, err)
		}
		if result.Format != "json" {
			t.Errorf("ParseInput(%s) format = %q, want json", format, result.Format)
		}
		if want := []string{"id", "name"}; !reflect.DeepEqual(result.Data.Header, want) {
			t.Errorf("ParseInput(%s) header = %q, want %q", format, result.Data.Header, want)
		}
		if want := [][]string{{"1", "alice"}}; !reflect.DeepEqual(result.Data.Rows, want) {
			t.Errorf("ParseInput(%s) rows = %q, want %q", format, result.Data.Rows, want)
		}
	}

	// Only a leading signature is dropped.
	if _, _, _, err := ParseJSONTable("[1]\ufeff", false); err == nil {
		t.Error("a trailing U+FEFF was accepted")
	}
}
