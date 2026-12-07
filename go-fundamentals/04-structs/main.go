// Topic 04: Structs — why no classes in Go, value type semantics
//
// KEY CONCEPTS:
//   - Struct declaration and initialization (named vs positional fields)
//   - Value type semantics: assigning a struct COPIES it entirely
//   - Why Go has no classes: data and behaviour are deliberately separate
//   - Anonymous structs — useful for one-off data grouping and tests
//   - Struct tags — what `json:"name"` does
//   - Nested structs (composition preview)
//   - Comparable structs
//
// WHY NO CLASSES IN GO:
//   In OOP languages, a class bundles data + methods + inheritance + visibility.
//   Go deliberately separates these concerns:
//     - Data: structs
//     - Behaviour: methods (defined separately, covered in topic 05)
//     - Visibility: package-level (uppercase = exported, lowercase = unexported)
//     - Reuse: embedding/composition (covered in topic 07)
//   This makes Go code easier to read, test, and understand — no hidden
//   "this" context, no complex inheritance hierarchies.
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./04-structs/
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	// --- Section: Struct Declaration and Initialization ---
	fmt.Println("=== Struct Initialization ===")

	// Named field initialization — ALWAYS prefer this over positional.
	// WHY: If someone adds a field to the struct, positional calls break silently.
	alice := Person{
		Name: "Alice",
		Age:  30,
		Email: "alice@example.com",
	}
	fmt.Println("alice:", alice)

	// Zero-value initialization — all fields start at their zero values
	var emptyPerson Person
	fmt.Printf("emptyPerson: {Name:%q Age:%d Email:%q}\n",
		emptyPerson.Name, emptyPerson.Age, emptyPerson.Email)

	// Access fields with dot notation
	fmt.Println("alice.Name =", alice.Name)
	alice.Age = 31 // fields are mutable
	fmt.Println("alice.Age after update =", alice.Age)

	// --- Section: Value Type Semantics ---
	fmt.Println("\n=== Value Type Semantics (THE most important concept) ===")

	original := BankAccount{Owner: "Bob", Balance: 1000.0}

	// Assigning a struct creates a COMPLETE COPY.
	// Modifying the copy does NOT affect the original.
	copy := original
	copy.Balance = 9999.0

	fmt.Println("original.Balance =", original.Balance) // still 1000.0
	fmt.Println("copy.Balance     =", copy.Balance)     // 9999.0

	// WHY: This is value semantics. Structs are values, not references.
	// Compare to maps and slices which have reference semantics.

	// Function receives a copy — modifications don't propagate back
	original2 := BankAccount{Owner: "Carol", Balance: 500.0}
	addInterestByValue(original2)
	fmt.Println("\nAfter addInterestByValue, balance:", original2.Balance) // unchanged: 500.0

	// To modify inside a function, pass a pointer (see topic 08 for deep dive)
	addInterestByPointer(&original2)
	fmt.Println("After addInterestByPointer, balance:", original2.Balance) // changed: 510.0

	// --- Section: Anonymous Structs ---
	fmt.Println("\n=== Anonymous Structs ===")

	// Useful for one-off data: config, test cases, JSON responses
	config := struct {
		Host     string
		Port     int
		Debug    bool
	}{
		Host:  "localhost",
		Port:  8080,
		Debug: true,
	}
	fmt.Println("config:", config)

	// Slice of anonymous structs — very common in tests
	testCases := []struct {
		input    int
		expected int
	}{
		{input: 2, expected: 4},
		{input: 3, expected: 9},
		{input: 4, expected: 16},
	}
	for _, tc := range testCases {
		actual := tc.input * tc.input
		passed := actual == tc.expected
		fmt.Printf("  square(%d) = %d, expected %d, passed: %v\n",
			tc.input, actual, tc.expected, passed)
	}

	// --- Section: Struct Tags ---
	fmt.Println("\n=== Struct Tags ===")

	// Struct tags are metadata read by libraries (json, db, validate, etc.)
	// The json package uses `json:"field_name"` to map struct fields to JSON keys.
	user := APIUser{
		ID:       1,
		Username: "alice123",
		Password: "secret", // json:"-" means: NEVER include in JSON output
	}
	jsonBytes, _ := json.Marshal(user)
	fmt.Println("JSON output:", string(jsonBytes))
	// Output: {"id":1,"username":"alice123"}  ← Password is omitted

	// --- Section: Nested Structs ---
	fmt.Println("\n=== Nested Structs ===")

	rect := Rectangle{
		TopLeft:     Point{X: 0, Y: 10},
		BottomRight: Point{X: 5, Y: 0},
	}
	fmt.Printf("Rectangle: TopLeft=%v, BottomRight=%v\n", rect.TopLeft, rect.BottomRight)
	fmt.Printf("Area = %.1f\n", rectArea(rect))

	// Access nested fields
	fmt.Println("TopLeft.X =", rect.TopLeft.X)

	// --- Section: Comparable Structs ---
	fmt.Println("\n=== Comparable Structs ===")

	// Structs are comparable with == if ALL fields are comparable.
	// Comparable types: int, float, string, bool, arrays, pointers, structs of comparables
	// NOT comparable: slices, maps, functions
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	p3 := Point{X: 3, Y: 4}
	fmt.Println("p1 == p2:", p1 == p2) // true
	fmt.Println("p1 == p3:", p1 == p3) // false

	// Person has only comparable fields, so it's comparable too
	a1 := Person{Name: "Alice", Age: 30, Email: "a@b.com"}
	a2 := Person{Name: "Alice", Age: 30, Email: "a@b.com"}
	fmt.Println("a1 == a2:", a1 == a2) // true
}

// --- Section: Struct Type Definitions ---

// Person is a value type — all fields are values.
// No methods here — methods come in topic 05.
type Person struct {
	Name  string
	Age   int
	Email string
}

// BankAccount demonstrates value copy semantics.
type BankAccount struct {
	Owner   string
	Balance float64
}

// addInterestByValue receives a copy — the original is unchanged.
func addInterestByValue(account BankAccount) {
	account.Balance *= 1.02 // modifies the copy, not the original
}

// addInterestByPointer receives a pointer — modifies the original.
// WHY pointer: we need to mutate the caller's data.
func addInterestByPointer(account *BankAccount) {
	account.Balance *= 1.02
}

// APIUser shows struct tags in action.
type APIUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"` // "-" means: exclude from JSON marshaling entirely
}

// Point is a simple value type — two comparable fields.
type Point struct {
	X, Y float64
}

// Rectangle is a nested struct — composed of two Points.
// WHY: This is Go's way of expressing "has-a" relationships.
// In OOP you might inherit from Shape. In Go, you compose.
type Rectangle struct {
	TopLeft     Point
	BottomRight Point
}

func rectArea(r Rectangle) float64 {
	width := r.BottomRight.X - r.TopLeft.X
	height := r.TopLeft.Y - r.BottomRight.Y
	if width < 0 {
		width = -width
	}
	if height < 0 {
		height = -height
	}
	return width * height
}
