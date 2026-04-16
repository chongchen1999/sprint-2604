package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// ==================== Exercise 4: Functional Collection Operations ====================

func Filter[T any](slice []T, fn func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

func Reduce[T, U any](slice []T, init U, fn func(U, T) U) U {
	acc := init
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// ==================== Demo ====================

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Filter: keep even numbers
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Filter (evens):   %v\n", evens)

	// Filter: keep numbers > 5
	greaterThan5 := Filter(nums, func(n int) bool { return n > 5 })
	fmt.Printf("Filter (>5):      %v\n", greaterThan5)

	// Map: square each number
	squared := Map(nums, func(n int) int { return n * n })
	fmt.Printf("Map (squared):    %v\n", squared)

	// Map: int to string
	strs := Map(nums, func(n int) string { return strconv.Itoa(n) })
	fmt.Printf("Map (to string):  %v\n", strs)

	// Reduce: sum
	sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("Reduce (sum):     %d\n", sum)

	// Reduce: product
	product := Reduce(nums[:5], 1, func(acc, n int) int { return acc * n })
	fmt.Printf("Reduce (product): %d\n", product)

	// Chaining: sum of squares of even numbers
	result := Reduce(
		Map(
			Filter(nums, func(n int) bool { return n%2 == 0 }),
			func(n int) int { return n * n },
		),
		0,
		func(acc, n int) int { return acc + n },
	)
	fmt.Printf("Chain (sum of squared evens): %d\n", result)

	// String operations
	words := []string{"hello", "world", "go", "is", "great"}
	upper := Map(words, strings.ToUpper)
	fmt.Printf("Map (upper):      %v\n", upper)

	long := Filter(words, func(s string) bool { return len(s) > 3 })
	fmt.Printf("Filter (len>3):   %v\n", long)

	joined := Reduce(words, "", func(acc, s string) string {
		if acc == "" {
			return s
		}
		return acc + " " + s
	})
	fmt.Printf("Reduce (join):    %q\n", joined)

	// Run built-in tests
	fmt.Println("\n=== Running Tests ===")
	runTests()
}

// ==================== Tests ====================

func runTests() {
	tests := []testing.InternalTest{
		{"TestFilter", TestFilter},
		{"TestMap", TestMap},
		{"TestReduce", TestReduce},
	}
	for _, t := range tests {
		fmt.Printf("  %s: ", t.Name)
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("FAIL (%v)\n", r)
				}
			}()
			t.F(nil) // simplified: passing nil since we use panic for assertions
			fmt.Println("PASS")
		}()
	}
}

func assert(condition bool, msg string) {
	if !condition {
		panic(msg)
	}
}

func TestFilter(_ *testing.T) {
	// Test 1: empty slice
	result := Filter([]int{}, func(n int) bool { return true })
	assert(len(result) == 0, "empty slice should return empty")

	// Test 2: filter none
	result = Filter([]int{1, 2, 3}, func(n int) bool { return false })
	assert(len(result) == 0, "filter none should return empty")

	// Test 3: filter evens
	result = Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	assert(len(result) == 2 && result[0] == 2 && result[1] == 4, "should keep evens")
}

func TestMap(_ *testing.T) {
	// Test 1: identity
	result := Map([]int{1, 2, 3}, func(n int) int { return n })
	assert(result[0] == 1 && result[1] == 2, "identity map")

	// Test 2: type conversion
	strs := Map([]int{1, 2}, func(n int) string { return strconv.Itoa(n) })
	assert(strs[0] == "1" && strs[1] == "2", "int to string")

	// Test 3: empty
	empty := Map([]int{}, func(n int) int { return n })
	assert(len(empty) == 0, "empty map")
}

func TestReduce(_ *testing.T) {
	// Test 1: sum
	sum := Reduce([]int{1, 2, 3}, 0, func(a, b int) int { return a + b })
	assert(sum == 6, "sum should be 6")

	// Test 2: with initial value
	sum2 := Reduce([]int{1, 2, 3}, 100, func(a, b int) int { return a + b })
	assert(sum2 == 106, "sum with init 100")

	// Test 3: empty slice returns init
	sum3 := Reduce([]int{}, 42, func(a, b int) int { return a + b })
	assert(sum3 == 42, "empty reduce returns init")
}
