// Solutions: Topic 01 — Project Structure
// Run: cd go-fundamentals && go run ./01-project-structure/solutions/
package main

import "fmt"

// --- Solution 1: Reverse and IsPalindrome (what stringutil package would contain) ---

// Reverse returns the string with runes in reverse order.
// WHY runes and not bytes: handles multi-byte Unicode characters correctly.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// IsPalindrome returns true if the string reads the same forwards and backwards.
func IsPalindrome(s string) bool {
	return s == Reverse(s)
}

// --- Solution 3: Import path answers ---

const (
	// Q1: What is the module name?
	moduleName = "github.com/faizanhussain2310/go-fundamentals" // from go.mod

	// Q2: What is the full import path of mathutil?
	mathutilPath = "github.com/faizanhussain2310/go-fundamentals/01-project-structure/mathutil"

	// Q3: If geometry/shapes.go were added, its import path would be:
	geometryPath = "github.com/faizanhussain2310/go-fundamentals/01-project-structure/geometry"

	// Q4: Why must package main contain func main()?
	// Because the Go linker looks for the entry point `main.main`.
	// Only package main is treated as an executable. Other packages are libraries.
)

func main() {
	fmt.Println("=== Solution 1: stringutil functions ===")
	fmt.Println("Reverse(\"hello\") =", Reverse("hello"))
	fmt.Println("Reverse(\"Go!\") =", Reverse("Go!"))
	fmt.Println("IsPalindrome(\"racecar\") =", IsPalindrome("racecar"))
	fmt.Println("IsPalindrome(\"hello\") =", IsPalindrome("hello"))
	fmt.Println("IsPalindrome(\"madam\") =", IsPalindrome("madam"))

	fmt.Println("\n=== Solution 2: internal/ rule ===")
	fmt.Println("The 'internal/' directory restricts import visibility.")
	fmt.Println("Code INSIDE 01-project-structure/ CAN import internal/secret.")
	fmt.Println("Code OUTSIDE (e.g., 02-variables-types/) CANNOT — compiler rejects it.")
	fmt.Println("Error you'd see: 'use of internal package ... not allowed'")

	fmt.Println("\n=== Solution 3: Import path answers ===")
	fmt.Println("Module name:      ", moduleName)
	fmt.Println("mathutil path:    ", mathutilPath)
	fmt.Println("geometry path:    ", geometryPath)
	fmt.Println("Why package main: only package main is an executable entry point")
}
