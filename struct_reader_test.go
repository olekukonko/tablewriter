package tablewriter

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/olekukonko/tablewriter/tw"
)

func TestAutoHeaderPreservesReader(t *testing.T) {
	type Details struct{ Message *strings.Reader }
	type Row struct{ Details }
	table := NewTable(nil)
	table.Configure(func(cfg *Config) { cfg.Behavior.Structs.AutoHeader = tw.On })
	if err := table.Bulk([]Row{{Details{strings.NewReader("first")}}, {Details{strings.NewReader("second")}}}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"first", "second"} {
		if got := table.rows[i][0]; got != want {
			t.Errorf("row %d = %q, want %q", i, got, want)
		}
	}
}

func TestReaderCellTruncationKeepsValidUTF8(t *testing.T) {
	table := NewTable(io.Discard)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"cut inside a two-byte character", "a" + strings.Repeat("é", 300), "a" + strings.Repeat("é", 255) + tw.CharEllipsis},
		{"cut inside a three-byte character", "a" + strings.Repeat("日", 300), "a" + strings.Repeat("日", 170) + tw.CharEllipsis},
		{"cut inside a four-byte character", "a" + strings.Repeat("😀", 200), "a" + strings.Repeat("😀", 127) + tw.CharEllipsis},
		{"cut between characters", strings.Repeat("é", 300), strings.Repeat("é", 256) + tw.CharEllipsis},
		{"ascii", strings.Repeat("x", 600), strings.Repeat("x", 512) + tw.CharEllipsis},
		{"exact limit ascii", strings.Repeat("x", 512), strings.Repeat("x", 512)},
		{"exact limit multibyte", strings.Repeat("\u00e9", 256), strings.Repeat("\u00e9", 256)},
		{"one byte over limit", strings.Repeat("x", 513), strings.Repeat("x", 512) + tw.CharEllipsis},
		{"short", "héllo", "héllo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := table.convertToString(strings.NewReader(tt.input))
			if !utf8.ValidString(got) {
				t.Errorf("cell is not valid UTF-8: %q", got)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			// A truncated cell ends in exactly one ellipsis.
			if n := strings.Count(got, tw.CharEllipsis); n > 1 {
				t.Errorf("cell has %d ellipses, want at most one: %q", n, got)
			}
		})
	}

	t.Run("bytes that are not UTF-8 are kept", func(t *testing.T) {
		input := strings.Repeat("\xff", 600)
		want := strings.Repeat("\xff", 512) + tw.CharEllipsis
		if got := table.convertToString(strings.NewReader(input)); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

// boundaryReader reports terminalErr with the last bytes, if any. A later
// Read is allowed for the short-input cases, but must not happen at the limit.
type boundaryReader struct {
	data        string
	terminalErr error
	reads       int
}

func (r *boundaryReader) Read(p []byte) (int, error) {
	r.reads++
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.terminalErr
	}
	return n, nil
}

func TestReaderCellStreamingBoundary(t *testing.T) {
	data := strings.Repeat("a", 512)
	boom := errors.New("stream failed")
	tests := []struct {
		name        string
		data        string
		terminalErr error
		want        string
		wantReads   int
		remaining   string
	}{
		{"511 bytes then EOF", data[:511], nil, data[:511], 2, ""},
		{"511 bytes with EOF", data[:511], io.EOF, data[:511], 1, ""},
		{"511 bytes with error", data[:511], boom, "[reader error: stream failed]", 1, ""},
		{"512 bytes without EOF", data, nil, data + tw.CharEllipsis, 1, ""},
		{"512 bytes with EOF", data, io.EOF, data + tw.CharEllipsis, 1, ""},
		{"512 bytes with error", data, boom, data + tw.CharEllipsis, 1, ""},
		{"513 bytes without EOF", data + "b", nil, data + tw.CharEllipsis, 1, "b"},
		{"UTF-8 crossing limit", data[:511] + "é", nil, data[:511] + tw.CharEllipsis, 1, "\xa9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &boundaryReader{data: tt.data, terminalErr: tt.terminalErr}
			table := NewTable(io.Discard)
			if err := table.Append([]any{r}); err != nil {
				t.Fatal(err)
			}
			if got := table.rows[0][0]; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if r.reads != tt.wantReads || r.data != tt.remaining {
				t.Errorf("Read called %d times, remaining %q; want %d, %q", r.reads, r.data, tt.wantReads, tt.remaining)
			}
		})
	}
}

func TestReaderCellKnownFiniteBoundary(t *testing.T) {
	type finiteReader interface {
		io.Reader
		Len() int
	}
	constructors := map[string]func(string) finiteReader{
		"strings.Reader": func(s string) finiteReader { return strings.NewReader(s) },
		"bytes.Reader":   func(s string) finiteReader { return bytes.NewReader([]byte(s)) },
		"bytes.Buffer":   func(s string) finiteReader { return bytes.NewBufferString(s) },
	}
	data := strings.Repeat("é", 256)
	for name, newReader := range constructors {
		t.Run(name, func(t *testing.T) {
			for _, suffix := range []string{"", "b"} {
				t.Run("suffix="+suffix, func(t *testing.T) {
					// Exercise the remaining length, not the original size.
					r := newReader("x" + data + suffix)
					if n, err := r.Read(make([]byte, 1)); n != 1 || err != nil {
						t.Fatalf("unexpected prefix read: %d, %v", n, err)
					}
					table := NewTable(io.Discard)
					want := data
					if suffix != "" {
						want += tw.CharEllipsis
					}
					if err := table.Append([]any{r}); err != nil {
						t.Fatal(err)
					}
					if got := table.rows[0][0]; got != want {
						t.Errorf("got %q, want %q", got, want)
					}
					if got := r.Len(); got != len(suffix) {
						t.Errorf("remaining %d, want %d", got, len(suffix))
					}
				})
			}
		})
	}
}

func TestReaderCellUnknownLengthWrapper(t *testing.T) {
	// Even a wrapper exposing Len is not a recognized concrete reader type.
	type wrapper struct{ *strings.Reader }
	data := strings.Repeat("x", 512)
	r := wrapper{strings.NewReader(data)}
	table := NewTable(io.Discard)
	if err := table.Append([]any{r}); err != nil {
		t.Fatal(err)
	}
	if got := table.rows[0][0]; got != data+tw.CharEllipsis {
		t.Errorf("got %q, want %q", got, data+tw.CharEllipsis)
	}
}
