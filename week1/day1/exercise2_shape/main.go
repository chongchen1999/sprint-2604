package main

import (
	"fmt"
	"math"
)

// ==================== Exercise 2: Shape Interface ====================

type Shape interface {
	Area() float64
	Perimeter() float64
}

// ---- Circle ----

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// ---- Rectangle ----

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// ---- Triangle (Heron's formula) ----

type Triangle struct {
	A, B, C float64 // three sides
}

func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

// ---- PrintShapeInfo ----

func PrintShapeInfo(s Shape) {
	fmt.Printf("  %s\n", Describe(s))
	fmt.Printf("  Area:      %.4f\n", s.Area())
	fmt.Printf("  Perimeter: %.4f\n", s.Perimeter())
}

// ---- Type Switch ----

func Describe(s Shape) string {
	switch v := s.(type) {
	case Circle:
		return fmt.Sprintf("Circle(radius=%.2f)", v.Radius)
	case Rectangle:
		return fmt.Sprintf("Rectangle(%.2f x %.2f)", v.Width, v.Height)
	case Triangle:
		return fmt.Sprintf("Triangle(sides=%.2f, %.2f, %.2f)", v.A, v.B, v.C)
	default:
		return "Unknown shape"
	}
}

func main() {
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 3, Height: 4},
		Triangle{A: 3, B: 4, C: 5}, // right triangle
	}

	for _, s := range shapes {
		PrintShapeInfo(s)
		fmt.Println()
	}
}
