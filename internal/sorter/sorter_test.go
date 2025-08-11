package sorter

import (
	"os"
	"path/filepath"
	"testing"

	"sortCli/internal/types"
)

func TestNewSorter(t *testing.T) {
	config := &types.Config{}
	sorter := NewSorter(config)

	if sorter.config != config {
		t.Errorf("Expected config to be set, got %v", sorter.config)
	}

	if len(sorter.lines) != 0 {
		t.Errorf("Expected empty lines slice, got %d", len(sorter.lines))
	}
}

func TestExtractKey(t *testing.T) {
	sorter := &Sorter{
		config: &types.Config{Field: 0, Delimiter: " "},
	}

	testCases := []struct {
		line     string
		expected string
	}{
		{"hello world", "hello world"},
		{"", ""},
		{"single", "single"},
	}

	for _, tc := range testCases {
		result := sorter.extractKey(tc.line)
		if result != tc.expected {
			t.Errorf("extractKey(%q) = %q, expected %q", tc.line, result, tc.expected)
		}
	}
}

func TestExtractKeyWithField(t *testing.T) {
	sorter := &Sorter{
		config: &types.Config{Field: 1, Delimiter: " "},
	}

	testCases := []struct {
		line     string
		expected string
	}{
		{"hello world test", "world"},
		{"hello world", "world"},
		{"hello", ""},
		{"", ""},
	}

	for _, tc := range testCases {
		result := sorter.extractKey(tc.line)
		if result != tc.expected {
			t.Errorf("extractKey(%q) = %q, expected %q", tc.line, result, tc.expected)
		}
	}
}

func TestExtractKeyWithCustomDelimiter(t *testing.T) {
	sorter := &Sorter{
		config: &types.Config{Field: 1, Delimiter: ","},
	}

	testCases := []struct {
		line     string
		expected string
	}{
		{"hello,world,test", "world"},
		{"hello,world", "world"},
		{"hello", ""},
		{"", ""},
	}

	for _, tc := range testCases {
		result := sorter.extractKey(tc.line)
		if result != tc.expected {
			t.Errorf("extractKey(%q) = %q, expected %q", tc.line, result, tc.expected)
		}
	}
}

func TestCompareNumeric(t *testing.T) {
	sorter := &Sorter{}

	testCases := []struct {
		a        string
		b        string
		expected bool
	}{
		{"1", "2", true},
		{"2", "1", false},
		{"1.5", "1.6", true},
		{"1.6", "1.5", false},
		{"abc", "def", true},
		{"def", "abc", false},
		{"1", "abc", true},
		{"abc", "1", false},
		{"", "1", true},
		{"1", "", false},
	}

	for _, tc := range testCases {
		result := sorter.compareNumeric(tc.a, tc.b)
		if result != tc.expected {
			t.Errorf("compareNumeric(%q, %q) = %v, expected %v", tc.a, tc.b, result, tc.expected)
		}
	}
}

func TestRemoveDuplicates(t *testing.T) {
	testCases := []struct {
		input    []string
		expected []string
	}{
		{
			[]string{"a", "b", "c"},
			[]string{"a", "b", "c"},
		},
		{
			[]string{"a", "a", "b", "b", "c"},
			[]string{"a", "b", "c"},
		},
		{
			[]string{"a", "a", "a"},
			[]string{"a"},
		},
		{
			[]string{},
			[]string{},
		},
		{
			[]string{"a"},
			[]string{"a"},
		},
	}

	for _, tc := range testCases {
		sorter := &Sorter{lines: tc.input}
		sorter.removeDuplicates()

		if len(sorter.lines) != len(tc.expected) {
			t.Errorf("Expected %d lines, got %d", len(tc.expected), len(sorter.lines))
			continue
		}

		for i, expected := range tc.expected {
			if sorter.lines[i] != expected {
				t.Errorf("Expected line %d to be %q, got %q", i, expected, sorter.lines[i])
			}
		}
	}
}

func TestSortLines(t *testing.T) {
	testCases := []struct {
		input    []string
		config   *types.Config
		expected []string
	}{
		{
			[]string{"c", "a", "b"},
			&types.Config{Field: 0, Delimiter: " ", Reverse: false, Numeric: false},
			[]string{"a", "b", "c"},
		},
		{
			[]string{"c", "a", "b"},
			&types.Config{Field: 0, Delimiter: " ", Reverse: true, Numeric: false},
			[]string{"c", "b", "a"},
		},
		{
			[]string{"3", "1", "2"},
			&types.Config{Field: 0, Delimiter: " ", Reverse: false, Numeric: true},
			[]string{"1", "2", "3"},
		},
		{
			[]string{"3", "1", "2"},
			&types.Config{Field: 0, Delimiter: " ", Reverse: true, Numeric: true},
			[]string{"3", "2", "1"},
		},
	}

	for _, tc := range testCases {
		sorter := &Sorter{
			config: tc.config,
			lines:  tc.input,
		}

		sorter.sortLines()

		if len(sorter.lines) != len(tc.expected) {
			t.Errorf("Expected %d lines, got %d", len(tc.expected), len(sorter.lines))
			continue
		}

		for i, expected := range tc.expected {
			if sorter.lines[i] != expected {
				t.Errorf("Expected line %d to be %q, got %q", i, expected, sorter.lines[i])
			}
		}
	}
}

func TestSortLinesByField(t *testing.T) {
	input := []string{
		"zebra 3",
		"apple 1",
		"banana 2",
	}

	expected := []string{
		"apple 1",
		"banana 2",
		"zebra 3",
	}

	sorter := &Sorter{
		config: &types.Config{Field: 1, Delimiter: " ", Reverse: false, Numeric: true},
		lines:  input,
	}

	sorter.sortLines()

	for i, expectedLine := range expected {
		if sorter.lines[i] != expectedLine {
			t.Errorf("Expected line %d to be %q, got %q", i, expectedLine, sorter.lines[i])
		}
	}
}

func TestProcessWithFile(t *testing.T) {
	tempDir := t.TempDir()
	inputFile := filepath.Join(tempDir, "input.txt")
	outputFile := filepath.Join(tempDir, "output.txt")

	inputContent := "c\na\nb\n"
	if err := os.WriteFile(inputFile, []byte(inputContent), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	config := &types.Config{
		InputFile:  inputFile,
		OutputFile: outputFile,
		Reverse:    false,
		Numeric:    false,
		Unique:     false,
		Field:      0,
		Delimiter:  " ",
	}

	sorter := NewSorter(config)
	if err := sorter.Process(); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	outputContent, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	expected := "a\nb\nc\n"
	if string(outputContent) != expected {
		t.Errorf("Expected output %q, got %q", expected, string(outputContent))
	}
}

func TestProcessWithUnique(t *testing.T) {
	tempDir := t.TempDir()
	inputFile := filepath.Join(tempDir, "input.txt")
	outputFile := filepath.Join(tempDir, "output.txt")

	inputContent := "a\na\nb\nb\nc\n"
	if err := os.WriteFile(inputFile, []byte(inputContent), 0644); err != nil {
		t.Fatalf("Failed to create input file: %v", err)
	}

	config := &types.Config{
		InputFile:  inputFile,
		OutputFile: outputFile,
		Reverse:    false,
		Numeric:    false,
		Unique:     true,
		Field:      0,
		Delimiter:  " ",
	}

	sorter := NewSorter(config)
	if err := sorter.Process(); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	outputContent, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	expected := "a\nb\nc\n"
	if string(outputContent) != expected {
		t.Errorf("Expected output %q, got %q", expected, string(outputContent))
	}
}
