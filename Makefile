.PHONY: build test clean run help

BINARY_NAME=sortCli
BUILD_DIR=build

GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOTOOL=$(GOCMD) tool
GOVET=$(GOCMD) vet
GOLINT=golint
GOLINT_PATH=$(shell go env GOPATH)/bin/golint

help:
	@echo "Available targets:"
	@echo "  build      - Build the application"
	@echo "  test       - Run all tests"
	@echo "  clean      - Clean build artifacts"
	@echo "  run        - Run the application with example input"
	@echo "  install    - Install the application"
	@echo "  lint       - Run linting checks"
	@echo "  vet        - Run go vet"
	@echo "  check      - Run all quality checks (vet + lint)"
	@echo "  full-test  - Run comprehensive test suite"

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd

test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOTOOL) cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

run: build
	@echo "Running $(BINARY_NAME)..."
	@echo "Usage: ./$(BUILD_DIR)/$(BINARY_NAME) -input <file> [options]"
	@echo ""
	@echo "Options:"
	@echo "  -i          Input file path (required)"
	@echo "  -o          Output file path (defaults to stdout)"
	@echo "  -r          Sort in reverse order"
	@echo "  -n          Sort numerically"
	@echo "  -u          Remove duplicate lines"
	@echo "  -f          Field to sort by (0-based)"
	@echo "  -d          Field delimiter (default: space)"

install: build
	@echo "Installing $(BINARY_NAME)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(shell go env GOPATH)/bin/
	@echo "Installed to $(shell go env GOPATH)/bin/$(BINARY_NAME)"

example: build
	@echo "Creating example input file..."
	@echo -e "zebra\napple\nbanana\ncherry" > example.txt
	@echo "Running sort example..."
	./$(BUILD_DIR)/$(BINARY_NAME) -i example.txt
	@echo ""
	@echo "Running reverse sort example..."
	./$(BUILD_DIR)/$(BINARY_NAME) -i example.txt -r
	@echo ""
	@echo "Running numeric sort example..."
	@echo -e "3\n1\n4\n2" > numbers.txt
	./$(BUILD_DIR)/$(BINARY_NAME) -i numbers.txt -n
	@echo ""
	@echo "Running field-based sort example..."
	@echo -e "zebra 3\napple 1\nbanana 2" > fields.txt
	./$(BUILD_DIR)/$(BINARY_NAME) -i fields.txt -f 1 -n
	@echo ""
	@echo "Cleaning up example files..."
	rm -f example.txt numbers.txt fields.txt

benchmark:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. ./...

full-test: build
	./scripts/test.sh

.PHONY: vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

.PHONY: lint
lint:
	@echo "Installing golint if not present..."
	@if [ ! -f "$(GOLINT_PATH)" ]; then \
		echo "Installing golint..."; \
		$(GOCMD) install golang.org/x/lint/golint@latest; \
	fi
	@echo "Running golint..."
	$(GOLINT_PATH) .
	@echo "Code quality checks passed!"

.PHONY: check
check: vet lint
	@echo "All quality checks passed!"
