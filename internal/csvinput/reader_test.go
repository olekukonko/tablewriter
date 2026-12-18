package csvinput

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestNewReaderRetainsFieldDataAndShortInput(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        []string
	}{
		{"short ordinary input", "A", []string{"A"}},
		{"BOM only", utf8BOM, nil},
		{"empty", "", nil},
		{"signature is not stripped within a field", "A," + utf8BOM + "B\n", []string{"A", utf8BOM + "B"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewReader(strings.NewReader(tc.input)).Read()
			if tc.want == nil && err == io.EOF {
				return
			}
			if err != nil || tc.want == nil || !slices.Equal(got, tc.want) {
				t.Fatalf("read %q: got %#v, %v; want %#v", tc.input, got, err, tc.want)
			}
		})
	}
}

type failingReader struct {
	err error
}

func (r failingReader) Read(p []byte) (int, error) {
	return copy(p, "A"), r.err
}

func TestNewReaderPreservesShortReadError(t *testing.T) {
	want := errors.New("original source error")
	r := NewReader(failingReader{err: want})
	if _, err := r.Read(); !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
}
