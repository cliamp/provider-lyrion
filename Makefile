.PHONY: build test check install

build:
	cliamp plugins build .

test:
	go test ./...

check: test build
	cliamp plugins check lyrion.wasm
	cliamp plugins test lyrion.wasm

install: check
	cliamp plugins install ./lyrion.wasm
