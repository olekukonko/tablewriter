//go:build !(js && wasm)

package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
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

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Serving TableWriter web UI at http://localhost:%d", *port)
	if err := http.ListenAndServe(addr, http.FileServer(http.FS(content))); err != nil {
		log.Fatal(err)
	}
}
