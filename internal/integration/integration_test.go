package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"sortCli/internal/sorter"
	"sortCli/internal/types"
	"strings"
	"testing"
)

func TestFullWorkflow(t *testing.T) {
	tempDir := t.TempDir()

	testCases := []struct {
		name           string
		inputContent   string
		config         *types.Config
		expectedOutput string
	}{
		{
			name:         "Basic alphabetical sort",
			inputContent: "zebra\napple\nbanana\ncherry",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "basic.txt"),
				OutputFile: filepath.Join(tempDir, "basic_out.txt"),
				Reverse:    false,
				Numeric:    false,
				Unique:     false,
				Field:      0,
				Delimiter:  " ",
			},
			expectedOutput: "apple\nbanana\ncherry\nzebra\n",
		},
		{
			name:         "Reverse alphabetical sort",
			inputContent: "zebra\napple\nbanana\ncherry",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "reverse.txt"),
				OutputFile: filepath.Join(tempDir, "reverse_out.txt"),
				Reverse:    true,
				Numeric:    false,
				Unique:     false,
				Field:      0,
				Delimiter:  " ",
			},
			expectedOutput: "zebra\ncherry\nbanana\napple\n",
		},
		{
			name:         "Numeric sort",
			inputContent: "3\n1\n4\n2",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "numeric.txt"),
				OutputFile: filepath.Join(tempDir, "numeric_out.txt"),
				Reverse:    false,
				Numeric:    true,
				Unique:     false,
				Field:      0,
				Delimiter:  " ",
			},
			expectedOutput: "1\n2\n3\n4\n",
		},
		{
			name:         "Field-based numeric sort",
			inputContent: "zebra 3\napple 1\nbanana 2",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "field.txt"),
				OutputFile: filepath.Join(tempDir, "field_out.txt"),
				Reverse:    false,
				Numeric:    true,
				Unique:     false,
				Field:      1,
				Delimiter:  " ",
			},
			expectedOutput: "apple 1\nbanana 2\nzebra 3\n",
		},
		{
			name:         "Unique with duplicates",
			inputContent: "a\na\nb\nb\nc",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "unique.txt"),
				OutputFile: filepath.Join(tempDir, "unique_out.txt"),
				Reverse:    false,
				Numeric:    false,
				Unique:     true,
				Field:      0,
				Delimiter:  " ",
			},
			expectedOutput: "a\nb\nc\n",
		},
		{
			name:         "CSV with custom delimiter",
			inputContent: "zebra,3,2023\napple,1,2021\nbanana,2,2022",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "csv.txt"),
				OutputFile: filepath.Join(tempDir, "csv_out.txt"),
				Reverse:    false,
				Numeric:    true,
				Unique:     false,
				Field:      1,
				Delimiter:  ",",
			},
			expectedOutput: "apple,1,2021\nbanana,2,2022\nzebra,3,2023\n",
		},
		{
			name:         "Complex mixed scenario",
			inputContent: "zebra 3 2023\napple 1 2021\nzebra 3 2023\nbanana 2 2022",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "complex.txt"),
				OutputFile: filepath.Join(tempDir, "complex_out.txt"),
				Reverse:    true,
				Numeric:    true,
				Unique:     true,
				Field:      1,
				Delimiter:  " ",
			},
			expectedOutput: "zebra 3 2023\nbanana 2 2022\napple 1 2021\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(tc.config.InputFile, []byte(tc.inputContent), 0644); err != nil {
				t.Fatalf("Failed to create input file: %v", err)
			}

			sorter := sorter.NewSorter(tc.config)
			if err := sorter.Process(); err != nil {
				t.Fatalf("Process failed: %v", err)
			}

			outputContent, err := os.ReadFile(tc.config.OutputFile)
			if err != nil {
				t.Fatalf("Failed to read output file: %v", err)
			}

			if string(outputContent) != tc.expectedOutput {
				t.Errorf("Expected output %q, got %q", tc.expectedOutput, string(outputContent))
			}
		})
	}
}

func TestErrorScenarios(t *testing.T) {
	tempDir := t.TempDir()

	testCases := []struct {
		name        string
		config      *types.Config
		expectError bool
	}{
		{
			name: "Missing input file",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "nonexistent.txt"),
				OutputFile: filepath.Join(tempDir, "output.txt"),
			},
			expectError: true,
		},
		{
			name: "Invalid output directory",
			config: &types.Config{
				InputFile:  filepath.Join(tempDir, "input.txt"),
				OutputFile: "/nonexistent/directory/output.txt",
			},
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.config.InputFile != filepath.Join(tempDir, "nonexistent.txt") {
				if err := os.WriteFile(tc.config.InputFile, []byte("test"), 0644); err != nil {
					t.Fatalf("Failed to create input file: %v", err)
				}
			}

			sorter := sorter.NewSorter(tc.config)
			err := sorter.Process()

			if tc.expectError && err == nil {
				t.Error("Expected error but got none")
			}

			if !tc.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestLargeFileProcessing(t *testing.T) {
	tempDir := t.TempDir()
	inputFile := filepath.Join(tempDir, "large.txt")
	outputFile := filepath.Join(tempDir, "large_out.txt")

	largeContent := ""
	for i := 1000; i > 0; i-- {
		largeContent += fmt.Sprintf("line_%04d\n", i)
	}

	if err := os.WriteFile(inputFile, []byte(largeContent), 0644); err != nil {
		t.Fatalf("Failed to create large input file: %v", err)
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

	sorter := sorter.NewSorter(config)
	if err := sorter.Process(); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	outputContent, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(outputContent)), "\n")
	if len(lines) != 1000 {
		t.Errorf("Expected 1000 lines, got %d", len(lines))
	}

	if !strings.HasPrefix(lines[0], "line_0001") {
		t.Errorf("Expected first line to start with 'line_0001', got %s", lines[0])
	}

	if !strings.HasPrefix(lines[len(lines)-1], "line_1000") {
		t.Errorf("Expected last line to start with 'line_1000', got %s", lines[len(lines)-1])
	}
}
