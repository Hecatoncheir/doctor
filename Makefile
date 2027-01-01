VERSION ?= dev
LDFLAGS = -X main.version=$(VERSION)
MODULES := $(patsubst modules/%,builtin/%.wasm,$(wildcard modules/*))
SDK_SOURCES := sdk/go.mod $(wildcard sdk/*.go sdk/protocol/*.go)

.PHONY: build minimal modules test test-sdk vet clean
build: builtin/official.wasm
	go build -trimpath -ldflags="$(LDFLAGS)" -o doctor .
minimal:
	go build -trimpath -ldflags="$(LDFLAGS) -X main.officialDigest=$(OFFICIAL_SHA256)" -tags minimal -o doctor-minimal .
modules: $(MODULES) builtin/official.wasm
builtin/official.wasm: $(wildcard modules/*/*.go internal/securitycheck/*.go internal/devicecheck/*.go internal/netcheck/*.go internal/archcheck/*.go internal/systemcheck/*.go internal/gpucheck/*.go internal/facts/*.go internal/mountcheck/*.go internal/cmd/bundle/*.go) $(SDK_SOURCES) go.mod
	@mkdir -p builtin
	GOOS=$(shell go env GOHOSTOS) GOARCH=$(shell go env GOHOSTARCH) go run ./internal/cmd/bundle
$(filter builtin/security-%,$(MODULES)): $(wildcard internal/securitycheck/*.go internal/facts/*.go)
$(filter builtin/hardware-% builtin/power-% builtin/audio-%,$(MODULES)): $(wildcard internal/devicecheck/*.go internal/systemcheck/*.go internal/facts/*.go)
$(filter builtin/network-%,$(MODULES)): $(wildcard internal/netcheck/*.go internal/facts/*.go)
$(filter builtin/arch-%,$(MODULES)): $(wildcard internal/archcheck/*.go internal/facts/*.go)
$(filter builtin/system-%,$(MODULES)): $(wildcard internal/systemcheck/*.go internal/facts/*.go)
$(filter builtin/gpu-%,$(MODULES)): $(wildcard internal/gpucheck/*.go)
builtin/storage-mounts.wasm builtin/storage-inodes.wasm: $(wildcard internal/mountcheck/*.go)
builtin/storage-nvme.wasm builtin/graphics-vulkan.wasm builtin/hardware-sensors.wasm builtin/memory-swap.wasm builtin/storage-large.wasm: $(wildcard internal/facts/*.go)
builtin/%.wasm: modules/%/*.go $(SDK_SOURCES) go.mod
	@mkdir -p builtin
	GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags="-s -w" -o $@ ./modules/$*
test: modules test-sdk
	go test ./...
	go test -tags minimal . -run '^TestMinimalDownload$$'
test-sdk:
	cd sdk && GOWORK=off go test ./...
vet: modules
	go vet ./...
	cd sdk && GOWORK=off go vet ./...
clean:
	rm -f doctor doctor-minimal builtin/*.wasm

.PHONY: assets
SUFFIX = $(if $(filter windows,$(shell go env GOOS)),.exe,)
assets: build minimal
	@mkdir -p dist
	cp doctor dist/doctor-$(shell go env GOOS)-$(shell go env GOARCH)$(SUFFIX)
	cp doctor-minimal dist/doctor-minimal-$(shell go env GOOS)-$(shell go env GOARCH)$(SUFFIX)

.PHONY: test-c
WASM_LD ?= wasm-ld
test-c: minimal
	@mkdir -p dist/compat
	clang --target=wasm32-wasip1 -O2 -nostdlib -c examples/c/check.c -o dist/compat/check.o
	$(WASM_LD) --no-entry --export=_start dist/compat/check.o -o dist/compat/check.wasm
	DOCTOR_CHECKS="$(CURDIR)/dist/compat" ./doctor-minimal check example.c --json

.PHONY: desktop-linux desktop-test
DESKTOP_ARCH = $(if $(filter amd64,$(shell go env GOARCH)),x64,$(shell go env GOARCH))
DESKTOP_BUNDLE = desktop/build/linux/$(DESKTOP_ARCH)/release/bundle

desktop-linux: builtin/official.wasm
	cd desktop && flutter build linux --release
	go build -trimpath -ldflags="$(LDFLAGS)" -o $(DESKTOP_BUNDLE)/doctor .

desktop-test: builtin/official.wasm
	@set -eu; tmp=$$(mktemp -d); trap 'rm -r "$$tmp"' EXIT; \
	mkdir -p "$$tmp/config" "$$tmp/checks" "$$tmp/runtime"; chmod 700 "$$tmp/runtime"; \
	go build -o "$$tmp/doctor" .; \
	cd desktop; flutter analyze; \
	XDG_RUNTIME_DIR="$$tmp/runtime" XDG_CONFIG_HOME="$$tmp/config" DOCTOR_CHECKS="$$tmp/checks" \
	DOCTOR_BIN="$$tmp/doctor" DOCTOR_BRIDGE_TEST=1 flutter test --no-pub
