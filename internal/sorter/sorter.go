package sorter

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"sortCli/internal/types"
)

// Sorter handles file sorting operations with configurable options
type Sorter struct {
	config *types.Config
	lines  []string
}

// NewSorter creates a new Sorter instance with the given configuration
func NewSorter(config *types.Config) *Sorter {
	return &Sorter{
		config: config,
		lines:  make([]string, 0),
	}
}

// Process reads, sorts, and writes the file according to configuration
func (s *Sorter) Process() error {
	if err := s.readInput(); err != nil {
		return err
	}

	if len(s.lines) == 0 {
		return nil
	}

	s.sortLines()

	if s.config.Unique {
		s.removeDuplicates()
	}

	return s.writeOutput()
}

func (s *Sorter) readInput() error {
	file, err := os.Open(s.config.InputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		s.lines = append(s.lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	return nil
}

func (s *Sorter) sortLines() {
	sort.Slice(s.lines, func(i, j int) bool {
		keyI := s.extractKey(s.lines[i])
		keyJ := s.extractKey(s.lines[j])

		var result bool
		if s.config.Numeric {
			result = s.compareNumeric(keyI, keyJ)
		} else {
			result = strings.Compare(keyI, keyJ) < 0
		}

		if s.config.Reverse {
			return !result
		}
		return result
	})
}

func (s *Sorter) extractKey(line string) string {
	if s.config.Field == 0 {
		return line
	}

	fields := strings.Split(line, s.config.Delimiter)
	if s.config.Field >= len(fields) {
		return ""
	}
	return fields[s.config.Field]
}

func (s *Sorter) compareNumeric(a, b string) bool {
	if a == "" && b == "" {
		return false
	}
	if a == "" {
		return true
	}
	if b == "" {
		return false
	}

	numA, errA := strconv.ParseFloat(a, 64)
	numB, errB := strconv.ParseFloat(b, 64)

	if errA != nil && errB != nil {
		return strings.Compare(a, b) < 0
	}
	if errA != nil {
		return false
	}
	if errB != nil {
		return true
	}

	return numA < numB
}

func (s *Sorter) removeDuplicates() {
	if len(s.lines) <= 1 {
		return
	}

	unique := make([]string, 0, len(s.lines))
	unique = append(unique, s.lines[0])

	for i := 1; i < len(s.lines); i++ {
		if s.lines[i] != s.lines[i-1] {
			unique = append(unique, s.lines[i])
		}
	}

	s.lines = unique
}

func (s *Sorter) writeOutput() error {
	var writer *bufio.Writer

	if s.config.OutputFile == "-" {
		writer = bufio.NewWriter(os.Stdout)
	} else {
		file, err := os.Create(s.config.OutputFile)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer file.Close()
		writer = bufio.NewWriter(file)
	}
	defer writer.Flush()

	for _, line := range s.lines {
		if _, err := writer.WriteString(line + "\n"); err != nil {
			return fmt.Errorf("failed to write line: %w", err)
		}
	}

	return nil
}
