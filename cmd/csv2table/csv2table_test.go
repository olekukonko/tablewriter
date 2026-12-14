package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSVErrors(t *testing.T) {
	if os.Getenv("CSV2TABLE_TEST_MAIN") == "1" {
		os.Args = append([]string{"csv2table"}, os.Args[3:]...)
		main()
		return
	}
	for _, tc := range []struct{ name, arg, message string }{
		{"missing input", filepath.Join(t.TempDir(), "missing.csv"), "missing.csv"},
		{"ragged rows", "-infer=false", "wrong number of fields"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCSVErrors$", "--", tc.arg)
			cmd.Env = append(os.Environ(), "CSV2TABLE_TEST_MAIN=1")
			cmd.Stdin = strings.NewReader("a,b\n1\n")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			err := cmd.Run()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || !strings.Contains(stderr.String(), tc.message) {
				t.Fatalf("want exit 1 with %q on stderr, got %v, stderr=%q", tc.message, err, stderr.String())
			}
		})
	}
}
