export GO111MODULE=on

# Set the desired binary name
BINARY_NAME=g
MAIN_FILE=g.go

# Determine the current platform
ifeq ($(shell uname -m),x86_64)
    PLATFORM=amd64
else
    PLATFORM=arm64
endif

# Check target directory /usr/local/bin
TARGET_DIR=/usr/local/bin
ifneq ("$(wildcard $(TARGET_DIR))","")
	TARGET_DIR_EXISTS=true
else
	TARGET_DIR_EXISTS=false
endif


build:
	gofmt -w g.go
	go build -ldflags="-w -s" g.go

# Build for Linux with current host architecture
build-linux: 
	@echo "🐧 Building for Linux $(PLATFORM)..."
	GOOS=linux GOARCH=$(PLATFORM) go build -ldflags="-w -s" -o g-linux-$(PLATFORM) g.go
	@echo "✅ Linux binary created: g-linux-$(PLATFORM)"

# Build for Linux AMD64 (Intel/AMD x86_64)
build-linux-amd64: 
	@echo "🐧 Building for Linux AMD64..."
	GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o g-linux-amd64 g.go
	@echo "✅ Linux AMD64 binary created: g-linux-amd64"

# Build for Linux ARM64
build-linux-arm64: 
	@echo "🐧 Building for Linux ARM64..."
	GOOS=linux GOARCH=arm64 go build -ldflags="-w -s" -o g-linux-arm64 g.go
	@echo "✅ Linux ARM64 binary created: g-linux-arm64"

# Build for all Linux architectures
build-linux-all: build-linux-amd64 build-linux-arm64
	@echo "✅ All Linux binaries created!"

install: build
	@mv $(BINARY_NAME) $(TARGET_DIR)
	@echo "Installed to $(TARGET_DIR)"

clean:
	rm -f $(BINARY_NAME)
	rm -f g-linux-*

.PHONY: build build-linux build-linux-amd64 build-linux-arm64 build-linux-all clean install
