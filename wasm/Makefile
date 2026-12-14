GO ?= go
PORT ?= 6060
ROOT := ..
WASM_OUT := web/csv2table.wasm

.DEFAULT_GOAL := web

.PHONY: web build run test serve

web:
	cd $(ROOT) && GOOS=js GOARCH=wasm $(GO) build -o wasm/$(WASM_OUT) ./wasm
	@wasm_exec=$$(cd $(ROOT) && $(GO) env GOROOT)/lib/wasm/wasm_exec.js; \
	if [ ! -f "$$wasm_exec" ]; then wasm_exec=$$(cd $(ROOT) && $(GO) env GOROOT)/misc/wasm/wasm_exec.js; fi; \
	cp "$$wasm_exec" web/wasm_exec.js

build:
	cd $(ROOT) && $(GO) build ./...

run:
	cd $(ROOT) && $(GO) run ./wasm -port $(PORT)

test:
	cd $(ROOT) && $(GO) test ./...

serve: web
	cd $(ROOT) && $(GO) run ./wasm -port $(PORT)
