package cli

import (
	"flag"
	"os"
	"testing"
)

func TestParseFlags(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-o", "out.txt", "-r", "-n", "-u", "-f", "2", "-d", ","}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.InputFile != "test.txt" {
		t.Errorf("Expected InputFile to be 'test.txt', got %s", config.InputFile)
	}

	if config.OutputFile != "out.txt" {
		t.Errorf("Expected OutputFile to be 'out.txt', got %s", config.OutputFile)
	}

	if !config.Reverse {
		t.Error("Expected Reverse to be true")
	}

	if !config.Numeric {
		t.Error("Expected Numeric to be true")
	}

	if !config.Unique {
		t.Error("Expected Unique to be true")
	}

	if config.Field != 2 {
		t.Errorf("Expected Field to be 2, got %d", config.Field)
	}

	if config.Delimiter != "," {
		t.Errorf("Expected Delimiter to be ',', got %s", config.Delimiter)
	}
}

func TestParseFlagsDefaults(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt"}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.InputFile != "test.txt" {
		t.Errorf("Expected InputFile to be 'test.txt', got %s", config.InputFile)
	}

	if config.OutputFile != "-" {
		t.Errorf("Expected OutputFile to be '-', got %s", config.OutputFile)
	}

	if config.Reverse {
		t.Error("Expected Reverse to be false")
	}

	if config.Numeric {
		t.Error("Expected Numeric to be false")
	}

	if config.Unique {
		t.Error("Expected Unique to be false")
	}

	if config.Field != 0 {
		t.Errorf("Expected Field to be 0, got %d", config.Field)
	}

	if config.Delimiter != " " {
		t.Errorf("Expected Delimiter to be ' ', got %s", config.Delimiter)
	}
}

func TestParseFlagsNoInput(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd"}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.InputFile != "" {
		t.Errorf("Expected InputFile to be empty, got %s", config.InputFile)
	}
}

func TestParseFlagsCustomDelimiter(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-d", "|"}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.Delimiter != "|" {
		t.Errorf("Expected Delimiter to be '|', got %s", config.Delimiter)
	}
}

func TestParseFlagsFieldValue(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-f", "5"}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.Field != 5 {
		t.Errorf("Expected Field to be 5, got %d", config.Field)
	}
}

func TestParseFlagsNegativeField(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-f", "-1"}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.Field != -1 {
		t.Errorf("Expected Field to be -1, got %d", config.Field)
	}
}

func TestParseFlagsAllBooleanFlags(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-r", "-n", "-u"}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if !config.Reverse {
		t.Error("Expected Reverse to be true")
	}

	if !config.Numeric {
		t.Error("Expected Numeric to be true")
	}

	if !config.Unique {
		t.Error("Expected Unique to be true")
	}
}

func TestParseFlagsEmptyDelimiter(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-d", ""}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.Delimiter != "" {
		t.Errorf("Expected Delimiter to be empty, got %s", config.Delimiter)
	}
}

func TestParseFlagsMultipleSpaces(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"cmd", "-i", "test.txt", "-d", "  "}

	config := parseFlags(fs)
	fs.Parse(os.Args[1:])

	if config.Delimiter != "  " {
		t.Errorf("Expected Delimiter to be '  ', got %s", config.Delimiter)
	}
}
