package main

import "fmt"

// ==================== Slice Internals ====================

func sliceInternals() {
	fmt.Println("=== Slice Internals: len, cap, underlying array ===")

	// Make with length and capacity
	s := make([]int, 3, 5)
	fmt.Printf("s=%v, len=%d, cap=%d\n", s, len(s), cap(s))

	s = append(s, 10, 20) // len=5, cap=5 (still within capacity)
	fmt.Printf("after append 2: s=%v, len=%d, cap=%d\n", s, len(s), cap(s))

	s = append(s, 30) // len=6, cap=10 (exceeds cap, triggers reallocation)
	fmt.Printf("after append 3: s=%v, len=%d, cap=%d\n", s, len(s), cap(s))
}

// ==================== Slice Gotcha: Shared Underlying Array ====================

func sliceGotcha() {
	fmt.Println("\n=== Slice Gotcha: sub-slice shares memory ===")

	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3] // [2, 3], but points to same underlying array

	fmt.Printf("original=%v, sub=%v\n", original, sub)

	sub[0] = 99 // modifies original too!
	fmt.Printf("after sub[0]=99: original=%v, sub=%v\n", original, sub)

	// Safe copy
	safeCopy := make([]int, len(sub))
	copy(safeCopy, sub)
	safeCopy[0] = 0
	fmt.Printf("safeCopy modified: original=%v, safeCopy=%v\n", original, safeCopy)
}

// ==================== Append Reallocation ====================

func appendRealloc() {
	fmt.Println("\n=== Append Reallocation ===")

	s := []int{1, 2, 3}
	fmt.Printf("before: %v, cap=%d, ptr=%p\n", s, cap(s), s)

	s = append(s, 4) // cap exceeded, new array allocated
	fmt.Printf("after:  %v, cap=%d, ptr=%p (new pointer!)\n", s, cap(s), s)
}

// ==================== Map ====================

func mapExample() {
	fmt.Println("\n=== Map ===")

	// Create and populate
	prices := map[string]float64{
		"BTC": 50000.0,
		"ETH": 3000.0,
	}

	// Access with comma-ok pattern
	if price, ok := prices["BTC"]; ok {
		fmt.Printf("BTC price: %.2f\n", price)
	}

	if _, ok := prices["DOGE"]; !ok {
		fmt.Println("DOGE not found")
	}

	// Delete
	delete(prices, "ETH")
	fmt.Printf("after delete ETH: %v\n", prices)

	// Iteration order is random
	m := map[int]string{1: "a", 2: "b", 3: "c", 4: "d", 5: "e"}
	fmt.Print("iteration order (random): ")
	for k, v := range m {
		fmt.Printf("%d:%s ", k, v)
	}
	fmt.Println()
}

// ==================== Struct + Embedding ====================

type Animal struct {
	Name string
	Age  int
}

func (a Animal) Speak() string {
	return fmt.Sprintf("I'm %s, age %d", a.Name, a.Age)
}

// Dog embeds Animal: "inherits" Name, Age, Speak()
type Dog struct {
	Animal
	Breed string
}

func (d Dog) Fetch() string {
	return fmt.Sprintf("%s fetches the ball!", d.Name) // Name promoted from Animal
}

func structEmbedding() {
	fmt.Println("\n=== Struct Embedding ===")

	d := Dog{
		Animal: Animal{Name: "Rex", Age: 3},
		Breed:  "Labrador",
	}

	fmt.Println(d.Speak()) // promoted method
	fmt.Println(d.Fetch())
	fmt.Printf("Name: %s (promoted field)\n", d.Name)
}

func main() {
	sliceInternals()
	sliceGotcha()
	appendRealloc()
	mapExample()
	structEmbedding()
}
