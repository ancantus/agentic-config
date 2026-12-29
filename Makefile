GO ?= go

build:
	$(GO) build -o bin/agentic-config .

build-windows:
	mkdir -p bin
	GOOS=windows GOARCH=amd64 $(GO) build -o bin/agentic-config.exe .

install: build
	mkdir -p $(HOME)/bin
	cp bin/agentic-config $(HOME)/bin/agentic-config

.PHONY: build build-windows install
