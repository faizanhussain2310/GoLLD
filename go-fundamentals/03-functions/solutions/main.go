// Solutions: Topic 03 — Functions
// Run: cd go-fundamentals && go run ./03-functions/solutions/
package main

import "fmt"

// --- Solution 1: divide with custom error ---

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide %.2f by zero", a)
	}
	return a / b, nil
}

// --- Solution 2: Memoize closure ---

func memoize(fn func(int) int) func(int) int {
	cache := make(map[int]int) // the closure captures this map
	return func(n int) int {
		if cached, ok := cache[n]; ok {
			return cached // return cached value without calling fn
		}
		result := fn(n)
		cache[n] = result // store for future calls
		return result
	}
}

// --- Solution 3: safeRun with defer + recover ---

func safeRun(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	fn()
	return nil
}

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: divide ===")
	calls := [][2]float64{{10, 2}, {7, 0}, {0, 5}}
	for _, c := range calls {
		result, err := divide(c[0], c[1])
		if err != nil {
			fmt.Printf("  divide(%.0f, %.0f) → error: %v\n", c[0], c[1], err)
		} else {
			fmt.Printf("  divide(%.0f, %.0f) → %.4f\n", c[0], c[1], result)
		}
	}

	// Solution 2
	fmt.Println("\n=== Solution 2: memoize ===")
	slow := func(n int) int {
		fmt.Printf("  computing for %d\n", n)
		return n * n
	}
	memoized := memoize(slow)
	fmt.Println("  result:", memoized(5)) // prints "computing for 5", then 25
	fmt.Println("  result:", memoized(5)) // only prints 25 (cached)
	fmt.Println("  result:", memoized(6)) // prints "computing for 6", then 36
	fmt.Println("  result:", memoized(5)) // still cached

	// Solution 3
	fmt.Println("\n=== Solution 3: safeRun ===")
	err := safeRun(func() {
		fmt.Println("  normal function running...")
	})
	fmt.Println("  normal err:", err) // nil

	err = safeRun(func() {
		panic("something went wrong")
	})
	fmt.Println("  panic err:", err) // recovered from panic: ...
}
