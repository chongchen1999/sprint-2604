package main

import "fmt"

// ==================== Variable Declaration ====================

// var declaration
var globalName string = "Alpha"

// const + iota
const (
	StatusPending  = iota // 0
	StatusActive          // 1
	StatusCanceled        // 2
)

// ==================== Zero Values ====================

func showZeroValues() {
	var i int        // 0
	var f float64    // 0.0
	var b bool       // false
	var s string     // ""
	var p *int       // nil
	var sl []int     // nil
	var m map[string]int // nil

	fmt.Println("=== Zero Values ===")
	fmt.Printf("int: %d, float64: %f, bool: %t\n", i, f, b)
	fmt.Printf("string: %q, pointer: %v\n", s, p)
	fmt.Printf("slice: %v (nil=%t), map: %v (nil=%t)\n", sl, sl == nil, m, m == nil)

	// nil slice can be appended to, nil map cannot be written to
	sl = append(sl, 1) // OK
	fmt.Printf("after append: %v\n", sl)
	// m["key"] = 1  // PANIC: assignment to entry in nil map
}

// ==================== Value Type vs Reference Type ====================

func showValueVsReference() {
	fmt.Println("\n=== Value vs Reference ===")

	// Array is value type: copy on assignment
	a1 := [3]int{1, 2, 3}
	a2 := a1
	a2[0] = 99
	fmt.Printf("array a1: %v, a2: %v (independent copies)\n", a1, a2)

	// Slice is reference type: shares underlying array
	s1 := []int{1, 2, 3}
	s2 := s1
	s2[0] = 99
	fmt.Printf("slice s1: %v, s2: %v (shared underlying array)\n", s1, s2)

	// Struct is value type
	type Point struct{ X, Y int }
	p1 := Point{1, 2}
	p2 := p1
	p2.X = 99
	fmt.Printf("struct p1: %v, p2: %v (independent copies)\n", p1, p2)

	// Pointer makes struct reference-like
	p3 := &p1
	p3.X = 99
	fmt.Printf("via pointer p1: %v, *p3: %v (same data)\n", p1, *p3)
}

// ==================== Const + Iota ====================

// Byte size with iota bit shift
const (
	_  = iota
	KB = 1 << (10 * iota) // 1 << 10 = 1024
	MB                     // 1 << 20
	GB                     // 1 << 30
	TB                     // 1 << 40
)

func showIota() {
	fmt.Println("\n=== Iota ===")
	fmt.Printf("KB=%d, MB=%d, GB=%d, TB=%d\n", KB, MB, GB, TB)
	fmt.Printf("Status: Pending=%d, Active=%d, Canceled=%d\n",
		StatusPending, StatusActive, StatusCanceled)
}

// ==================== Short Variable Declaration ====================

func showDeclarations() {
	fmt.Println("\n=== Declarations ===")

	var x int = 10      // explicit type
	var y = 20          // type inferred
	z := 30             // short declaration (most common)
	a, b := "hello", 42 // multiple

	fmt.Printf("x=%d, y=%d, z=%d, a=%s, b=%d\n", x, y, z, a, b)

	// := can only be used inside functions, var can be used globally
}

func main() {
	showZeroValues()
	showValueVsReference()
	showIota()
	showDeclarations()
}
