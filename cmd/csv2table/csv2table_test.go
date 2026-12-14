package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCSVErrors(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "csv2table")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build csv2table: %v\n%s", err, output)
	}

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
