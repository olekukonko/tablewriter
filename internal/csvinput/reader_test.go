package csvinput

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestNewReaderDoesNotWaitForNextRecord(t *testing.T) {
	// On a pipe the next record may not be available yet. Feed one byte
	// at a time so a read past the newline is visible without a timeout.
	const next = "y\n"
	for _, prefix := range []string{"", utf8BOM} {
		input := strings.NewReader(prefix + "x\n" + next)
		reader := NewReader(iotest.OneByteReader(input))
		got, err := reader.Read()
		if err != nil || !slices.Equal(got, []string{"x"}) {
			t.Fatalf("prefix %q: got %#v, %v; want [x]", prefix, got, err)
		}
		if input.Len() != len(next) {
			t.Errorf("prefix %q: read into the next record", prefix)
		}
	}
}

func TestNewReaderRetainsFieldDataAndShortInput(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        []string
	}{
		{"short ordinary input", "A", []string{"A"}},
		{"partial signature", "\xef\xbb", []string{"\xef\xbb"}},
		{"different prefix", "\uff21\n", []string{"\uff21"}},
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
	data string
	err  error
}

func (r failingReader) Read(p []byte) (int, error) {
	return copy(p, r.data), r.err
}

func TestNewReaderPreservesShortReadError(t *testing.T) {
	want := errors.New("original source error")
	for _, data := range []string{"A", "\xef\xbb"} {
		r := NewReader(failingReader{data: data, err: want})
		if _, err := r.Read(); !errors.Is(err, want) {
			t.Fatalf("input %q: got error %v, want %v", data, err, want)
		}
	}
}
