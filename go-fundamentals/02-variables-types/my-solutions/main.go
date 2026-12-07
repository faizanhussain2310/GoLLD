// My Solution: Topic 02 — Variables, Types, Zero Values, Constants
// Run: cd go-fundamentals && go run ./02-variables-types/my-solutions/
package main

import "fmt"

// --- Assignment 2: Custom enum type with String() ---

type DayType int

const (
	Weekday DayType = iota
	Weekend
	Holiday
)

func (d DayType) String() string {
	switch d {
	case Weekday:
		return "Weekday"
	case Weekend:
		return "Weekend"
	case Holiday:
		return "Holiday"
	default:
		return "Unknown"
	}
}

func classify(day int) DayType {
	switch day {
	case 1, 2, 3, 4, 5:
		return Weekday
	case 6, 7:
		return Weekend
	default: // 0 or anything else treated as Holiday
		return Holiday
	}
}

func main() {
	// --- Assignment 1: All declaration forms ---
	fmt.Println("=== Assignment 1: Declaration Forms ===")

	var a int = 10   // Form 1: var with explicit type
	var b = "hello"  // Form 2: var with type inference
	c := true        // Form 3: short declaration
	var (            // Form 4: var block
		d float64 = 3.14
		e string  = "world"
		f bool              // zero value: false
	)
	fmt.Println("zero value of f (bool):", f) // false — printed BEFORE assigning
	f = true
	fmt.Println("a, b, c, d, e, f =", a, b, c, d, e, f)

	// Form 5: package-level var is declared outside main (see top of file)
	// Can't use := at package level — only var is allowed there

	// --- Assignment 2: Custom enum ---
	fmt.Println("\n=== Assignment 2: DayType Enum ===")
	fmt.Println("Weekday:", Weekday) // calls String() automatically via fmt
	fmt.Println("Weekend:", Weekend)
	fmt.Println("Holiday:", Holiday)
	for day := 0; day <= 7; day++ {
		fmt.Printf("  day %d → %s\n", day, classify(day))
	}

	// --- Assignment 3: Nil map — read safe, write panics ---
	fmt.Println("\n=== Assignment 3: Nil Map ===")

	var nilMap map[string]int

	// SAFE: reading from nil map returns zero value
	fmt.Println("read from nil map (safe):", nilMap["missing"]) // 0

	// PANIC: writing to nil map — catch it with defer+recover
	// defer only catches panics in the SAME function scope,
	// so we wrap the panicking code in an immediately-invoked function
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("caught panic:", r)
			}
		}()
		nilMap["key"] = 1 // panics here: assignment to entry in nil map
	}()

	// After the panic was caught, execution continues here normally
	// Now initialize the map properly and write successfully
	goodMap := make(map[string]int)
	goodMap["key"] = 42
	fmt.Println("after make, write succeeded:", goodMap["key"])
}
