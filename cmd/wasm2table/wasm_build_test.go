//go:build !(js && wasm)

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWASMCommandBuilds(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "csv2table.wasm")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("GOOS=js GOARCH=wasm go build: %v\n%s", err, output)
	}
	info, err := os.Stat(binary)
	if err != nil {
		t.Fatalf("stat wasm output: %v", err)
	}
	if info.Size() == 0 {
		t.Fatalf("wasm output is empty")
	}
}
