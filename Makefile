# Build the oblikovati-openvsp add-in as a c-shared library (.so/.dll/.dylib)
# and browser WebAssembly (js-wasm) module, and run all verification gates.
export GOTOOLCHAIN := go1.27.0
export CGO_ENABLED := 1

OS := $(shell go env GOOS)
EXT := so
ifeq ($(OS),windows)
	EXT := dll
endif
ifeq ($(OS),darwin)
	EXT := dylib
endif

LIB := oblikovati-openvsp.$(EXT)
WASM := oblikovati-openvsp.wasm
OUT ?= build
ADDINS_DIR ?= ../oblikovati-rust/target/debug/addins
HDR := include/oblikovati_addin.h

.PHONY: sync-header build build-wasm install test test-race lint spdx clean ci-local

sync-header: $(HDR) ## Vendor the C ABI header from oblikovati.org/api
$(HDR):
	@mkdir -p include
	@api_dir=$$(go list -m -f '{{.Dir}}' oblikovati.org/api) && \
		cp "$$api_dir/include/oblikovati_addin.h" "$(HDR)" && \
		echo "synced $(HDR) <- $$api_dir/include"

build: sync-header ## Build the native c-shared add-in into $(OUT)/
	mkdir -p $(OUT)
	go build -buildmode=c-shared -o $(OUT)/$(LIB) .

build-wasm: ## Build the browser WebAssembly (js-wasm) add-in into $(OUT)/
	mkdir -p $(OUT)
	GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o $(OUT)/$(WASM) .

install: build ## Build and install the add-in into $(ADDINS_DIR)
	mkdir -p $(ADDINS_DIR)
	cp $(OUT)/$(LIB) $(ADDINS_DIR)/
	cp manifest.json $(ADDINS_DIR)/
	cp icon.svg $(ADDINS_DIR)/
	@echo "installed $(LIB) -> $(ADDINS_DIR)"

test: ## Run all pure-Go unit and license-boundary tests (CGO_ENABLED=0)
	CGO_ENABLED=0 go test -count=1 ./...

test-race: ## Run all pure-Go tests with the race detector
	CGO_ENABLED=1 go test -race -count=1 ./openvsp/... ./gplpurity/...

lint: sync-header ## Run golangci-lint across the module
	golangci-lint run ./...

spdx: ## Verify Apache-2.0 SPDX headers on every Go file
	python3 scripts/add-spdx-headers.py --check

clean: ## Remove build artifacts and vendored C ABI header
	rm -rf $(OUT) include

ci-local: spdx lint test build build-wasm ## Run the full local verification gate
