package sorter

import (
	"os"
	"path/filepath"
	"testing"

	"sortCli/internal/types"
)

func BenchmarkSortLines(b *testing.B) {
	config := &types.Config{
		Field:     0,
		Delimiter: " ",
		Reverse:   false,
		Numeric:   false,
	}

	sorter := &Sorter{
		config: config,
		lines:  generateTestData(1000),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.sortLines()
	}
}

func BenchmarkSortLinesNumeric(b *testing.B) {
	config := &types.Config{
		Field:     0,
		Delimiter: " ",
		Reverse:   false,
		Numeric:   true,
	}

	sorter := &Sorter{
		config: config,
		lines:  generateNumericData(1000),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.sortLines()
	}
}

func BenchmarkSortLinesByField(b *testing.B) {
	config := &types.Config{
		Field:     1,
		Delimiter: " ",
		Reverse:   false,
		Numeric:   false,
	}

	sorter := &Sorter{
		config: config,
		lines:  generateFieldData(1000),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.sortLines()
	}
}

func BenchmarkRemoveDuplicates(b *testing.B) {
	testData := generateTestData(1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter := &Sorter{lines: make([]string, len(testData))}
		copy(sorter.lines, testData)
		sorter.removeDuplicates()
	}
}

func BenchmarkExtractKey(b *testing.B) {
	sorter := &Sorter{
		config: &types.Config{Field: 1, Delimiter: " "},
	}

	testLine := "hello world test example"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.extractKey(testLine)
	}
}

func BenchmarkCompareNumeric(b *testing.B) {
	sorter := &Sorter{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.compareNumeric("123.45", "67.89")
	}
}

func BenchmarkProcessLargeFile(b *testing.B) {
	tempDir := b.TempDir()
	inputFile := filepath.Join(tempDir, "large_input.txt")
	outputFile := filepath.Join(tempDir, "large_output.txt")

	generateLargeFile(inputFile, 10000)

	config := &types.Config{
		InputFile:  inputFile,
		OutputFile: outputFile,
		Reverse:    false,
		Numeric:    false,
		Unique:     false,
		Field:      0,
		Delimiter:  " ",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter := NewSorter(config)
		if err := sorter.Process(); err != nil {
			b.Fatalf("Process failed: %v", err)
		}
	}
}

func generateTestData(size int) []string {
	data := make([]string, size)
	for i := 0; i < size; i++ {
		data[i] = "line_" + string(rune('a'+i%26)) + "_" + string(rune('0'+i%10))
	}
	return data
}

func generateNumericData(size int) []string {
	data := make([]string, size)
	for i := 0; i < size; i++ {
		data[i] = string(rune('0' + (size-i)%10))
	}
	return data
}

func generateFieldData(size int) []string {
	data := make([]string, size)
	for i := 0; i < size; i++ {
		data[i] = "field1 " + string(rune('a'+i%26)) + " field3"
	}
	return data
}

func generateLargeFile(filename string, lines int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	for i := 0; i < lines; i++ {
		line := "line_" + string(rune('a'+i%26)) + "_" + string(rune('0'+i%10)) + "\n"
		if _, err := file.WriteString(line); err != nil {
			return err
		}
	}

	return nil
}
