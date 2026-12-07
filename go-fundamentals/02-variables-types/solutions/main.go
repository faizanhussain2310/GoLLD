// Solutions: Topic 02 — Variables, Types, Zero Values, Constants
// Run: cd go-fundamentals && go run ./02-variables-types/solutions/
package main

import "fmt"

// --- Solution 2: Custom enum type with String() ---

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
	default: // 0 or anything else
		return Holiday
	}
}

// --- Solution 3: Nil map panic and recovery ---

func safeWriteToNilMap() (err string) {
	var m map[string]int

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Sprintf("caught panic: %v", r)
		}
	}()

	_ = m["key"] // SAFE: reading from nil map returns zero value

	m["key"] = 1 // PANIC: writing to nil map
	return ""
}

func main() {
	// Solution 1: All declaration forms
	fmt.Println("=== Solution 1: Declaration Forms ===")

	var a int = 10          // var with explicit type
	var b = "hello"         // var with type inference
	c := true               // short declaration
	var (                   // var block
		d float64 = 3.14
		e string  = "world"
		f bool
	)
	fmt.Println("zero value of f (bool):", f) // false
	f = true
	fmt.Println("a, b, c, d, e, f =", a, b, c, d, e, f)

	// Solution 2: Custom enum
	fmt.Println("\n=== Solution 2: DayType Enum ===")
	fmt.Println("Weekday:", Weekday)       // calls String()
	fmt.Println("Weekend:", Weekend)
	fmt.Println("Holiday:", Holiday)
	for day := 0; day <= 7; day++ {
		fmt.Printf("  day %d → %s\n", day, classify(day))
	}

	// Solution 3: Nil map panic + recovery
	fmt.Println("\n=== Solution 3: Nil Map ===")
	var nilMap map[string]int
	fmt.Println("read from nil map:", nilMap["missing"]) // 0, no panic

	result := safeWriteToNilMap()
	fmt.Println(result)

	// Fixed: initialize before writing
	goodMap := make(map[string]int)
	goodMap["key"] = 42
	fmt.Println("goodMap write succeeded:", goodMap["key"])
}
