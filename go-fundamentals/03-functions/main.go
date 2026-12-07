// Topic 03: Functions — multiple returns, closures, defer, variadic
//
// KEY CONCEPTS:
//   - Multiple return values (the canonical (result, error) pattern)
//   - Named return values — useful but has a gotcha (naked returns)
//   - Variadic functions (...T)
//   - Functions as first-class values (store in variables, pass as args)
//   - Closures — functions that capture variables from their enclosing scope
//   - defer — runs at function exit (LIFO order), argument captured at call site
//   - init() — runs once before main, use sparingly
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./03-functions/
package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	// --- Section: Multiple Return Values ---
	fmt.Println("=== Multiple Return Values ===")

	// The (result, error) pattern is everywhere in Go stdlib.
	// You will see this constantly in LLD code.
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.4f\n", result)
	}

	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("divide by zero:", err)
	}

	// --- Section: Named Return Values ---
	fmt.Println("\n=== Named Return Values ===")
	min, max := minMax([]int{5, 2, 8, 1, 9, 3})
	fmt.Println("min =", min, "max =", max)

	// WHY naked returns can be dangerous:
	a, b := nakedReturnGotcha(true)
	fmt.Println("nakedReturnGotcha(true)  →", a, b) // 10, 20 (modified)
	c, d := nakedReturnGotcha(false)
	fmt.Println("nakedReturnGotcha(false) →", c, d) // 0, 0 (zero values — surprising!)

	// --- Section: Variadic Functions ---
	fmt.Println("\n=== Variadic Functions ===")
	fmt.Println("sum()          =", sum())         // 0
	fmt.Println("sum(1,2,3)     =", sum(1, 2, 3))  // 6
	fmt.Println("sum(1..10)     =", sum(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))

	// Spread a slice into a variadic function with ...
	nums := []int{10, 20, 30, 40}
	fmt.Println("sum(nums...)   =", sum(nums...)) // 100

	// --- Section: Functions as First-Class Values ---
	fmt.Println("\n=== Functions as First-Class Values ===")

	// Store a function in a variable
	double := func(n int) int { return n * 2 }
	fmt.Println("double(5) =", double(5))

	// Pass a function as an argument
	fmt.Println("apply(double, 7) =", apply(double, 7))
	fmt.Println("apply(square, 4) =", apply(square, 4))

	// Return a function from a function (factory pattern)
	addFive := adder(5)
	addTen := adder(10)
	fmt.Println("addFive(3) =", addFive(3))  // 8
	fmt.Println("addTen(3)  =", addTen(3))   // 13

	// --- Section: Closures ---
	fmt.Println("\n=== Closures ===")

	counter := makeCounter()
	fmt.Println("counter() =", counter()) // 1
	fmt.Println("counter() =", counter()) // 2
	fmt.Println("counter() =", counter()) // 3

	// WHY: Each call to makeCounter() creates a SEPARATE closure with its own count.
	counter2 := makeCounter()
	fmt.Println("counter2() =", counter2()) // 1 (fresh counter)

	// --- Section: The Classic Loop-Closure Bug ---
	fmt.Println("\n=== Loop-Closure Bug (and Fix) ===")

	// BUG: All goroutines (or callbacks) capture the SAME variable i.
	// By the time the functions run, i has already reached its final value.
	buggyFuncs := make([]func(), 3)
	for i := 0; i < 3; i++ {
		buggyFuncs[i] = func() { fmt.Print(i, " ") } // captures i by reference
	}
	fmt.Print("buggy:  ")
	for _, f := range buggyFuncs {
		f()
	}
	fmt.Println("← all print 3 (the final value of i)")

	// FIX 1: Create a new variable in the loop body
	fixedFuncs := make([]func(), 3)
	for i := 0; i < 3; i++ {
		i := i // shadowing: creates a new i for each iteration
		fixedFuncs[i] = func() { fmt.Print(i, " ") }
	}
	fmt.Print("fixed:  ")
	for _, f := range fixedFuncs {
		f()
	}
	fmt.Println("← prints 0 1 2 correctly")

	// --- Section: defer ---
	fmt.Println("\n=== defer ===")
	demonstrateDefer()

	// --- Section: defer argument capture ---
	fmt.Println("\n=== defer Argument Capture ===")
	deferArgCapture()
}

// --- Section: Function Definitions ---

// divide demonstrates the canonical (result, error) return pattern.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// minMax uses named return values to make the intent clear.
// Named returns initialize to zero values and can be returned with "return".
func minMax(nums []int) (min int, max int) {
	if len(nums) == 0 {
		return // naked return: returns min=0, max=0
	}
	min, max = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return // naked return: returns the named values
}

// nakedReturnGotcha shows why naked returns can surprise you.
// The named return values are initialized to zero. If you modify them
// conditionally, a naked return may return zeros in the else branch.
func nakedReturnGotcha(modify bool) (x, y int) {
	// x and y start at 0 (their zero value)
	if modify {
		x = 10
		y = 20
		return // returns 10, 20
	}
	return // returns 0, 0 — can be surprising if you expect previous values
}

// sum is a variadic function — accepts 0 or more ints.
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// square is a named function used as a first-class value.
func square(n int) int { return n * n }

// apply accepts a function as an argument — this is the Strategy pattern in Go.
func apply(fn func(int) int, n int) int {
	return fn(n)
}

// adder returns a closure — a function that captures 'base' from its scope.
// Each call to adder() creates a new closure with its own 'base'.
func adder(base int) func(int) int {
	return func(n int) int {
		return base + n
	}
}

// makeCounter returns a closure over a local variable.
// The variable persists across calls because the closure references it.
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// demonstrateDefer shows defer execution order and common usage.
func demonstrateDefer() {
	fmt.Println("start of demonstrateDefer")

	// defer runs AFTER the function returns, in LIFO (last-in, first-out) order.
	defer fmt.Println("defer 1 — runs last")
	defer fmt.Println("defer 2 — runs second")
	defer fmt.Println("defer 3 — runs first")

	// WHY: The classic use is resource cleanup:
	// conn := openDB()
	// defer conn.Close() // guaranteed to run when function returns

	fmt.Println("end of demonstrateDefer body")
}

// deferArgCapture shows that defer captures argument VALUES at the defer call site,
// not when the deferred function executes.
func deferArgCapture() {
	msg := "original"
	// The value of msg is captured NOW (at defer call time), not when it runs.
	defer fmt.Println("deferred message:", msg)

	msg = "modified"
	fmt.Println("current message:", msg) // prints "modified"
	// The deferred call will print "original" because that was the value when defer was called.
}

// --- Section: init() ---
// init() runs before main(), after all package-level variables are initialized.
// You can have multiple init() functions — they run in declaration order.
// WHY: Use for one-time setup like registering drivers, seeding RNG, etc.
// Avoid putting complex logic here — it makes testing harder.
func init() {
	_ = strings.ToUpper // just to use the strings import
	// In a real app: database.Register(), log.SetFlags(), etc.
}
