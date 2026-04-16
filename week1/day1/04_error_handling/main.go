package main

import (
	"errors"
	"fmt"
)

// ==================== Basic Error ====================

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// ==================== Custom Error Type ====================

type ParseError struct {
	Line    int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

// Sentinel error
var ErrKeyNotFound = errors.New("key not found")

func parseConfig(line int, key string) (string, error) {
	if key == "" {
		return "", &ParseError{Line: line, Message: "empty key"}
	}
	if key == "missing" {
		// Wrap sentinel error with context using %w
		return "", fmt.Errorf("line %d: %w", line, ErrKeyNotFound)
	}
	return "value_of_" + key, nil
}

// ==================== errors.Is — check error identity in chain ====================

func demonstrateErrorsIs() {
	fmt.Println("=== errors.Is ===")

	_, err := parseConfig(5, "missing")
	fmt.Printf("  raw error: %v\n", err)

	// errors.Is walks the wrapping chain
	if errors.Is(err, ErrKeyNotFound) {
		fmt.Println("  errors.Is(err, ErrKeyNotFound) = true")
	}

	// Direct comparison won't work on wrapped errors
	if err == ErrKeyNotFound {
		fmt.Println("  this won't print — err is wrapped")
	} else {
		fmt.Println("  err == ErrKeyNotFound is false (wrapped)")
	}
}

// ==================== errors.As — extract concrete error type ====================

func demonstrateErrorsAs() {
	fmt.Println("\n=== errors.As ===")

	_, err := parseConfig(10, "")
	fmt.Printf("  raw error: %v\n", err)

	var pe *ParseError
	if errors.As(err, &pe) {
		fmt.Printf("  extracted ParseError: line=%d, message=%q\n", pe.Line, pe.Message)
	}
}

// ==================== Error Wrapping Chain ====================

func readConfig() error {
	_, err := parseConfig(3, "missing")
	if err != nil {
		return fmt.Errorf("readConfig: %w", err) // wrap again
	}
	return nil
}

func initApp() error {
	err := readConfig()
	if err != nil {
		return fmt.Errorf("initApp: %w", err) // wrap once more
	}
	return nil
}

func demonstrateWrappingChain() {
	fmt.Println("\n=== Error Wrapping Chain ===")

	err := initApp()
	fmt.Printf("  full chain: %v\n", err)

	// errors.Is still finds the sentinel through multiple wraps
	if errors.Is(err, ErrKeyNotFound) {
		fmt.Println("  found ErrKeyNotFound through 3 layers of wrapping!")
	}
}

// ==================== panic / recover ====================

func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	return a / b, nil // b=0 causes runtime panic
}

func demonstratePanicRecover() {
	fmt.Println("\n=== panic / recover ===")

	result, err := safeDivide(10, 0)
	if err != nil {
		fmt.Printf("  caught: %v\n", err)
	} else {
		fmt.Printf("  result: %d\n", result)
	}

	result, err = safeDivide(10, 3)
	fmt.Printf("  normal: result=%d, err=%v\n", result, err)
}

func main() {
	fmt.Println("=== Basic Error ===")
	if result, err := divide(10, 0); err != nil {
		fmt.Printf("  error: %v\n", err)
	} else {
		fmt.Printf("  result: %f\n", result)
	}

	demonstrateErrorsIs()
	demonstrateErrorsAs()
	demonstrateWrappingChain()
	demonstratePanicRecover()
}
