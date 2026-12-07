//go:build ignore

// Printf Format Identifiers Cheatsheet
// This file is a reference — not meant to be imported.
// Run it directly: go run cheatsheet-printf.go
package main

import "fmt"

func main() {
	// ============================================================
	// INTEGERS
	// ============================================================
	n := 42
	fmt.Printf("%%d  → decimal:          %d\n", n)   // 42
	fmt.Printf("%%b  → binary:           %b\n", n)   // 101010
	fmt.Printf("%%o  → octal:            %o\n", n)   // 52
	fmt.Printf("%%x  → hex (lowercase):  %x\n", n)   // 2a
	fmt.Printf("%%X  → hex (uppercase):  %X\n", n)   // 2A
	fmt.Printf("%%5d → right-padded:    %5d\n", n)   //    42
	fmt.Printf("%%-5d → left-padded:     %-5d|\n", n) // 42   |
	fmt.Printf("%%05d → zero-padded:     %05d\n", n) // 00042

	// ============================================================
	// FLOATS
	// ============================================================
	f := 3.14159
	fmt.Printf("\n%%f    → default float:      %f\n", f)    // 3.141590
	fmt.Printf("%%.2f  → 2 decimal places:   %.2f\n", f)   // 3.14
	fmt.Printf("%%.5f  → 5 decimal places:   %.5f\n", f)   // 3.14159
	fmt.Printf("%%e    → scientific:          %e\n", f)    // 3.141590e+00
	fmt.Printf("%%E    → scientific upper:    %E\n", f)    // 3.141590E+00
	fmt.Printf("%%g    → compact (no zeros):  %g\n", f)    // 3.14159
	fmt.Printf("%%8.2f → width + precision: %8.2f\n", f)   //     3.14

	// ============================================================
	// STRINGS
	// ============================================================
	s := "hello"
	fmt.Printf("\n%%s  → plain string:      %s\n", s)    // hello
	fmt.Printf("%%q  → quoted string:     %q\n", s)    // "hello"  ← shows empty string clearly
	fmt.Printf("%%10s → right-aligned:  %10s\n", s)   //      hello
	fmt.Printf("%%-10s → left-aligned:   %-10s|\n", s) // hello     |

	// WHY %q is useful: makes empty string visible
	empty := ""
	fmt.Printf("empty with %%s: '%s'  ← can't tell it's empty\n", empty)
	fmt.Printf("empty with %%q: %q    ← clearly empty\n", empty)

	// ============================================================
	// BOOLEANS
	// ============================================================
	b := true
	fmt.Printf("\n%%t  → bool:   %t\n", b)  // true
	fmt.Printf("%%v  → bool:   %v\n", b)  // true (same for bools)

	// ============================================================
	// GENERAL PURPOSE (works on any type)
	// ============================================================
	type Person struct {
		Name string
		Age  int
	}
	p := Person{"Alice", 30}

	fmt.Printf("\n%%v   → default:           %v\n", p)   // {Alice 30}
	fmt.Printf("%%+v  → with field names:  %+v\n", p)  // {Name:Alice Age:30}
	fmt.Printf("%%#v  → Go syntax:         %#v\n", p)  // main.Person{Name:"Alice", Age:30}
	fmt.Printf("%%T   → type name:         %T\n", p)   // main.Person
	fmt.Printf("%%T   → int type:          %T\n", n)   // int
	fmt.Printf("%%T   → slice type:        %T\n", []int{1, 2}) // []int

	// ============================================================
	// POINTERS
	// ============================================================
	x := 99
	ptr := &x
	fmt.Printf("\n%%p  → pointer address: %p\n", ptr) // 0xc000018050 (varies)
	fmt.Printf("%%v  → pointer:         %v\n", ptr)  // same as %p for pointers

	// ============================================================
	// SPECIAL CHARACTERS
	// ============================================================
	fmt.Printf("\n%%%% → literal percent sign: 100%%\n") // 100%
	fmt.Printf("\\n  → newline (already using it)\n")
	fmt.Printf("\\t  → tab:\there\n")

	// ============================================================
	// Sprintf — same verbs, returns string instead of printing
	// ============================================================
	msg := fmt.Sprintf("User %s is %d years old", "Alice", 30)
	fmt.Println("\nSprintf result:", msg)

	// ============================================================
	// QUICK REFERENCE TABLE
	// ============================================================
	fmt.Println("\n--- Quick Reference ---")
	fmt.Println("%d   → int")
	fmt.Println("%f   → float64 (%.2f for 2 decimal places)")
	fmt.Println("%s   → string")
	fmt.Println("%q   → string (quoted — use for empty strings, debugging)")
	fmt.Println("%t   → bool")
	fmt.Println("%v   → any type (default format)")
	fmt.Println("%+v  → struct with field names")
	fmt.Println("%#v  → Go syntax representation")
	fmt.Println("%T   → type name")
	fmt.Println("%p   → pointer address")
	fmt.Println("%b   → binary")
	fmt.Println("%x   → hex")
	fmt.Println("%e   → scientific notation")
}
