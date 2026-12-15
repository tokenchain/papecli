# papercli — CLI build
# Use GOWORK=off if this repo is outside your go.work.
# Version and commit are injected at build time from git.

BINARY  := bin/papercli
MAIN    := ./cmd/papercli
PKG     := github.com/morpheum-labs/purewalletcli/internal/cli
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "")
LDFLAGS := -ldflags "-X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT)"
GOBIN   := $(shell go env GOPATH)/bin
CGO_ENABLED ?= 0

# Cross-build matrix (override from command line if needed).
# Examples:
#   make build-all TARGETS="darwin/arm64 linux/amd64"
#   make build-all VERSION=v1.2.3
TARGETS ?= darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/amd64

.PHONY: build clean clean-all install build-all
.PHONY: upload-build-all upload-build-all-gz

build:
	@mkdir -p bin
	GOWORK=off go build $(LDFLAGS) -o $(BINARY) $(MAIN)

install: build
	@mkdir -p $(GOBIN)
	cp $(BINARY) $(GOBIN)/papercli

# Build gzipped binaries for all TARGETS into ./bin
# Output naming:
#   bin/papercli_<version>_<os>_<arch>[.exe]
#   bin/papercli_<version>_<os>_<arch>[.exe].gz
build-all:
	@mkdir -p bin
	@set -e; \
	for t in $(TARGETS); do \
		os="$${t%/*}"; \
		arch="$${t#*/}"; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="bin/papercli_$(VERSION)_$${os}_$${arch}$${ext}"; \
		echo "building $$os/$$arch -> $$out"; \
		GOWORK=off CGO_ENABLED=$(CGO_ENABLED) GOOS="$$os" GOARCH="$$arch" go build $(LDFLAGS) -o "$$out" $(MAIN); \
		echo "gzipping $$out -> $$out.gz"; \
		gzip -c "$$out" > "$$out.gz" && rm -f "$$out"; \
	done

# Upload build artifacts from build-all to Filebase IPFS and append results to uploaded.json.
# Requires FILEBASE_IPFS_API_KEY in env (e.g. FILEBASE_IPFS_API_KEY=... make upload-build-all).
#
# Uploads ONLY the gzipped artifacts for each target.

upload-build-all: build-all
	@set -e; \
	if [ -z "$$FILEBASE_IPFS_API_KEY" ]; then \
		echo "error: FILEBASE_IPFS_API_KEY is required" >&2; \
		echo "hint: FILEBASE_IPFS_API_KEY=... make upload-build-all" >&2; \
		exit 2; \
	fi; \
	files=""; \
	for t in $(TARGETS); do \
		os="$${t%/*}"; \
		arch="$${t#*/}"; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="bin/papercli_$(VERSION)_$${os}_$${arch}$${ext}"; \
		files="$$files $$out.gz"; \
	done; \
	bash scripts/filebase-ipfs-upload.sh $$files

# Convenience: upload only the gzipped artifacts.
upload-build-all-gz: build-all
	@$(MAKE) upload-build-all

clean:
	rm -f $(BINARY)

clean-all:
	rm -f bin/papercli_*
	rm -f bin/papercli_*gz
