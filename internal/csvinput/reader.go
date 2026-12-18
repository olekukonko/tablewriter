// Package csvinput handles CSV input shared by the library and command line.
package csvinput

import (
	"bufio"
	"encoding/csv"
	"io"
)

const utf8BOM = "\ufeff"

// NewReader returns a CSV reader that skips an optional UTF-8 signature at the
// start of the input. Construction does not read from the input.
func NewReader(input io.Reader) *csv.Reader {
	return csv.NewReader(&bomReader{input: bufio.NewReaderSize(input, len(utf8BOM))})
}

type bomReader struct {
	input   *bufio.Reader
	started bool
	err     error
}

func (r *bomReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if !r.started {
		r.started = true
		prefix, err := r.input.Peek(len(utf8BOM))
		if string(prefix) == utf8BOM {
			_, _ = r.input.Discard(len(utf8BOM))
		}
		// Peek consumes a short read's error. Replay it after the buffered
		// bytes so the CSV reader observes the original read result.
		r.err = err
	}
	if r.err != nil && r.input.Buffered() == 0 {
		err := r.err
		r.err = nil
		return 0, err
	}
	return r.input.Read(p)
}
