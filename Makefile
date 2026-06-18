# Makefile for IPAM
# Supports building for multiple platforms and architectures

BINARY_NAME=ipam
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "latest")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"
REGISTRY=dh-registry.tyszxc.com/topeak

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build variables
BUILD_DIR=build
CMD_DIR=./cmd
MAIN_FILE=main.go

# Platform specific variables
GOOS=$(shell go env GOOS)
GOARCH=$(shell go env GOARCH)

.PHONY: all build clean test deps help

all: help

## help: Display this help message
help:
	@echo "IPAM Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make <target>"
	@echo ""
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'

## deps: Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

## build: Build for current platform
build:
	@echo "Building for $(GOOS)/$(GOARCH)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)

## build-linux: Build for Linux
build-linux:
	@echo "Building for Linux/amd64..."
	@mkdir -p $(BUILD_DIR)/linux-amd64
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/linux-amd64/$(BINARY_NAME) $(MAIN_FILE)

## build-linux-arm64: Build for Linux ARM64
build-linux-arm64:
	@echo "Building for Linux/arm64..."
	@mkdir -p $(BUILD_DIR)/linux-arm64
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/linux-arm64/$(BINARY_NAME) $(MAIN_FILE)

## build-darwin: Build for macOS (Darwin)
build-darwin:
	@echo "Building for Darwin/amd64..."
	@mkdir -p $(BUILD_DIR)/darwin-amd64
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/darwin-amd64/$(BINARY_NAME) $(MAIN_FILE)

## build-darwin-arm64: Build for macOS ARM64 (Apple Silicon)
build-darwin-arm64:
	@echo "Building for Darwin/arm64..."
	@mkdir -p $(BUILD_DIR)/darwin-arm64
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/darwin-arm64/$(BINARY_NAME) $(MAIN_FILE)

## build-windows: Build for Windows
build-windows:
	@echo "Building for Windows/amd64..."
	@mkdir -p $(BUILD_DIR)/windows-amd64
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/windows-amd64/$(BINARY_NAME).exe $(MAIN_FILE)

## build-all: Build for all supported platforms
build-all: build-linux build-linux-arm64 build-darwin build-darwin-arm64 build-windows
	@echo "All builds completed successfully!"

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

## test: Run tests
test:
	$(GOTEST) -v ./...

## test-coverage: Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

## docker-build: Build Docker image
docker-build:
	docker build -t ${REGISTRY}/ipam:$(VERSION) .

## docker-build-multi: Build Docker image for multiple platforms
docker-build-multi:
	docker buildx build --platform linux/amd64,linux/arm64 -t ${REGISTRY}/ipam:$(VERSION) .

## docker-run: Run Docker container
docker-run:
	docker run -p 8089:8089 --env-file config.env ${REGISTRY}/ipam:$(VERSION)

## docker-push: Push Docker image to registry
docker-push:
	docker push ${REGISTRY}/ipam:$(VERSION)

## fmt: Format code
fmt:
	$(GOCMD) fmt ./...

## vet: Run go vet
vet:
	$(GOCMD) vet ./...

## lint: Run golangci-lint
lint:
	golangci-lint run ./...
