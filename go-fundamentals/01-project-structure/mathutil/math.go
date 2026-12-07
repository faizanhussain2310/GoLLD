// Package mathutil provides basic arithmetic utilities.
//
// WHY: Go organizes code into packages. A package is a directory of .go files
// sharing the same "package name" declaration. The directory name should match
// the package name — this is a strong Go convention.
package mathutil

// Add returns the sum of two integers.
// WHY: Exported identifiers start with an UPPERCASE letter.
// They are accessible from any package that imports this one.
func Add(a, b int) int {
	return a + b
}

// Multiply returns the product of two integers.
func Multiply(a, b int) int {
	return a * b
}

// validate checks if a number is positive.
// WHY: Unexported identifiers start with LOWERCASE.
// They are ONLY accessible within this package (this directory).
// Try calling mathutil.validate() from main.go — the compiler will refuse.
func validate(n int) bool {
	return n > 0
}

// IsPositive wraps the unexported validate, demonstrating how you expose
// behavior without exposing internals. This is the "information hiding" pattern in Go.
func IsPositive(n int) bool {
	return validate(n)
}
