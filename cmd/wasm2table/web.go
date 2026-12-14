//go:build !(js && wasm)

package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
)

//go:embed web
var webFiles embed.FS

func main() {
	port := flag.Int("port", 6060, "port to serve the web interface on")
	flag.Parse()

	content, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	wasmGzip, err := compressedWasm()
	if err != nil {
		log.Fatal(err)
	}
	files := http.FileServer(http.FS(content))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/csv2table.wasm" && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Type", "application/wasm")
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Vary", "Accept-Encoding")
			w.Header().Set("Content-Length", strconv.Itoa(len(wasmGzip)))
			if r.Method != http.MethodHead {
				w.Write(wasmGzip)
			}
			return
		}
		files.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Serving TableWriter web UI at http://localhost:%d", *port)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

func compressedWasm() ([]byte, error) {
	data, err := webFiles.ReadFile("web/csv2table.wasm")
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
