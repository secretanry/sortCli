# SortCli

A high-performance, feature-rich command-line sorting utility written in Go.

## Features

- **Flexible Sorting**: Sort by entire lines or specific fields
- **Multiple Data Types**: Support for both string and numeric sorting
- **Field-based Sorting**: Sort by specific fields using custom delimiters
- **Reverse Sorting**: Sort in ascending or descending order
- **Duplicate Removal**: Remove duplicate lines while maintaining order
- **Custom Delimiters**: Support for any delimiter character
- **High Performance**: Optimized for large files
- **Cross-platform**: Works on Windows, macOS, and Linux

## Installation

### From Source

```bash
git clone https://github.com/secretanry/sortCli.git
cd sortCli
make install
```

### Build Locally

```bash
make build
```

## Usage

### Basic Usage

```bash
# Sort a file alphabetically
sortCli -i data.txt

# Sort and save to output file
sortCli -i data.txt -o sorted.txt

# Sort in reverse order
sortCli -i data.txt -r

# Sort numerically
sortCli -i numbers.txt -n
```

### Advanced Usage

```bash
# Sort by second field (0-based) using comma delimiter
sortCli -i data.csv -f 1 -d ","

# Sort numerically by third field, remove duplicates
sortCli -i data.txt -f 2 -n -u

# Sort by first field in reverse order
sortCli -i data.txt -f 0 -r
```

### Command Line Options

| Option | Description | Default |
|--------|-------------|---------|
| `-i` | Input file path (required) | - |
| `-o` | Output file path | stdout |
| `-r` | Sort in reverse order | false |
| `-n` | Sort numerically | false |
| `-u` | Remove duplicate lines | false |
| `-f` | Field to sort by (0-based) | 0 |
| `-d` | Field delimiter | space |

## Examples

### Example 1: Basic Text Sorting

Input file `fruits.txt`:
```
zebra
apple
banana
cherry
```

Command:
```bash
sortCli -i fruits.txt
```

Output:
```
apple
banana
cherry
zebra
```

### Example 2: Numeric Sorting

Input file `numbers.txt`:
```
3
1
4
2
```

Command:
```bash
sortCli -i numbers.txt -n
```

Output:
```
1
2
3
4
```

### Example 3: Field-based Sorting

Input file `data.txt`:
```
zebra 3
apple 1
banana 2
```

Command:
```bash
sortCli -i data.txt -f 1 -n
```

Output:
```
apple 1
banana 2
zebra 3
```

### Example 4: CSV Processing

Input file `users.csv`:
```
john,25,engineer
alice,30,designer
bob,28,manager
```

Command:
```bash
sortCli -i users.csv -f 1 -d "," -n
```

Output:
```
john,25,engineer
bob,28,manager
alice,30,designer
```

## Development

### Prerequisites

- Go 1.24 or later

### Building

```bash
make build
```

### Testing

```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

### Running Examples

```bash
make example
```

### Code Quality

```bash
make check
```

### Benchmarks

```bash
make benchmark
```

## Project Structure

```
sortCli/
├── cmd/
│   └── main.go          # Application entry point
├── internal/
│   ├── cli/
│   │   ├── cli.go       # CLI handling and flag parsing
│   │   └── cli_test.go  # CLI tests
│   └── sorter/
│       ├── sorter.go    # Core sorting logic
│       └── sorter_test.go # Sorter tests
├── go.mod               # Go module definition
├── Makefile             # Build and development tasks
└── README.md            # This file
```

## Performance

The application is optimized for performance with:

- Efficient memory usage for large files
- Optimized sorting algorithms
- Minimal memory allocations
- Fast field extraction and comparison

## Error Handling

The application provides clear error messages for:

- Missing input files
- File read/write errors
- Invalid field specifications
- Memory allocation failures

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License.
