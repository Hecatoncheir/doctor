MODULES := $(patsubst modules/%,builtin/%.wasm,$(wildcard modules/*))
SDK_SOURCES := sdk/go.mod $(wildcard sdk/*.go sdk/protocol/*.go)

.PHONY: build minimal modules test test-sdk vet clean
build: modules
	go build -trimpath -o doctor .
minimal:
	go build -trimpath -tags minimal -o doctor-minimal .
modules: $(MODULES)
builtin/%.wasm: modules/%/*.go $(SDK_SOURCES) go.mod
	@mkdir -p builtin
	GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags="-s -w" -o $@ ./modules/$*
test: modules test-sdk
	go test ./...
test-sdk:
	cd sdk && GOWORK=off go test ./...
vet: modules
	go vet ./...
	cd sdk && GOWORK=off go vet ./...
clean:
	rm -f doctor doctor-minimal builtin/*.wasm
