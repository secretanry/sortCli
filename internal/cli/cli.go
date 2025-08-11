package cli

import (
	"flag"
	"fmt"
	"os"

	"sortCli/internal/sorter"
	"sortCli/internal/types"
)

// Run executes the CLI application with parsed flags
func Run() error {
	config := parseFlags(nil)

	if config.InputFile == "" {
		return fmt.Errorf("input file is required")
	}

	sorter := sorter.NewSorter(config)

	if err := sorter.Process(); err != nil {
		return fmt.Errorf("failed to process file: %w", err)
	}

	return nil
}

func parseFlags(fs *flag.FlagSet) *types.Config {
	if fs == nil {
		fs = flag.CommandLine
	}

	config := &types.Config{}

	fs.StringVar(&config.InputFile, "i", "", "Input file path")
	fs.StringVar(&config.OutputFile, "o", "", "Output file path (defaults to stdout)")
	fs.BoolVar(&config.Reverse, "r", false, "Sort in reverse order")
	fs.BoolVar(&config.Numeric, "n", false, "Sort numerically")
	fs.BoolVar(&config.Unique, "u", false, "Remove duplicate lines")
	fs.IntVar(&config.Field, "f", 0, "Field to sort by (0-based)")
	fs.StringVar(&config.Delimiter, "d", " ", "Field delimiter")

	if fs == flag.CommandLine {
		fs.Parse(os.Args[1:])
	}

	if config.OutputFile == "" {
		config.OutputFile = "-"
	}

	return config
}
