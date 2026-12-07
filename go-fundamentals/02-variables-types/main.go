// Topic 02: Variables, Types, Zero Values, Constants
//
// KEY CONCEPTS:
//   - var vs := (short declaration) and when you can use each
//   - Every type has a zero value — Go never leaves memory uninitialized
//   - nil slice vs nil map — similar but subtly different
//   - iota for enumerations
//   - Type definitions vs type aliases
//   - Explicit type conversion (no implicit coercion)
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./02-variables-types/
package main

import "fmt"

// --- Section: Package-level declarations ---
// WHY: := cannot be used at package level. Only var is allowed here.
var globalCounter int = 0
var appName = "GoFundamentals" // type inferred as string

// Constants are evaluated at compile time.
const MaxRetries = 3
const Pi = 3.14159

func main() {
	// --- Section: Declaration forms ---
	fmt.Println("=== Declaration Forms ===")

	// Form 1: var with explicit type
	var age int = 25
	fmt.Println("var age int = 25        →", age)

	// Form 2: var with type inference
	var name = "Alice"
	fmt.Println("var name = \"Alice\"      →", name)

	// Form 3: short declaration (:=) — most common inside functions
	city := "Mumbai"
	fmt.Println("city := \"Mumbai\"        →", city)

	// Form 4: var block — useful for grouping related declarations
	var (
		x int     = 10
		y float64 = 3.14
		z bool    = true
	)
	fmt.Println("var block               →", x, y, z)

	// WHY := requires at least one NEW variable on the left:
	// age := 30 would FAIL because age is already declared above.
	// But this works:
	age, score := 30, 95 // age is reassigned, score is new
	fmt.Println("age reassigned, score new →", age, score)

	// --- Section: Zero Values ---
	fmt.Println("\n=== Zero Values ===")
	// WHY: Go initializes all variables to their zero value.
	// No garbage memory — this is a safety guarantee.
	var i int
	var f float64
	var b bool
	var s string
	fmt.Printf("int zero value:     %d\n", i)
	fmt.Printf("float64 zero value: %f\n", f)
	fmt.Printf("bool zero value:    %v\n", b)
	fmt.Printf("string zero value:  %q\n", s) // %q shows the empty string clearly

	// --- Section: Nil slice vs nil map ---
	fmt.Println("\n=== Nil Slice vs Nil Map ===")

	var nilSlice []int
	var emptySlice = []int{}

	fmt.Println("nilSlice == nil:          ", nilSlice == nil)   // true
	fmt.Println("emptySlice == nil:        ", emptySlice == nil) // false
	fmt.Println("len(nilSlice):            ", len(nilSlice))     // 0
	fmt.Println("len(emptySlice):          ", len(emptySlice))   // 0
	// WHY: append works on nil slices — Go allocates for you
	nilSlice = append(nilSlice, 1, 2, 3)
	fmt.Println("after append, nilSlice:   ", nilSlice)

	var nilMap map[string]int
	fmt.Println("\nnilMap == nil:            ", nilMap == nil) // true
	// Reading from a nil map returns zero value — safe
	fmt.Println("nilMap[\"key\"] (read):     ", nilMap["key"]) // 0, no panic
	// Writing to a nil map panics:
	// nilMap["key"] = 1 // PANIC: assignment to entry in nil map
	// Always initialize maps before writing:
	goodMap := make(map[string]int)
	goodMap["key"] = 1
	fmt.Println("goodMap[\"key\"] (write):  ", goodMap["key"])

	// --- Section: iota for enumerations ---
	fmt.Println("\n=== iota Enumerations ===")
	// iota is defined in a const block — it increments by 1 for each const
	// This pattern is used everywhere in Go (HTTP status codes, states, etc.)
	fmt.Println("Weekday constants:", Sunday, Monday, Tuesday, Wednesday)
	fmt.Println("Direction constants:", North, East, South, West)

	// The Status type example (you'll see this in LLD interviews):
	s1 := StatusActive
	fmt.Println("StatusActive =", s1, "→ string:", s1.String())
	fmt.Println("StatusInactive =", StatusInactive, "→ string:", StatusInactive.String())

	// --- Section: Type definitions vs aliases ---
	fmt.Println("\n=== Type Definitions ===")
	// WHY: A type definition creates a NEW distinct type.
	// You can add methods to it (crucial for enums and domain types).
	var temp Celsius = 100
	var fahren Fahrenheit = CelsiusToFahrenheit(temp)
	fmt.Printf("%.1f°C = %.1f°F\n", float64(temp), float64(fahren))

	// WHY: Explicit conversion required — Go never coerces types implicitly.
	// var badFahren Fahrenheit = temp // COMPILE ERROR: cannot use Celsius as Fahrenheit
	var explicitConversion Fahrenheit = Fahrenheit(temp * 9 / 5) // explicit
	fmt.Println("explicit conversion Fahrenheit:", explicitConversion)

	// --- Section: Multiple assignment and blank identifier ---
	fmt.Println("\n=== Multiple Assignment & Blank Identifier ===")
	a, b2 := swap(10, 20)
	fmt.Println("swap(10, 20) =", a, b2)

	// _ discards a value — used when a function returns multiple values
	// and you only need some of them
	result, _ := divide(10, 3)
	fmt.Println("divide(10, 3), ignoring error =", result)
}

// --- Section: Enumerations with iota ---

// Weekday is a custom type based on int.
type Weekday int

const (
	Sunday    Weekday = iota // 0
	Monday                   // 1
	Tuesday                  // 2
	Wednesday                // 3
	Thursday                 // 4
	Friday                   // 5
	Saturday                 // 6
)

// Direction uses iota with a bit shift — useful for flags/bitmasks.
type Direction int

const (
	North Direction = 1 << iota // 1 (binary: 0001)
	East                        // 2 (binary: 0010)
	South                       // 4 (binary: 0100)
	West                        // 8 (binary: 1000)
)

// Status demonstrates iota with a String() method for human-readable output.
type Status int

const (
	StatusActive   Status = iota // 0
	StatusInactive               // 1
	StatusBanned                 // 2
)

// String makes Status satisfy fmt.Stringer — fmt.Println calls this automatically.
func (s Status) String() string {
	switch s {
	case StatusActive:
		return "Active"
	case StatusInactive:
		return "Inactive"
	case StatusBanned:
		return "Banned"
	default:
		return "Unknown"
	}
}

// --- Section: Type definitions for domain types ---

// Celsius is a distinct type from float64.
// WHY: prevents accidentally mixing up temperature units (a NASA Mars orbiter
// was lost because of exactly this kind of unit confusion).
type Celsius float64

// Fahrenheit is another distinct type.
type Fahrenheit float64

// CelsiusToFahrenheit converts temperature — explicit conversion needed.
func CelsiusToFahrenheit(c Celsius) Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

// --- Section: Helper functions ---

func swap(a, b int) (int, int) {
	return b, a
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}
