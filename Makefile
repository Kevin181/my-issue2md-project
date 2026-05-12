# Makefile for issue2md

.PHONY: all build test clean install web help

# Variables
GO := go
GOBIN := $(shell $(GO) env GOPATH)/bin
MAIN_CLI := cmd/issue2md/main.go
MAIN_WEB := cmd/issue2mdweb/main.go
BINARY_CLI := issue2md
BINARY_WEB := issue2mdweb
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

# Default target
all: build

# Build CLI tool
build:
	$(GO) build $(LDFLAGS) -o $(BINARY_CLI) $(MAIN_CLI)

# Build web tool
web:
	$(GO) build $(LDFLAGS) -o $(BINARY_WEB) $(MAIN_WEB)

# Run tests
test:
	$(GO) test -v ./...

# Run tests with coverage
test-coverage:
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out

# Clean build artifacts
clean:
	$(GO) clean
	rm -f $(BINARY_CLI) $(BINARY_WEB) coverage.out

# Install tool
install: build
	cp $(BINARY_CLI) $(GOBIN)

# Run CLI
run:
	$(GO) run $(MAIN_CLI) $(ARGS)

# Development setup
dev-deps:
	$(GO) install golang.org/x/tools/cmd/goimports@latest
	$(GO) install golang.org/x/lint/golint@latest

# Format code
fmt:
	$(GO) fmt ./...

# Lint code
lint:
	golint ./...

# Check
check: fmt lint test

# Show help
help:
	@echo "Available targets:"
	@echo "  build      - Build the CLI tool"
	@echo "  web        - Build the web tool"
	@echo "  test       - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  clean      - Clean build artifacts"
	@echo "  install    - Install the tool"
	@echo "  run        - Run the CLI tool"
	@echo "  dev-deps   - Install development dependencies"
	@echo "  fmt        - Format code"
	@echo "  lint       - Lint code"
	@echo "  check      - Run all checks (fmt, lint, test)"