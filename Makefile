# Makefile for es_study project with optimized build configurations

# Build variables
BINARY_NAME=es_study
MAIN_PACKAGE=.
VERSION?=1.0.0
BUILD_TIME=$(shell date +%Y-%m-%dT%H:%M:%S%z)
LDFLAGS=-ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}"

# Go build flags for optimization
GO_BUILD_FLAGS=-trimpath -mod=readonly

.PHONY: all build build-optimized build-dev clean test benchmark profile help

# Default target
all: build-optimized

# Development build with debug symbols
build-dev:
	@echo "Building development version..."
	go build -o ${BINARY_NAME} ${MAIN_PACKAGE}
	@ls -lh ${BINARY_NAME}

# Standard build
build:
	@echo "Building standard version..."
	go build ${GO_BUILD_FLAGS} -o ${BINARY_NAME} ${MAIN_PACKAGE}
	@ls -lh ${BINARY_NAME}

# Optimized build for production (smallest size)
build-optimized:
	@echo "Building optimized version for production..."
	CGO_ENABLED=0 go build ${GO_BUILD_FLAGS} ${LDFLAGS} -o ${BINARY_NAME} ${MAIN_PACKAGE}
	@echo "Build complete. Binary size:"
	@ls -lh ${BINARY_NAME}
	@echo "Compression test:"
	@gzip -c ${BINARY_NAME} | wc -c | awk '{printf "Compressed size: %.2f MB\n", $$1/1024/1024}'

# Build with UPX compression (requires upx to be installed)
build-upx: build-optimized
	@echo "Compressing binary with UPX..."
	@if command -v upx >/dev/null 2>&1; then \
		cp ${BINARY_NAME} ${BINARY_NAME}.backup; \
		upx --best --lzma ${BINARY_NAME}; \
		echo "UPX compressed binary size:"; \
		ls -lh ${BINARY_NAME}; \
	else \
		echo "UPX not found. Install with: apt-get install upx"; \
	fi

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	go clean
	rm -f ${BINARY_NAME} ${BINARY_NAME}.backup
	go mod tidy

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run benchmarks
benchmark:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Profile the application
profile: build-optimized
	@echo "Running with CPU profiling..."
	./${BINARY_NAME} -cpuprofile=cpu.prof
	go tool pprof cpu.prof

# Check dependencies and security
audit:
	@echo "Checking for security vulnerabilities..."
	go list -json -m all | nancy sleuth
	@echo "Checking for outdated dependencies..."
	go list -u -m all

# Analyze binary size
analyze-size: build-optimized
	@echo "Analyzing binary size..."
	@echo "=== Binary Analysis ==="
	file ${BINARY_NAME}
	size ${BINARY_NAME}
	@echo "=== Go Binary Analysis ==="
	go tool nm ${BINARY_NAME} | head -20
	@echo "=== Build Info ==="
	go version -m ${BINARY_NAME}

# Show help
help:
	@echo "Available targets:"
	@echo "  build-dev      - Development build with debug symbols"
	@echo "  build          - Standard build"
	@echo "  build-optimized- Production build with size optimization (default)"
	@echo "  build-upx      - Build with UPX compression"
	@echo "  clean          - Clean build artifacts"
	@echo "  test           - Run tests"
	@echo "  benchmark      - Run benchmarks"
	@echo "  profile        - Build and run with profiling"
	@echo "  audit          - Check dependencies and security"
	@echo "  analyze-size   - Analyze binary size and composition"
	@echo "  help           - Show this help message"