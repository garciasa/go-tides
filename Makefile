.PHONY: build run clean install test fmt vet help

BINARY_NAME=go-tides
MAIN_PATH=.

help:
	@echo "Available targets:"
	@echo "  build       - Build the binary"
	@echo "  run         - Run the application (use ARGS='...' for arguments)"
	@echo "  clean       - Remove binary and build artifacts"
	@echo "  install     - Install the binary to GOPATH/bin"
	@echo "  test        - Run tests"
	@echo "  fmt         - Format Go code"
	@echo "  vet         - Run go vet"

build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) $(MAIN_PATH)

run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_NAME) $(ARGS)

clean:
	@echo "Cleaning..."
	go clean
	rm -f $(BINARY_NAME)

install:
	@echo "Installing $(BINARY_NAME)..."
	go install $(MAIN_PATH)

test:
	@echo "Running tests..."
	go test -v ./...

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...
