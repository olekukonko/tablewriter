GO ?= go
PORT ?= 6060
ROOT := ../..
WASM_OUT := web/csv2table.wasm

.DEFAULT_GOAL := web

.PHONY: web build run test serve

web:
	cd $(ROOT) && GOOS=js GOARCH=wasm $(GO) build -o cmd/wasm2table/$(WASM_OUT) ./cmd/wasm2table
	@wasm_exec=$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js; \
	if [ ! -f "$$wasm_exec" ]; then wasm_exec=$$($(GO) env GOROOT)/misc/wasm/wasm_exec.js; fi; \
	cp "$$wasm_exec" web/wasm_exec.js

build:
	cd $(ROOT) && $(GO) build ./...

run:
	cd $(ROOT) && $(GO) run ./cmd/wasm2table -port $(PORT)

test:
	cd $(ROOT) && $(GO) test ./...

serve: web
	cd $(ROOT) && $(GO) run ./cmd/wasm2table -port $(PORT)
