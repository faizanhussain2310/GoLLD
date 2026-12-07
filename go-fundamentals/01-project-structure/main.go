// Topic 01: Project Structure — packages, modules, exported vs unexported
//
// KEY CONCEPTS:
//   - Every .go file begins with a "package" declaration
//   - "package main" is special: it marks an executable program with a main() entry point
//   - All other packages are libraries (no main function)
//   - Import paths are built as: <module_name>/<relative_directory_path>
//   - Exported identifiers: start with uppercase  → visible outside the package
//   - Unexported identifiers: start with lowercase → package-private
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./01-project-structure/
package main

import (
	"fmt"

	// Import path = module name (from go.mod) + "/" + directory path
	"github.com/faizanhussain2310/go-fundamentals/01-project-structure/mathutil"
	"github.com/faizanhussain2310/go-fundamentals/01-project-structure/stringutil"
	"github.com/faizanhussain2310/go-fundamentals/01-project-structure/internal/secret"
)

func main() {
	// --- Section: Using an imported package ---

	sum := mathutil.Add(3, 4)
	fmt.Println("mathutil.Add(3, 4) =", sum) // 7

	product := mathutil.Multiply(3, 4)
	fmt.Println("mathutil.Multiply(3, 4) =", product) // 12
	
	reversedString := stringutil.Reverse("Faizan")
	fmt.Println("stringutil.Reverse(Faizan) =", reversedString)

	// Trying mathutil.validate(5) would cause: COMPILE ERROR
	// cannot refer to unexported name mathutil.validate
	// Exported wrapper works fine:
	fmt.Println("mathutil.IsPositive(5)  =", mathutil.IsPositive(5))  // true
	fmt.Println("mathutil.IsPositive(-1) =", mathutil.IsPositive(-1)) // false
	
	fmt.Println("stringutil.isPalindrome(abba) =", stringutil.IsPalindrome("abba")) // true
	fmt.Println("stringutil.isPalindrome(abcd) =", stringutil.IsPalindrome("abcd")) // false
	
	secretKey := secret.GetKey()
	fmt.Println("secret.GetKey() =", secretKey) 

	// --- Section: Package naming rules ---
	fmt.Println("\n--- Package & Module Facts ---")
	fmt.Println("go.mod declares: module github.com/faizanhussain2310/go-fundamentals")
	fmt.Println("mathutil lives at: 01-project-structure/mathutil/")
	fmt.Println("So its import path is: github.com/faizanhussain2310/go-fundamentals/01-project-structure/mathutil")
	fmt.Println()
	
	// when trying to import could not import github.com/faizanhussain2310/go-fundamentals/01-project-structure/internal/secret 
	// to outside the `01-project-structure/` subtree
	// 
	// Getting This Error
	// could not import github.com/faizanhussain2310/go-fundamentals/01-project-structure/internal/secret 
	// (invalid use of internal package “github.com/faizanhussain2310/go-fundamentals/01-project-structure/internal/secret”) (compiler BrokenImport) 

	// --- Section: Package-level summary ---
	// WHY no classes? Already visible here: Go has PACKAGES for namespacing,
	// not classes. Packages group related code. You don't need a class to
	// group Add and Multiply — a package does the job.
	fmt.Println("--- Key Takeaway ---")
	fmt.Println("Package = directory of .go files with the same 'package X' declaration")
	fmt.Println("Module  = a tree of packages with a go.mod at the root")
	fmt.Println("Exported (uppercase) = public API of your package")
	fmt.Println("Unexported (lowercase) = implementation detail, hidden from outside")
	
	// Answers To Assignment Questions:
	// 1. What is the module name? (check `go.mod`) -> github.com/faizanhussain2310/go-fundamentals
	// 2. What is the full import path of the `mathutil` package? -> github.com/faizanhussain2310/go-fundamentals/01-project-structure/mathutil
	// 3. If you added a new package at `01-project-structure/geometry/shapes.go`, what would its import path be? -> github.com/faizanhussain2310/go-fundamentals/01-project-structure/geometry
	// 4. Why does `package main` have to be in the file that contains `func main()`? -> because in a go module, the entry point is the main package only and it can only be one
}
