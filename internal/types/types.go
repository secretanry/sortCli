package types

// Config holds the configuration for sorting operations
type Config struct {
	InputFile  string
	OutputFile string
	Reverse    bool
	Numeric    bool
	Unique     bool
	Field      int
	Delimiter  string
}
