package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ==================== Exercise 3: Config Parser with Error Handling ====================

// Sentinel error
var ErrKeyNotFound = errors.New("key not found")

// Custom error type
type ParseError struct {
	Line    int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("parse error at line %d: %s", e.Line, e.Message)
}

// Config store
type Config struct {
	data map[string]string
}

// Parse parses key=value lines from a string
func Parse(input string) (*Config, error) {
	cfg := &Config{data: make(map[string]string)}
	scanner := bufio.NewScanner(strings.NewReader(input))

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, &ParseError{
				Line:    lineNum,
				Message: fmt.Sprintf("invalid format: %q (expected key=value)", line),
			}
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if key == "" {
			return nil, &ParseError{
				Line:    lineNum,
				Message: "empty key",
			}
		}

		cfg.data[key] = value
	}

	return cfg, nil
}

// Get retrieves a value by key, wraps ErrKeyNotFound
func (c *Config) Get(key string) (string, error) {
	val, ok := c.data[key]
	if !ok {
		return "", fmt.Errorf("config.Get(%q): %w", key, ErrKeyNotFound)
	}
	return val, nil
}

func main() {
	input := `# Database config
host = localhost
port = 5432
dbname = trading

# invalid line below
bad_line_no_equals
`

	fmt.Println("=== Parse valid config ===")
	validInput := `host = localhost
port = 5432
dbname = trading`

	cfg, err := Parse(validInput)
	if err != nil {
		fmt.Printf("Parse error: %v\n", err)
		os.Exit(1)
	}

	for _, key := range []string{"host", "port", "dbname"} {
		val, _ := cfg.Get(key)
		fmt.Printf("  %s = %s\n", key, val)
	}

	// ---- errors.Is: check for ErrKeyNotFound ----
	fmt.Println("\n=== errors.Is ===")
	_, err = cfg.Get("missing_key")
	if errors.Is(err, ErrKeyNotFound) {
		fmt.Printf("  Caught: %v\n", err)
		fmt.Println("  errors.Is(err, ErrKeyNotFound) = true")
	}

	// ---- errors.As: extract ParseError ----
	fmt.Println("\n=== errors.As ===")
	_, err = Parse(input) // has "bad_line_no_equals"
	var pe *ParseError
	if errors.As(err, &pe) {
		fmt.Printf("  Caught ParseError: line=%d, message=%q\n", pe.Line, pe.Message)
	}

	// ---- Error wrapping chain ----
	fmt.Println("\n=== Wrapping Chain ===")
	wrappedErr := fmt.Errorf("loadApp: %w", fmt.Errorf("readConfig: %w", ErrKeyNotFound))
	fmt.Printf("  Full chain: %v\n", wrappedErr)
	fmt.Printf("  errors.Is(chain, ErrKeyNotFound) = %t\n", errors.Is(wrappedErr, ErrKeyNotFound))
}
