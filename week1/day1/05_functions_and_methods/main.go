package main

import "fmt"

// ==================== Multiple Return Values ====================

func swap(a, b int) (int, int) {
	return b, a
}

// Named return values + naked return
func divide(a, b float64) (result float64, err error) {
	if b == 0 {
		err = fmt.Errorf("division by zero")
		return // naked return: returns named values
	}
	result = a / b
	return
}

// ==================== Value Receiver vs Pointer Receiver ====================

type Counter struct {
	count int
}

// Value receiver: operates on a COPY, original unchanged
func (c Counter) ValueIncrement() {
	c.count++
	fmt.Printf("  inside ValueIncrement: count=%d\n", c.count)
}

// Pointer receiver: operates on the ORIGINAL
func (c *Counter) PointerIncrement() {
	c.count++
	fmt.Printf("  inside PointerIncrement: count=%d\n", c.count)
}

func demonstrateReceivers() {
	fmt.Println("=== Value vs Pointer Receiver ===")
	c := Counter{count: 0}

	c.ValueIncrement()
	fmt.Printf("  after ValueIncrement: count=%d (unchanged!)\n", c.count)

	c.PointerIncrement()
	fmt.Printf("  after PointerIncrement: count=%d (modified)\n", c.count)
}

// ==================== Closure ====================

func makeCounter(start int) func() int {
	count := start
	return func() int {
		count++ // captures `count` from outer scope
		return count
	}
}

func makeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func demonstrateClosures() {
	fmt.Println("\n=== Closures ===")

	counter := makeCounter(0)
	fmt.Printf("  counter: %d, %d, %d\n", counter(), counter(), counter())

	double := makeMultiplier(2)
	triple := makeMultiplier(3)
	fmt.Printf("  double(5)=%d, triple(5)=%d\n", double(5), triple(5))
}

// ==================== Defer ====================

func demonstrateDefer() {
	fmt.Println("\n=== Defer (LIFO order) ===")

	fmt.Println("  start")
	defer fmt.Println("  deferred 1 (runs last)")
	defer fmt.Println("  deferred 2")
	defer fmt.Println("  deferred 3 (runs first)")
	fmt.Println("  end")
}

// Defer evaluates arguments immediately, but executes later
func deferArgEvaluation() {
	fmt.Println("\n=== Defer Argument Evaluation ===")

	x := 10
	defer fmt.Printf("  deferred x=%d (captured at defer time)\n", x)
	x = 20
	fmt.Printf("  current x=%d\n", x)
}

// Defer with named return can modify the return value
func deferModifyReturn() (result int) {
	defer func() {
		result *= 2 // modifies named return value!
	}()
	return 10 // result=10, then defer makes it 20
}

// ==================== First-Class Functions ====================

func apply(nums []int, fn func(int) int) []int {
	result := make([]int, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

func demonstrateFirstClass() {
	fmt.Println("\n=== First-Class Functions ===")

	nums := []int{1, 2, 3, 4, 5}

	squared := apply(nums, func(n int) int { return n * n })
	fmt.Printf("  squared: %v\n", squared)

	negated := apply(nums, func(n int) int { return -n })
	fmt.Printf("  negated: %v\n", negated)
}

func main() {
	fmt.Println("=== Multiple Return Values ===")
	a, b := swap(1, 2)
	fmt.Printf("  swap(1,2) = %d, %d\n", a, b)
	r, err := divide(10, 3)
	fmt.Printf("  divide(10,3) = %.2f, err=%v\n", r, err)

	demonstrateReceivers()
	demonstrateClosures()
	demonstrateDefer()
	deferArgEvaluation()

	fmt.Println("\n=== Defer Modify Return ===")
	fmt.Printf("  deferModifyReturn() = %d (10 * 2 = 20)\n", deferModifyReturn())

	demonstrateFirstClass()
}
