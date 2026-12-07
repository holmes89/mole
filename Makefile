.PHONY: build test vet wasm clean

build:
	go build -o bin/mole .

test:
	go test -timeout 120s ./...

vet:
	go vet ./...

# Browser build for embedding hosts (Whelk): bin/mole.wasm and its loader.
wasm:
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o bin/mole.wasm ./cmd/wasm/
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" bin/
	@ls -lh bin/mole.wasm

clean:
	rm -rf bin/
