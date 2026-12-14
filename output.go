package tablewriter

import "io"

// renderOutput retains write failures from renderers whose section methods
// cannot return errors. Once a write fails, later writes return the same error.
type renderOutput struct {
	writer io.Writer
	err    error
}

func (w *renderOutput) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.writer.Write(p)
	if err == nil && n < len(p) {
		err = io.ErrShortWrite
	}
	w.err = err
	return n, err
}
