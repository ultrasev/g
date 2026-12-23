export GO111MODULE=on

BINARY_NAME=g

TARGET_DIR=/usr/local/bin

# native build
build:
	gofmt -w .
	go build -ldflags="-s -w" .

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
	install -m 0755 $(BINARY_NAME) $(TARGET_DIR)
	@echo "Installed to $(TARGET_DIR)"

clean:
	rm -f $(BINARY_NAME) g-linux-* g-linux g-darwin-* dist/

.PHONY: build build-linux build-all release-snapshot install clean
