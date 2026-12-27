package tablewriter

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"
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

type scriptedReader struct {
	chunks []struct {
		data string
		err  error
	}
	idx int
}

func (r *scriptedReader) Read(p []byte) (int, error) {
	if r.idx >= len(r.chunks) {
		return 0, io.EOF
	}
	c := r.chunks[r.idx]
	r.idx++
	n := copy(p, c.data)
	return n, c.err
}

func TestReaderCellProbeErrors(t *testing.T) {
	table := NewTable(io.Discard)
	boom := errors.New("boom")

	t.Run("error on probe after 512 bytes keeps preview with ellipsis", func(t *testing.T) {
		r := &scriptedReader{
			chunks: []struct {
				data string
				err  error
			}{
				{data: strings.Repeat("a", 512)},
				{data: "", err: boom},
			},
		}
		want := strings.Repeat("a", 512) + tw.CharEllipsis
		if got := table.convertToString(r); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("error returned with 513th byte keeps trimmed preview with ellipsis", func(t *testing.T) {
		r := &scriptedReader{
			chunks: []struct {
				data string
				err  error
			}{
				{data: strings.Repeat("b", 511) + "\xc3\xa9\x21", err: boom},
			},
		}
		want := strings.Repeat("b", 511) + tw.CharEllipsis
		if got := table.convertToString(r); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("error before 512 bytes returns reader error", func(t *testing.T) {
		r := &scriptedReader{
			chunks: []struct {
				data string
				err  error
			}{
				{data: "partial", err: boom},
			},
		}
		want := "[reader error: boom]"
		if got := table.convertToString(r); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("incomplete UTF-8 rune spanning byte 512 is trimmed", func(t *testing.T) {
		r := &scriptedReader{
			chunks: []struct {
				data string
				err  error
			}{
				{data: strings.Repeat("c", 511) + "\xc3\xa9"},
			},
		}
		want := strings.Repeat("c", 511) + tw.CharEllipsis
		if got := table.convertToString(r); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

// gatedStreamReader supplies 512 bytes without EOF. Its next read waits until
// the test releases it with either another byte or an error.
type gatedStreamReader struct {
	data         string
	reads        int
	probeStarted chan struct{}
	release      chan struct{}
	next         string
	nextErr      error
}

func (r *gatedStreamReader) Read(p []byte) (int, error) {
	r.reads++
	switch r.reads {
	case 1:
		return copy(p, r.data), nil
	case 2:
		close(r.probeStarted)
		<-r.release
		return copy(p, r.next), r.nextErr
	default:
		return 0, io.EOF
	}
}

// Distinguishing an exact fit from truncated input requires waiting when a
// stream has supplied 512 bytes without reporting EOF.
func TestReaderCellStreamingBoundary(t *testing.T) {
	const timeout = 5 * time.Second
	data := strings.Repeat("a", 512)
	boom := errors.New("stream failed")

	tests := []struct {
		name    string
		next    string
		nextErr error
		want    string
	}{
		{name: "later EOF", nextErr: io.EOF, want: data},
		{name: "later byte", next: "b", want: data + tw.CharEllipsis},
		{name: "later error", nextErr: boom, want: data + tw.CharEllipsis},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table := NewTable(io.Discard)
			r := &gatedStreamReader{
				data:         data,
				probeStarted: make(chan struct{}),
				release:      make(chan struct{}),
				next:         tt.next,
				nextErr:      tt.nextErr,
			}
			done := make(chan string, 1)
			go func() { done <- table.convertToString(r) }()

			released := false
			release := func() {
				if !released {
					released = true
					close(r.release)
				}
			}
			t.Cleanup(release)

			select {
			case <-r.probeStarted:
			case got := <-done:
				t.Fatalf("conversion returned %q before checking for more input", got)
			case <-time.After(timeout):
				t.Fatal("timed out waiting for the probe read")
			}

			select {
			case got := <-done:
				t.Fatalf("conversion returned %q while the stream was blocked", got)
			case <-time.After(20 * time.Millisecond):
			}

			release()
			select {
			case got := <-done:
				if got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			case <-time.After(timeout):
				t.Fatal("timed out waiting for conversion after releasing the stream")
			}
			if r.reads != 2 {
				t.Errorf("Read called %d times, want 2", r.reads)
			}
		})
	}

	t.Run("512 bytes and EOF in one read", func(t *testing.T) {
		table := NewTable(io.Discard)
		r := &scriptedReader{
			chunks: []struct {
				data string
				err  error
			}{
				{data: data, err: io.EOF},
			},
		}
		if got := table.convertToString(r); got != data {
			t.Errorf("got %q, want %q", got, data)
		}
		if r.idx != 1 {
			t.Errorf("Read called %d times, want 1", r.idx)
		}
	})
}
