export GO111MODULE=on

BINARY_NAME=g

# user-writable by default — no sudo needed (override: make install PREFIX=/usr/local/bin)
PREFIX ?= $(HOME)/.local/bin

# native build (version stamped from git tags, e.g. v0.2.0 or v0.2.0-dirty)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

build:
	gofmt -w .
	go build -ldflags="-s -w -X github.com/ultrasev/g/cmd.version=$(VERSION)" .

# cross-compile for Linux with the current host architecture
build-linux:
	@echo "Building for Linux $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/arm64/arm64/')..."
	GOOS=linux GOARCH=$(shell uname -m | sed -e 's/x86_64/amd64/') CGO_ENABLED=0 go build -ldflags="-s -w" -o g-linux-$(shell uname -m | sed -e 's/x86_64/amd64/') .

# build every release target locally
build-all:
	@for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do \
		GOOS=$${t%/*} GOARCH=$${t#*/} CGO_ENABLED=0 go build -ldflags="-s -w" -o g-$${t%/*}-$${t#*/} . && echo "$$t OK"; \
	done

# local dry-run of the release pipeline
release-snapshot:
	goreleaser release --snapshot --clean

install: build
	mkdir -p $(PREFIX)
	install -m 0755 $(BINARY_NAME) $(PREFIX)/
	@echo "Installed to $(PREFIX)/$(BINARY_NAME)"

clean:
	rm -f $(BINARY_NAME) g-linux-* g-linux g-darwin-* dist/

.PHONY: build build-linux build-all release-snapshot install clean
