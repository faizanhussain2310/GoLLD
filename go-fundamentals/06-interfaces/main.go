// Topic 06: Interfaces — Go's polymorphism model
//
// KEY CONCEPTS:
//   - Interface = a set of method signatures, nothing else
//   - Implicit satisfaction: no "implements" keyword — structural typing
//   - The error interface: just Error() string
//   - Interface values are (type, value) pairs internally
//   - The nil interface vs nil pointer-in-interface gotcha
//   - Empty interface (any / interface{})
//   - Type assertions and type switches
//   - Interface composition
//   - GOLDEN RULE: Accept interfaces, return concrete types
//
// WHY IMPLICIT SATISFACTION:
//   In Java/C#, you write "class Dog implements Animal".
//   In Go, if Dog has all the methods Animal requires, it satisfies Animal.
//   No declaration needed. This means:
//     - You can satisfy interfaces from other packages without touching them
//     - Small, focused interfaces emerge naturally
//     - Testing is trivial: just write a struct with the right methods
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./06-interfaces/
package main

import (
	"fmt"
	"math"
)

func main() {
	// --- Section: Basic Interface Satisfaction ---
	fmt.Println("=== Basic Interface Satisfaction ===")

	// Circle and Rectangle both satisfy Shape — no declaration needed.
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 6},
		Triangle{Base: 3, Height: 8},
	}

	for _, s := range shapes {
		printShapeInfo(s)
	}

	// --- Section: The error Interface ---
	fmt.Println("\n=== The error Interface ===")

	// error is just: interface { Error() string }
	// Any type with Error() string satisfies it.
	err := validateAge(-5)
	if err != nil {
		fmt.Println("validation error:", err)
	}

	// Custom error with extra fields
	err2 := validateAge(200)
	if err2 != nil {
		// Type assertion to access the extra fields
		if ve, ok := err2.(*ValidationError); ok {
			fmt.Printf("field=%s message=%s\n", ve.Field, ve.Message)
		}
	}

	// --- Section: Interface Value Internals ---
	fmt.Println("\n=== Interface Value Internals ===")

	// An interface value holds: (concrete_type, concrete_value)
	// When both are nil → the interface itself is nil
	// When type is set but value is nil → interface is NOT nil (the gotcha!)
	var s Shape
	fmt.Println("nil interface s == nil:", s == nil) // true

	// The classic gotcha: assigning a typed nil to an interface
	var c *Circle // nil pointer to Circle
	s = c         // s now holds (*Circle, nil) — NOT a nil interface!
	fmt.Println("typed nil in interface s == nil:", s == nil) // FALSE — surprising!
	// WHY: The interface value has a type (*Circle) even though the value is nil.

	// How to avoid: return nil interfaces explicitly (don't assign typed nils)
	s = nilIfInvalid(false) // returns nil interface
	fmt.Println("nilIfInvalid(false) == nil:", s == nil) // true

	// --- Section: Empty Interface ---
	fmt.Println("\n=== Empty Interface (any) ===")

	// interface{} / any can hold any value — it has no method requirements.
	// WHY: use sparingly — you lose type safety. Prefer concrete types or generics.
	printAnything("hello")
	printAnything(42)
	printAnything([]int{1, 2, 3})
	printAnything(nil)

	// --- Section: Type Assertions ---
	fmt.Println("\n=== Type Assertions ===")

	var i interface{} = "hello world"

	// Safe type assertion: v, ok := i.(Type) — ok is false if wrong type
	s2, ok := i.(string)
	fmt.Println("string assertion:", s2, ok) // "hello world", true

	n, ok := i.(int)
	fmt.Println("int assertion:   ", n, ok) // 0, false — no panic

	// Unsafe type assertion: panics if wrong type
	// s3 := i.(int) // PANIC: interface conversion: interface {} is string, not int

	// --- Section: Type Switch ---
	fmt.Println("\n=== Type Switch ===")

	values := []interface{}{42, "hello", true, 3.14, nil, Circle{Radius: 1}}
	for _, v := range values {
		describe(v)
	}

	// --- Section: Interface Composition ---
	fmt.Println("\n=== Interface Composition ===")

	// Small interfaces compose into larger ones.
	// This is Go's philosophy: many small interfaces > one large interface.
	var rw ReadWriter = &Buffer{data: "initial"}
	rw.Write([]byte(" appended"))
	read, _ := rw.Read()
	fmt.Println("ReadWriter result:", string(read))

	// --- Section: Accept interfaces, return concretes ---
	fmt.Println("\n=== Accept Interfaces, Return Concretes ===")
	// This rule is critical for LLD interviews.
	// processShape accepts the Shape interface — works with any shape.
	// It does NOT return Shape — it returns the concrete result (float64).
	area := processShape(Circle{Radius: 3})
	fmt.Printf("Circle area: %.2f\n", area)
}

// --- Section: Interface Definitions ---

// Shape is a small, focused interface.
// WHY small: small interfaces are easier to satisfy and compose.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Reader, Writer, ReadWriter demonstrate interface composition.
type Reader interface {
	Read() ([]byte, error)
}

type Writer interface {
	Write(data []byte) error
}

// ReadWriter is composed from Reader and Writer.
// WHY: You don't need a single mega-interface. Compose what you need.
type ReadWriter interface {
	Reader
	Writer
}

// --- Section: Concrete Types ---

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

type Triangle struct {
	Base, Height float64
	// For perimeter we'd need all three sides — simplified here
	SideA, SideB, SideC float64
}

func (t Triangle) Area() float64      { return 0.5 * t.Base * t.Height }
func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

// ValidationError is a custom error type with extra context fields.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %s: %s", e.Field, e.Message)
}

// Buffer satisfies ReadWriter.
type Buffer struct {
	data string
}

func (b *Buffer) Read() ([]byte, error)   { return []byte(b.data), nil }
func (b *Buffer) Write(data []byte) error { b.data += string(data); return nil }

// --- Section: Functions ---

// printShapeInfo accepts the Shape interface — works with any Shape.
// GOLDEN RULE: accept interfaces, not concrete types.
func printShapeInfo(s Shape) {
	fmt.Printf("%-12T → area=%.2f, perimeter=%.2f\n", s, s.Area(), s.Perimeter())
}

// validateAge returns a custom error or nil.
func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Message: "cannot be negative"}
	}
	if age > 150 {
		return &ValidationError{Field: "age", Message: "unrealistically large"}
	}
	return nil
}

// nilIfInvalid demonstrates returning a nil interface correctly.
func nilIfInvalid(valid bool) Shape {
	if !valid {
		return nil // returns a nil interface — correct
	}
	return Circle{Radius: 1}
}

// printAnything accepts any value via the empty interface.
func printAnything(v interface{}) {
	fmt.Printf("  any(%T): %v\n", v, v)
}

// describe uses a type switch to handle multiple concrete types.
func describe(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("  int: %d (doubled: %d)\n", v, v*2)
	case string:
		fmt.Printf("  string: %q (len: %d)\n", v, len(v))
	case bool:
		fmt.Printf("  bool: %v\n", v)
	case float64:
		fmt.Printf("  float64: %.2f\n", v)
	case Shape:
		fmt.Printf("  Shape: area=%.2f\n", v.Area())
	case nil:
		fmt.Println("  nil")
	default:
		fmt.Printf("  unknown type %T\n", v)
	}
}

// processShape accepts an interface, returns a concrete float64.
// GOLDEN RULE: accept interfaces (flexible input), return concretes (clear output).
func processShape(s Shape) float64 {
	return s.Area()
}
