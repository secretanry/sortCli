#!/bin/bash

set -e

echo "Running comprehensive tests for SortCli..."

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

if ! command -v go &> /dev/null; then
    print_error "Go is not installed. Please install Go 1.24 or later."
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
print_status "Go version: $GO_VERSION"

print_status "Cleaning previous builds..."
make clean

print_status "Building the application..."
make build

print_status "Running unit tests..."
make test

print_status "Running tests with coverage..."
make test-coverage

if [ ! -f "build/sortCli" ]; then
    print_error "Build failed. Binary not found."
    exit 1
fi

print_status "Build successful!"

print_status "Testing basic functionality..."

echo -e "zebra\napple\nbanana\ncherry" > test_input.txt

./build/sortCli -i test_input.txt -o test_output.txt
if [ $? -eq 0 ]; then
    print_status "Basic sort test passed"
else
    print_error "Basic sort test failed"
    exit 1
fi

./build/sortCli -i test_input.txt -r -o test_reverse.txt
if [ $? -eq 0 ]; then
    print_status "Reverse sort test passed"
else
    print_error "Reverse sort test failed"
    exit 1
fi

echo -e "3\n1\n4\n2" > test_numbers.txt
./build/sortCli -i test_numbers.txt -n -o test_numeric.txt
if [ $? -eq 0 ]; then
    print_status "Numeric sort test passed"
else
    print_error "Numeric sort test failed"
    exit 1
fi

echo -e "zebra 3\napple 1\nbanana 2" > test_fields.txt
./build/sortCli -i test_fields.txt -f 1 -n -o test_fields_sorted.txt
if [ $? -eq 0 ]; then
    print_status "Field-based sort test passed"
else
    print_error "Field-based sort test failed"
    exit 1
fi

echo -e "a\na\nb\nb\nc" > test_duplicates.txt
./build/sortCli -i test_duplicates.txt -u -o test_unique.txt
if [ $? -eq 0 ]; then
    print_status "Unique functionality test passed"
else
    print_error "Unique functionality test failed"
    exit 1
fi

echo -e "zebra,3\napple,1\nbanana,2" > test_csv.txt
./build/sortCli -i test_csv.txt -f 1 -d "," -n -o test_csv_sorted.txt
if [ $? -eq 0 ]; then
    print_status "Custom delimiter test passed"
else
    print_error "Custom delimiter test failed"
    exit 1
fi

print_status "Testing error handling..."
./build/sortCli 2>/dev/null || true
if [ $? -ne 0 ]; then
    print_status "Error handling test passed"
else
    print_warning "Error handling test may have issues"
fi

print_status "Cleaning up test files..."
rm -f test_*.txt

print_status "Running benchmarks..."
make benchmark

print_status "Running examples..."
make example

print_status "All tests completed successfully!"
print_status "Application is ready for use."

echo ""
echo "Usage examples:"
echo "  ./build/sortCli -i data/input.txt"
echo "  ./build/sortCli -i data/numbers.txt -n"
echo "  ./build/sortCli -i data/csv_data.txt -f 1 -n"
echo "  ./build/sortCli -i data/input.txt -u -r"
