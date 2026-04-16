package main

import (
	"fmt"
	"math"
	"strings"
)

// ==================== Implicit Implementation (Duck Typing) ====================

// Any type that has Area() and Perimeter() satisfies Shape.
// No "implements" keyword needed.
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

type Rectangle struct{ Width, Height float64 }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func printShape(s Shape) {
	fmt.Printf("  Area=%.2f, Perimeter=%.2f\n", s.Area(), s.Perimeter())
}

// ==================== Type Assertion ====================

func describeShape(s Shape) string {
	switch v := s.(type) {
	case Circle:
		return fmt.Sprintf("Circle with radius %.2f", v.Radius)
	case Rectangle:
		return fmt.Sprintf("Rectangle %0.f x %.0f", v.Width, v.Height)
	default:
		return "Unknown shape"
	}
}

// ==================== Interface Composition ====================

type Reader interface{ Read(p []byte) (int, error) }
type Writer interface{ Write(p []byte) (int, error) }
type ReadWriter interface {
	Reader
	Writer
}

// ==================== Empty Interface ====================

func printAnything(v any) {
	fmt.Printf("  type=%T, value=%v\n", v, v)
}

// ==================== Interface Nil Gotcha ====================

type MyError struct{ Code int }

func (e *MyError) Error() string { return fmt.Sprintf("error code %d", e.Code) }

func mayFail(fail bool) error {
	var err *MyError // nil pointer
	if fail {
		err = &MyError{Code: 500}
	}
	return err // GOTCHA: returns non-nil interface even when err is nil!
}

func interfaceNilGotcha() {
	fmt.Println("\n=== Interface Nil Gotcha ===")

	err := mayFail(false)
	// err is interface{*MyError, nil}, NOT nil interface
	fmt.Printf("  err == nil? %t (SURPRISE! should be true but isn't)\n", err == nil)

	// Correct pattern: return nil explicitly
	// if !fail { return nil }
}

// ==================== Stringer Interface ====================

type Trader struct {
	Name   string
	Profit float64
}

// Implements fmt.Stringer — controls how fmt.Println displays this type
func (t Trader) String() string {
	sign := "+"
	if t.Profit < 0 {
		sign = ""
	}
	return fmt.Sprintf("Trader{%s, %s%.2f%%}", t.Name, sign, t.Profit)
}

func main() {
	fmt.Println("=== Implicit Implementation ===")
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 3, Height: 4},
	}
	for _, s := range shapes {
		fmt.Println(describeShape(s))
		printShape(s)
	}

	fmt.Println("\n=== Empty Interface (any) ===")
	printAnything(42)
	printAnything("hello")
	printAnything([]int{1, 2, 3})

	// Type assertion with comma-ok
	fmt.Println("\n=== Type Assertion ===")
	var s Shape = Circle{Radius: 10}
	if c, ok := s.(Circle); ok {
		fmt.Printf("  It's a Circle! Radius=%.0f\n", c.Radius)
	}

	interfaceNilGotcha()

	fmt.Println("\n=== Stringer Interface ===")
	traders := []Trader{
		{"Alice", 15.3},
		{"Bob", -4.2},
	}
	for _, t := range traders {
		fmt.Printf("  %s\n", t) // calls String() automatically
	}

	_ = strings.NewReader("") // Reader interface example
}
