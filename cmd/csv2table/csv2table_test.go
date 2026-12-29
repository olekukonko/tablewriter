package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func buildCSV2Table(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "csv2table")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build csv2table: %v\n%s", err, output)
	}
	return binary
}

func TestCSVErrors(t *testing.T) {
	binary := buildCSV2Table(t)
	missing := filepath.Join(t.TempDir(), "missing.csv")
	for _, tc := range []struct {
		name    string
		args    []string
		stdin   string
		wantErr []string
	}{
		{
			name:    "missing input",
			args:    []string{missing},
			wantErr: []string{"failed to open file", missing},
		},
		{
			name:    "ragged rows",
			args:    []string{"-infer=false"},
			stdin:   "a,b\n1\n",
			wantErr: []string{"wrong number of fields"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Stdin = strings.NewReader(tc.stdin)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 {
				t.Fatalf("want exit status 1, got %v; stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
			for _, want := range tc.wantErr {
				if !strings.Contains(stderr.String(), want) {
					t.Fatalf("stderr=%q, want %q", stderr.String(), want)
				}
			}
			if strings.Contains(stdout.String(), tc.wantErr[0]) {
				t.Fatalf("error message written to stdout: %q", stdout.String())
			}
		})
	}
}

type bottomBorderErrorWriter struct {
	seen bool
	err  error
}

func (w *bottomBorderErrorWriter) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("└")) {
		w.seen = true
		return 0, w.err
	}
	return len(p), nil
}

func TestStreamingFinalizationWriteError(t *testing.T) {
	originalStreaming, originalInfer := *streaming, *inferColumns
	*streaming, *inferColumns = true, false
	t.Cleanup(func() { *streaming, *inferColumns = originalStreaming, originalInfer })

	writeErr := errors.New("failed to write the bottom border")
	for _, tc := range []struct {
		name, input, want string
	}{
		{"finalization fails", "Name,Age\nAlice,30\n", "error closing streaming table"},
		{"input error takes precedence", "Name,Age\nAlice,30\nBob\n", "wrong number of fields"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := &bottomBorderErrorWriter{err: writeErr}
			err := process(strings.NewReader(tc.input), dst)
			if !dst.seen {
				t.Fatal("stream did not attempt its final bottom border")
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("process returned %v, want %q", err, tc.want)
			}
			wantWriteErr := tc.name == "finalization fails"
			if errors.Is(err, writeErr) != wantWriteErr {
				t.Fatalf("process returned %v; contains write error want %t", err, wantWriteErr)
			}
		})
	}
}

func TestCSVOutput(t *testing.T) {
	binary := buildCSV2Table(t)
	tests := []struct {
		name       string
		args       []string
		stdin      string
		want       []string
		wantStderr []string
	}{
		{
			name:  "ascii symbols",
			args:  []string{"-symbols", "ascii"},
			stdin: "Name,Age\nAlice,30\nBob,24\n",
			want: []string{
				"+-------+-----+",
				"| NAME  | AGE |",
				"| Alice | 30  |",
				"| Bob   | 24  |",
			},
		},
		{
			name:  "without header",
			args:  []string{"-symbols", "ascii", "-h=false"},
			stdin: "Alice,30\nBob,24\n",
			want: []string{
				"| Alice | 30 |",
				"| Bob   | 24 |",
			},
		},
		{
			name:  "tab delimiter",
			args:  []string{"-symbols", "ascii", "-d", "\\t"},
			stdin: "Name\tAge\nAlice\t30\n",
			want: []string{
				"| NAME  | AGE |",
				"| Alice | 30  |",
			},
		},
		{
			name:  "markdown renderer",
			args:  []string{"-renderer", "markdown"},
			stdin: "Name,Age\nAlice,30\nBob,24\n",
			want: []string{
				"| NAME  | AGE |",
				"|:------|:----|",
				"| Alice | 30  |",
				"| Bob   | 24  |",
			},
		},
		{
			name:  "ragged rows are inferred",
			args:  []string{"-symbols", "ascii"},
			stdin: "Name,Age,City\nAlice,30\nBob,24,Paris\n",
			want: []string{
				"| Alice | 30  |       |",
				"| Bob   | 24  | Paris |",
			},
		},
		{
			name:  "streaming without inference",
			args:  []string{"-symbols", "ascii", "-s", "-infer=false"},
			stdin: "Name,Age\nAlice,30\n",
			want: []string{
				"|  NAME  |  AGE   |",
				"| Alice  | 30     |",
			},
		},
		{
			name:  "streaming with inference",
			args:  []string{"-symbols", "ascii", "-s"},
			stdin: "Name,Age,City\nAlice,30\nBob,24,Paris\n",
			want: []string{
				"|  NAME  |  AGE   |  CITY  |",
				"| Alice  | 30     |        |",
				"| Bob    | 24     | Paris  |",
			},
		},
		{
			name:  "invalid symbol style falls back",
			args:  []string{"-symbols", "nope"},
			stdin: "Name,Age\nAlice,30\n",
			want: []string{
				"│ NAME  │ AGE │",
				"│ Alice │ 30  │",
			},
			wantStderr: []string{"Default symbol style 'nope', using default (Light)."},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Stdin = strings.NewReader(tc.stdin)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			if err := cmd.Run(); err != nil {
				t.Fatalf("csv2table failed: %v; stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
			for _, want := range tc.want {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("stdout=%q, want %q", stdout.String(), want)
				}
			}
			for _, want := range tc.wantStderr {
				if !strings.Contains(stderr.String(), want) {
					t.Fatalf("stderr=%q, want %q", stderr.String(), want)
				}
			}
		})
	}
}

// Log lines used to go to stdout, in front of the table, so redirecting the
// output of the svg or html renderer to a file gave a file that does not open.
func TestStdoutCarriesOnlyTheTable(t *testing.T) {
	binary := buildCSV2Table(t)

	run := func(t *testing.T, stdin string, args ...string) (string, string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Stdin = strings.NewReader(stdin)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("csv2table failed: %v; stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
		return stdout.String(), stderr.String()
	}

	t.Run("svg", func(t *testing.T) {
		stdout, _ := run(t, "name,age\nAlice,30\n", "-p", "-renderer", "svg")
		if !strings.HasPrefix(stdout, "<svg") {
			t.Errorf("stdout does not start with the SVG document: %q", stdout)
		}
		decoder := xml.NewDecoder(strings.NewReader(stdout))
		for {
			if _, err := decoder.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("stdout is not well-formed XML: %v\n%q", err, stdout)
			}
		}
	})

	for _, renderer := range []string{"blueprint", "markdown", "html"} {
		t.Run(renderer, func(t *testing.T) {
			variants := [][]string{
				{"-p", "-renderer", renderer},
				{"-p", "-renderer", renderer, "-infer=false"},
			}
			if renderer != "html" { // html does not support streaming
				variants = append(variants, []string{"-p", "-renderer", renderer, "-s"})
			}
			for _, args := range variants {
				stdout, _ := run(t, "name,age\nAlice,30\n", args...)
				if strings.Contains(stdout, "INFO") || strings.Contains(stdout, "[csv2table]") {
					t.Errorf("%v: log output on stdout: %q", args, stdout)
				}
				if !strings.Contains(strings.ToLower(stdout), "alice") {
					t.Errorf("%v: table missing from stdout: %q", args, stdout)
				}
			}
		})
	}

	t.Run("no data", func(t *testing.T) {
		stdout, stderr := run(t, "", "-p", "-renderer", "html")
		if strings.TrimSpace(stdout) != "" {
			t.Errorf("stdout = %q, want it empty", stdout)
		}
		if !strings.Contains(stderr, "No data to display") {
			t.Errorf("stderr = %q, want the notice", stderr)
		}
	})
}

// A mistyped -a or -wrap value falls back to the default. Say so on stderr,
// as an unknown -renderer or -symbols value does.
func TestUnknownAlignAndWrapAreReported(t *testing.T) {
	binary := buildCSV2Table(t)

	run := func(t *testing.T, args ...string) (string, string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Stdin = strings.NewReader("name,age\nAlice,30\n")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("csv2table failed: %v; stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
		return stdout.String(), stderr.String()
	}

	wantTable, stderr := run(t, "-p")
	if strings.Contains(stderr, "Unknown") {
		t.Errorf("warning without a bad flag: %q", stderr)
	}

	stdout, stderr := run(t, "-p", "-a", "middle")
	if !strings.Contains(stderr, "Unknown alignment 'middle'") {
		t.Errorf("no warning for -a middle: %q", stderr)
	}
	if stdout != wantTable {
		t.Errorf("table changed:\n%s\nwant:\n%s", stdout, wantTable)
	}

	_, stderr = run(t, "-p", "-wrap", "wrapp")
	if !strings.Contains(stderr, "Unknown wrap mode 'wrapp'") {
		t.Errorf("no warning for -wrap wrapp: %q", stderr)
	}

	_, stderr = run(t, "-p", "-a", "right", "-wrap", "break")
	if strings.Contains(stderr, "Unknown") {
		t.Errorf("warning for valid flags: %q", stderr)
	}
}
